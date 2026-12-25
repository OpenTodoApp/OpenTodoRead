// Package mailtest is an IMAP server in memory for tests: the subset of RFC 3501 that internal/mail speaks, over
// STARTTLS with a certificate made for 127.0.0.1, so the client is tested against real protocol bytes. It follows
// OpenTodo's fake in internal/email/imap_test.go.
package mailtest

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Server is the fake. Add messages with Add; read what was asked with Commands.
type Server struct {
	User, Password string
	// Client trusts the server's certificate.
	Client *tls.Config
	ln     net.Listener
	tls    *tls.Config
	mu     sync.Mutex
	msgs   map[string]map[uint32][]byte // folder -> uid -> message
	cmds   []string
	logins int
}

// New starts a server for the test; it stops when the test ends.
func New(t testing.TB) *Server {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server, client := selfSigned(t)
	s := &Server{User: "me@example.com", Password: "app password \"1\"", Client: client, ln: ln, tls: server,
		msgs: map[string]map[uint32][]byte{"INBOX": {}, "Newsletter": {}}}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

// Addr is the server's host:port.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// Add puts a message in a folder under a UID.
func (s *Server) Add(folder string, uid uint32, raw string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.msgs[folder] == nil {
		s.msgs[folder] = map[uint32][]byte{}
	}
	s.msgs[folder][uid] = []byte(raw)
}

// Commands are the verbs received, in order, each with "secure" when it came over TLS.
func (s *Server) Commands() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.cmds)
}

// Letter is a newsletter as a mail server would hold it.
func Letter(from, subject string, date time.Time, body string) string {
	return "From: " + from + "\r\nSubject: " + subject + "\r\nDate: " + date.UTC().Format(time.RFC1123Z) +
		"\r\nMessage-ID: <" + strconv.FormatInt(date.UnixNano(), 36) + "." + strconv.Itoa(len(subject)) + "@example.com>" +
		"\r\nList-Unsubscribe: <https://example.com/unsubscribe?u=1>, <mailto:leave@example.com>" +
		"\r\nContent-Type: text/html; charset=utf-8\r\n\r\n" + body + "\r\n"
}

var reLiteral = regexp.MustCompile(`\{(\d+)\}$`)

func (s *Server) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	r, w := bufio.NewReader(conn), bufio.NewWriter(conn)
	secure, authed, folder := false, false, ""
	send := func(format string, a ...any) { _, _ = fmt.Fprintf(w, format+"\r\n", a...); _ = w.Flush() }
	send("* OK fake IMAP ready")
	read := func() (string, error) {
		var sb strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return "", err
			}
			line = strings.TrimRight(line, "\r\n")
			m := reLiteral.FindStringSubmatch(line)
			if m == nil {
				sb.WriteString(line)
				return sb.String(), nil
			}
			n, _ := strconv.Atoi(m[1])
			sb.WriteString(line[:len(line)-len(m[0])])
			send("+ go ahead")
			buf := make([]byte, n)
			if _, err := io.ReadFull(r, buf); err != nil {
				return "", err
			}
			sb.WriteString(strconv.Quote(string(buf)))
		}
	}
	for {
		line, err := read()
		if err != nil {
			return
		}
		tag, rest, _ := strings.Cut(line, " ")
		f := strings.Fields(rest + " x")
		verb := strings.ToUpper(f[0])
		if verb == "UID" {
			verb += " " + strings.ToUpper(f[1])
		}
		s.mu.Lock()
		s.cmds = append(s.cmds, verb+map[bool]string{true: " secure", false: ""}[secure])
		s.mu.Unlock()
		ok := func() { send("%s OK done", tag) }
		if !authed && verb != "CAPABILITY" && verb != "STARTTLS" && verb != "LOGIN" && verb != "LOGOUT" {
			send("%s NO sign in first", tag)
			continue
		}
		switch verb {
		case "CAPABILITY":
			if secure {
				send("* CAPABILITY IMAP4rev1")
			} else {
				send("* CAPABILITY IMAP4rev1 STARTTLS LOGINDISABLED")
			}
			ok()
		case "STARTTLS":
			ok()
			tc := tls.Server(conn, s.tls)
			if err := tc.Handshake(); err != nil {
				return
			}
			conn, secure = tc, true
			r, w = bufio.NewReader(tc), bufio.NewWriter(tc)
		case "LOGIN":
			s.mu.Lock()
			s.logins++
			s.mu.Unlock()
			if !secure || rest[len("LOGIN "):] != strconv.Quote(s.User)+" "+strconv.Quote(s.Password) {
				send("%s NO [AUTHENTICATIONFAILED] bad credentials", tag)
				continue
			}
			authed = true
			ok()
		case "LIST":
			s.mu.Lock()
			names := make([]string, 0, len(s.msgs))
			for n := range s.msgs {
				names = append(names, n)
			}
			s.mu.Unlock()
			slices.Sort(names)
			for _, n := range names {
				send(`* LIST () "/" %s`, strconv.Quote(n))
			}
			ok()
		case "EXAMINE":
			name, _ := strconv.Unquote(strings.TrimSpace(rest[len("EXAMINE "):]))
			s.mu.Lock()
			msgs, exists := s.msgs[name]
			s.mu.Unlock()
			if !exists {
				send("%s NO no such folder", tag)
				continue
			}
			folder = name
			send("* %d EXISTS", len(msgs))
			send("* OK [UIDVALIDITY 7] ok")
			send("* OK [UIDNEXT %d] ok", s.next(name))
			send("%s OK [READ-ONLY] examined", tag)
		case "UID SEARCH":
			send("* SEARCH %s", strings.Join(s.search(folder, rest), " "))
			ok()
		case "UID FETCH":
			set, items := f[2], strings.Join(f[3:], " ")
			s.mu.Lock()
			for i, uid := range s.match(folder, set) {
				raw := s.msgs[folder][uid]
				switch {
				case strings.Contains(items, "BODY.PEEK[]"):
					_, _ = fmt.Fprintf(w, "* %d FETCH (UID %d BODY[] {%d}\r\n", i+1, uid, len(raw))
					_, _ = w.Write(raw)
					_, _ = w.WriteString(")\r\n")
				case strings.Contains(items, "HEADER.FIELDS"):
					head, _, _ := strings.Cut(string(raw), "\r\n\r\n")
					var keep []string
					for l := range strings.SplitSeq(head, "\r\n") {
						k, _, _ := strings.Cut(l, ":")
						if slices.Contains(strings.Fields(reFields.FindStringSubmatch(items)[1]), strings.ToUpper(k)) {
							keep = append(keep, l)
						}
					}
					h := strings.Join(keep, "\r\n") + "\r\n\r\n"
					_, _ = fmt.Fprintf(w, "* %d FETCH (UID %d RFC822.SIZE %d BODY[HEADER.FIELDS (%s)] {%d}\r\n",
						i+1, uid, len(raw), reFields.FindStringSubmatch(items)[1], len(h))
					_, _ = w.WriteString(h + ")\r\n")
				}
			}
			s.mu.Unlock()
			_ = w.Flush()
			ok()
		case "LOGOUT":
			send("* BYE bye")
			ok()
			return
		default:
			send("%s BAD this fake does not know %s", tag, verb)
		}
	}
}

func (s *Server) next(folder string) uint32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var top uint32
	for u := range s.msgs[folder] {
		top = max(top, u)
	}
	return top + 1
}

func (s *Server) sorted(folder string) []uint32 {
	var out []uint32
	for u := range s.msgs[folder] {
		out = append(out, u)
	}
	slices.Sort(out)
	return out
}

// match reads a set such as "1,4" or "5:*".
func (s *Server) match(folder, set string) []uint32 {
	all := s.sorted(folder)
	var out []uint32
	for p := range strings.SplitSeq(set, ",") {
		lo, hi, isRange := strings.Cut(p, ":")
		a := uid(lo)
		if !isRange {
			if slices.Contains(all, a) {
				out = append(out, a)
			}
			continue
		}
		for _, u := range all {
			if u >= a && (hi == "*" || u <= uid(hi)) {
				out = append(out, u)
			}
		}
		if hi == "*" && len(out) == 0 && len(all) > 0 {
			out = append(out, all[len(all)-1]) // as RFC 3501 says, "n:*" takes the last one at least
		}
	}
	return out
}

func uid(s string) uint32 {
	n, _ := strconv.ParseUint(s, 10, 32)
	return uint32(n)
}

var (
	reSince = regexp.MustCompile(`(?i)SINCE (\S+)`)
	reFrom  = regexp.MustCompile(`(?i)FROM "((?:[^"\\]|\\.)*)"`)
	reTo    = regexp.MustCompile(`(?i) OR OR OR TO "((?:[^"\\]|\\.)*)"`)
	// The fields asked for of a header.
	reFields = regexp.MustCompile(`HEADER\.FIELDS \(([^)]*)\)`)
	reUIDs   = regexp.MustCompile(`(?i)SEARCH UID (\S+)`)
)

func (s *Server) search(folder, rest string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	uids := s.sorted(folder)
	if m := reUIDs.FindStringSubmatch(rest); m != nil {
		uids = s.match(folder, m[1])
	}
	var out []string
	for _, u := range uids {
		msg, err := mail.ReadMessage(strings.NewReader(string(s.msgs[folder][u])))
		if err != nil {
			continue
		}
		if m := reSince.FindStringSubmatch(rest); m != nil {
			since, _ := time.Parse("2-Jan-2006", m[1])
			if d, err := msg.Header.Date(); err != nil || d.Before(since) {
				continue
			}
		}
		if m := reFrom.FindStringSubmatch(rest); m != nil && !strings.Contains(strings.ToLower(msg.Header.Get("From")), strings.ToLower(m[1])) {
			continue
		}
		if m := reTo.FindStringSubmatch(rest); m != nil && !slices.ContainsFunc([]string{"To", "Cc", "Delivered-To", "X-Original-To"}, func(f string) bool {
			return strings.Contains(strings.ToLower(msg.Header.Get(f)), strings.ToLower(m[1]))
		}) {
			continue
		}
		out = append(out, strconv.FormatUint(uint64(u), 10))
	}
	return out
}

func selfSigned(t testing.TB) (server, client *tls.Config) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fake imap"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}, MinVersion: tls.VersionTLS12},
		&tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
}
