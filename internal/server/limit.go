package server

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// limiterKeys is the most keys a limiter remembers. When it is full of windows still open, a new key is refused rather
// than all forgotten: spraying addresses must not reset the limit of the address being attacked.
const limiterKeys = 10000

// limiter allows `most` attempts per key in each window of `every`.
type limiter struct {
	every time.Duration
	most  int
	mu    sync.Mutex
	seen  map[string]*window
}

type window struct {
	start time.Time
	n     int
}

// allow counts an attempt from key and says whether it may go ahead.
func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.seen == nil {
		l.seen = map[string]*window{}
	}
	w := l.seen[key]
	if w == nil && len(l.seen) >= limiterKeys {
		for k, old := range l.seen {
			if now.Sub(old.start) > l.every {
				delete(l.seen, k)
			}
		}
		if len(l.seen) >= limiterKeys {
			return false
		}
	}
	if w == nil || now.Sub(w.start) > l.every {
		w = &window{start: now}
		l.seen[key] = w
	}
	w.n++
	return w.n <= l.most
}

// clientAddress is who asks: the connection's address, or, when that is a proxy on a private network (Coolify's,
// Docker's), the last address the proxy added.
func clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if fromPrivate(r) {
		if f := r.Header.Get("X-Forwarded-For"); f != "" {
			parts := strings.Split(f, ",")
			if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
				return last
			}
		}
	}
	return host
}

// fromPrivate says whether the connection comes from a private network, as a proxy's in front of the server does.
func fromPrivate(r *http.Request) bool {
	at, err := netip.ParseAddrPort(r.RemoteAddr)
	return err == nil && !outbound.Public(at.Addr())
}

// network is whom a limit counts: an IPv4 address, or the /64 of an IPv6 address, which one person usually holds whole.
func network(address string) string {
	ip, err := netip.ParseAddr(address)
	if err != nil || ip.Unmap().Is4() {
		return address
	}
	p, err := ip.Prefix(64)
	if err != nil {
		return address
	}
	return p.String()
}

func (s *Server) slow(r *http.Request) error {
	if !s.limit.allow(r.Pattern+" "+network(clientAddress(r)), s.Now()) {
		return errSlowDown
	}
	return nil
}
