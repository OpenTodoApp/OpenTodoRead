package server

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Some hosts answer with the whole episode whatever part of it is asked for. A player takes such a sound for a broadcast:
// it plays, and cannot be moved. So the server gives the part itself: it reads what comes before and lets it go.

// countWait and countMost are how long, and how much of, an episode is read only to learn its size, for a host that does
// not say it. Beyond them it may be a broadcast, which has none.
const (
	countWait = 15 * time.Second
	countMost = 1 << 30
)

// soundPart is a part of a sound: from its first byte to its last, of all there are.
type soundPart struct{ first, last, size int64 }

// wantsPart says whether a, the whole sound, came to a player that asked for a part of it: not when it asked for the
// part only if the sound was still the one it knows, and it is another.
func wantsPart(r *http.Request, a *http.Response) bool {
	if a.StatusCode != http.StatusOK || r.Header.Get("Range") == "" {
		return false
	}
	same := r.Header.Get("If-Range")
	return same == "" || same == a.Header.Get("ETag") || same == a.Header.Get("Last-Modified")
}

// partOf reads a Range header for a sound of size bytes. ok is false when it is not one part, which is answered with the
// whole; a part with first beyond the end is not there.
func partOf(header string, size int64) (p soundPart, ok bool) {
	unit, spec, _ := strings.Cut(header, "=")
	from, to, dash := strings.Cut(strings.TrimSpace(spec), "-")
	if unit != "bytes" || !dash {
		return soundPart{}, false
	}
	p = soundPart{0, size - 1, size}
	if from == "" { // the last bytes, as many as said
		n, err := strconv.ParseUint(to, 10, 63)
		if err != nil {
			return soundPart{}, false
		}
		p.first = max(0, size-int64(n))
		return p, true
	}
	first, err := strconv.ParseUint(from, 10, 63)
	if err != nil {
		return soundPart{}, false
	}
	p.first = int64(first)
	if to != "" {
		last, err := strconv.ParseUint(to, 10, 63)
		if err != nil || last < first {
			return soundPart{}, false
		}
		p.last = min(p.last, int64(last))
	}
	return p, true
}

// soundSize is the size of the sound at an address whose host does not say it, counted by reading it through once with
// open; -1 when it has no end in sight. It is remembered until the server stops, unless the host failed: it may not next time.
func (s *Server) soundSize(ctx context.Context, address string, open func(context.Context) (*http.Response, error)) int64 {
	if n, ok := s.soundSizes.Load(address); ok {
		return n.(int64)
	}
	within, cancel := context.WithTimeout(ctx, countWait)
	defer cancel()
	size, read := int64(-1), false
	if a, err := open(within); err == nil {
		n, err := io.Copy(io.Discard, io.LimitReader(a.Body, countMost))
		_ = a.Body.Close()
		if read = err == nil && a.StatusCode == http.StatusOK; read && n < countMost {
			size = n
		}
	}
	if ctx.Err() == nil && (read || within.Err() != nil) { // else the listener went, or the host failed: it is not known
		s.soundSizes.Store(address, size)
	}
	return size
}
