// Package mail reads newsletters from a person's mailbox over IMAP, as OpenTodo reads mail for "Email to task"
// (internal/email there, whose client this one follows). It only reads: the folder is opened with EXAMINE, bodies are
// fetched with BODY.PEEK, and nothing is ever flagged, moved, sent or deleted.
package mail

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The largest messages read; larger ones are left alone. A letter the person sends to Read brings its files, and mail
// servers take 25 MB of them, a third more once written as text.
const (
	MaxBytes = 10 << 20
	MaxSent  = 35 << 20
)

// Dialer connects to an address; outbound.Client.Dial is the real one, which refuses addresses the server may not reach.
type Dialer func(ctx context.Context, network, address string) (net.Conn, error)

// Account is how to reach a mailbox.
type Account struct {
	Addr     string // host:port; port 993 is implicit TLS, any other port STARTTLS
	User     string
	Password string
	// TLSConfig overrides the TLS settings (tests); nil verifies the host name against the system roots.
	TLSConfig *tls.Config
	// Timeout bounds each command (default 2 minutes).
	Timeout time.Duration
	// plaintext is for tests only: no TLS at all.
	plaintext bool
}

// Folder is the state of an examined folder.
type Folder struct {
	// Validity changes when the server renumbers the folder; the UIDs seen before mean nothing then.
	Validity uint32
	Next     uint32
}

// Header is what Read looks at before deciding to download a message.
type Header struct {
	UID     uint32
	Size    int64
	From    string // address, lowercased
	Name    string // display name, decoded
	Subject string
	Date    time.Time
	// List says that the message carries List-Id or List-Unsubscribe: the sign of a newsletter, not a person.
	List bool
	// To are the addresses it was sent to, lowercased, as its header names them (recipientFields).
	To []string
}

// recipientFields are where a letter names whom it was sent to: To and Cc as its writer wrote them, the others as mail
// servers add them, such as for a list or a blind copy.
var recipientFields = []string{"To", "Cc", "Delivered-To", "X-Original-To"}

// ErrSignIn says that the server refused the user name or the password.
var ErrSignIn = errors.New("the mail server refused the user name or the password")

// ErrNoTLS says that the server offers no encryption on this port, so the password is not sent.
var ErrNoTLS = errors.New("the mail server offers no encryption on this port; the password was not sent (use port 993)")

// Conn is an open, signed-in session.
type Conn struct {
	raw     net.Conn
	conn    net.Conn
	r       *bufio.Reader
	w       *bufio.Writer
	tag     int
	timeout time.Duration
	caps    map[string]bool
	stop    func() bool
}

// Open connects with dial, encrypts, and signs in. Credentials are only sent over TLS.
func Open(ctx context.Context, dial Dialer, a Account) (*Conn, error) {
	host, port, err := net.SplitHostPort(a.Addr)
	if err != nil {
		return nil, fmt.Errorf("imap: address: %w", err)
	}
	cfg := a.TLSConfig
	if cfg == nil {
		cfg = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	cfg = cfg.Clone()
	if cfg.ServerName == "" {
		cfg.ServerName = host
	}
	timeout := a.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	raw, err := dial(ctx, "tcp", a.Addr)
	if err != nil {
		return nil, fmt.Errorf("imap: connect: %w", err)
	}
	c := &Conn{raw: raw, timeout: timeout}
	c.stop = context.AfterFunc(ctx, func() { _ = raw.Close() })
	implicit := port == "993" && !a.plaintext
	if implicit {
		tc := tls.Client(raw, cfg)
		if err := tc.HandshakeContext(ctx); err != nil {
			c.closeConn()
			return nil, fmt.Errorf("imap: tls: %w", err)
		}
		c.setConn(tc)
	} else {
		c.setConn(raw)
	}
	if err := c.open(ctx, cfg, a, !implicit && !a.plaintext); err != nil {
		c.closeConn()
		return nil, err
	}
	return c, nil
}

func (c *Conn) setConn(conn net.Conn) {
	c.conn = conn
	c.r = bufio.NewReaderSize(conn, 64<<10)
	c.w = bufio.NewWriter(conn)
}

func (c *Conn) closeConn() {
	if c.stop != nil {
		c.stop()
	}
	_ = c.conn.Close()
}

func (c *Conn) open(ctx context.Context, cfg *tls.Config, a Account, starttls bool) error {
	c.deadline()
	greet, err := c.readResp()
	if err != nil {
		return fmt.Errorf("imap: greeting: %w", err)
	}
	if !strings.HasPrefix(greet.line, "* OK") && !strings.HasPrefix(greet.line, "* PREAUTH") {
		return errors.New("imap: unexpected greeting")
	}
	if starttls {
		if err := c.capability(); err != nil {
			return err
		}
		if !c.caps["STARTTLS"] {
			return ErrNoTLS
		}
		if _, err := c.run("STARTTLS"); err != nil {
			return err
		}
		tc := tls.Client(c.raw, cfg)
		if err := tc.HandshakeContext(ctx); err != nil {
			return fmt.Errorf("imap: starttls: %w", err)
		}
		c.setConn(tc)
	}
	if err := c.capability(); err != nil {
		return err
	}
	if !strings.HasPrefix(greet.line, "* PREAUTH") {
		if c.caps["LOGINDISABLED"] {
			return errors.New("imap: the server disabled LOGIN")
		}
		if _, err := c.run("LOGIN", astring(a.User), astring(a.Password)); err != nil {
			return ErrSignIn
		}
	}
	return nil
}

func (c *Conn) capability() error {
	resps, err := c.run("CAPABILITY")
	if err != nil {
		return err
	}
	c.caps = map[string]bool{}
	for _, r := range resps {
		if f := strings.Fields(r.line); len(f) > 1 && strings.EqualFold(f[1], "CAPABILITY") {
			for _, cp := range f[2:] {
				c.caps[strings.ToUpper(cp)] = true
			}
		}
	}
	return nil
}

var (
	reList     = regexp.MustCompile(`(?i)^\* LIST \(([^)]*)\) (?:"(?:[^"\\]|\\.)*"|NIL) (.+)$`)
	reValidity = regexp.MustCompile(`(?i)\[UIDVALIDITY (\d+)\]`)
	reNext     = regexp.MustCompile(`(?i)\[UIDNEXT (\d+)\]`)
	reUID      = regexp.MustCompile(`(?i)\bUID (\d+)`)
	reSize     = regexp.MustCompile(`(?i)\bRFC822\.SIZE (\d+)`)
)

// Folders lists the folders that can be read, by name.
func (c *Conn) Folders() ([]string, error) {
	resps, err := c.run(`LIST "" "*"`)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range resps {
		m := reList.FindStringSubmatch(r.line)
		if m == nil || strings.Contains(strings.ToLower(m[1]), `\noselect`) {
			continue
		}
		name := strings.TrimSpace(m[2])
		if len(r.lits) > 0 && reLiteral.MatchString(name) {
			name = string(r.lits[len(r.lits)-1])
		}
		name = strings.Trim(name, `"`)
		if name != "" && utf8.ValidString(name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out, nil
}

// Examine opens a folder to read it; nothing in it can change through this session.
func (c *Conn) Examine(folder string) (Folder, error) {
	resps, err := c.run("EXAMINE", astring(mailboxName(folder)))
	if err != nil {
		return Folder{}, err
	}
	var f Folder
	for _, r := range resps {
		if m := reValidity.FindStringSubmatch(r.line); m != nil {
			n, _ := strconv.ParseUint(m[1], 10, 32)
			f.Validity = uint32(n)
		}
		if m := reNext.FindStringSubmatch(r.line); m != nil {
			n, _ := strconv.ParseUint(m[1], 10, 32)
			f.Next = uint32(n)
		}
	}
	return f, nil
}

// Since lists the messages that arrived on or after the day of t, oldest first; with from, only those from that
// address.
func (c *Conn) Since(t time.Time, from string) ([]uint32, error) {
	args := []any{"UID SEARCH SINCE " + t.UTC().Format("2-Jan-2006")}
	if from != "" {
		args = append(args, "FROM", astring(from))
	}
	return c.search(args...)
}

// SinceTo lists the messages that arrived on or after the day of t and may have been sent to an address, oldest first:
// a server also finds an address inside a longer one, so the caller looks at Header.To.
func (c *Conn) SinceTo(t time.Time, to string) ([]uint32, error) {
	a := astring(to)
	return c.search("UID SEARCH SINCE "+t.UTC().Format("2-Jan-2006")+" OR OR OR TO", a, "CC", a,
		"HEADER Delivered-To", a, "HEADER X-Original-To", a)
}

// After lists the messages with a UID above uid, oldest first.
func (c *Conn) After(uid uint32) ([]uint32, error) {
	uids, err := c.search("UID SEARCH UID " + strconv.FormatUint(uint64(uid)+1, 10) + ":*")
	if err != nil {
		return nil, err
	}
	// "n:*" always matches the last message, even when its UID is below n.
	return slices.DeleteFunc(uids, func(u uint32) bool { return u <= uid }), nil
}

func (c *Conn) search(args ...any) ([]uint32, error) {
	resps, err := c.run(args...)
	if err != nil {
		return nil, err
	}
	var uids []uint32
	for _, r := range resps {
		f := strings.Fields(r.line)
		if len(f) < 2 || !strings.EqualFold(f[1], "SEARCH") {
			continue
		}
		for _, v := range f[2:] {
			if n, err := strconv.ParseUint(v, 10, 32); err == nil && n > 0 {
				uids = append(uids, uint32(n))
			}
		}
	}
	slices.Sort(uids)
	return slices.Compact(uids), nil
}

// Headers reads the few header fields Read needs of each message, in the order of uids.
func (c *Conn) Headers(uids []uint32) ([]Header, error) {
	if len(uids) == 0 {
		return nil, nil
	}
	resps, err := c.run("UID FETCH " + uidSet(uids) +
		" (UID RFC822.SIZE BODY.PEEK[HEADER.FIELDS (FROM SUBJECT DATE LIST-ID LIST-UNSUBSCRIBE " +
		strings.ToUpper(strings.Join(recipientFields, " ")) + ")])")
	if err != nil {
		return nil, err
	}
	byUID := map[uint32]Header{}
	for _, r := range resps {
		u := reUID.FindStringSubmatch(r.line)
		if u == nil || len(r.lits) == 0 {
			continue
		}
		n, _ := strconv.ParseUint(u[1], 10, 32)
		h := headerOf(r.lits[len(r.lits)-1])
		h.UID = uint32(n)
		if s := reSize.FindStringSubmatch(r.line); s != nil {
			h.Size, _ = strconv.ParseInt(s[1], 10, 64)
		}
		byUID[h.UID] = h
	}
	out := make([]Header, 0, len(uids))
	for _, u := range uids {
		if h, ok := byUID[u]; ok {
			out = append(out, h)
		}
	}
	return out, nil
}

// Fetch reads a whole message without marking it read.
func (c *Conn) Fetch(uid uint32) ([]byte, error) {
	id := strconv.FormatUint(uint64(uid), 10)
	resps, err := c.run("UID FETCH " + id + " (UID BODY.PEEK[])")
	if err != nil {
		return nil, err
	}
	for _, r := range resps {
		if len(r.lits) == 0 || !strings.Contains(strings.ToUpper(r.line), "BODY[]") {
			continue
		}
		if m := reUID.FindStringSubmatch(r.line); m != nil && m[1] != id {
			continue
		}
		return r.lits[len(r.lits)-1], nil
	}
	return nil, fmt.Errorf("imap: message %d has no body", uid)
}

// Close signs out and closes the connection.
func (c *Conn) Close() error {
	c.deadline()
	_, _ = c.run("LOGOUT")
	c.closeConn()
	return nil
}

// ---- protocol (OpenTodo's internal/email/imap.go) ----

type resp struct {
	line string   // the response with literal markers ({n}) kept in place
	lits [][]byte // literal data, in order
}

// literal is an argument sent as a synchronizing literal (RFC 3501 4.3).
type literal []byte

// astring quotes printable ASCII and sends anything else as a literal.
func astring(s string) any {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return literal(s)
		}
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// mailboxName escapes "&" for modified UTF-7 (RFC 3501 5.1.3).
func mailboxName(s string) string { return strings.ReplaceAll(s, "&", "&-") }

func uidSet(uids []uint32) string {
	parts := make([]string, len(uids))
	for i, u := range uids {
		parts[i] = strconv.FormatUint(uint64(u), 10)
	}
	return strings.Join(parts, ",")
}

func (c *Conn) deadline() { _ = c.conn.SetDeadline(time.Now().Add(c.timeout)) }

// run sends one command and reads until its tagged completion. Errors never contain the arguments, so a password
// cannot end up in a log line.
func (c *Conn) run(args ...any) ([]resp, error) {
	c.deadline()
	c.tag++
	tag := "a" + strconv.Itoa(c.tag)
	verb := ""
	if s, ok := args[0].(string); ok {
		f := strings.Fields(s)
		verb = f[0]
		if verb == "UID" && len(f) > 1 {
			verb += " " + f[1]
		}
	}
	_, _ = c.w.WriteString(tag)
	for _, a := range args {
		_ = c.w.WriteByte(' ')
		switch v := a.(type) {
		case string:
			_, _ = c.w.WriteString(v)
		case literal:
			_, _ = fmt.Fprintf(c.w, "{%d}\r\n", len(v))
			if err := c.w.Flush(); err != nil {
				return nil, fmt.Errorf("imap %s: %w", verb, err)
			}
			cont, err := c.readResp()
			if err != nil {
				return nil, fmt.Errorf("imap %s: %w", verb, err)
			}
			if !strings.HasPrefix(cont.line, "+") {
				return nil, fmt.Errorf("imap %s: literal refused", verb)
			}
			_, _ = c.w.Write(v)
		}
	}
	_, _ = c.w.WriteString("\r\n")
	if err := c.w.Flush(); err != nil {
		return nil, fmt.Errorf("imap %s: %w", verb, err)
	}
	var untagged []resp
	for {
		r, err := c.readResp()
		if err != nil {
			return nil, fmt.Errorf("imap %s: %w", verb, err)
		}
		if after, ok := strings.CutPrefix(r.line, tag+" "); ok {
			if strings.HasPrefix(strings.ToUpper(after), "OK") {
				return untagged, nil
			}
			return untagged, fmt.Errorf("imap %s: %s", verb, shorten(after, 200))
		}
		if strings.HasPrefix(r.line, "* BYE") && verb != "LOGOUT" {
			return untagged, fmt.Errorf("imap %s: the server closed the connection", verb)
		}
		untagged = append(untagged, r)
	}
}

func shorten(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

const (
	maxLineBytes    = 4 << 20
	maxLiteralBytes = MaxSent + 1<<20
)

var reLiteral = regexp.MustCompile(`\{(\d+)\+?\}$`)

// readResp reads one response with the literals it carries.
func (c *Conn) readResp() (resp, error) {
	var r resp
	var sb strings.Builder
	for {
		line, err := c.readLine()
		if err != nil {
			return r, err
		}
		sb.WriteString(line)
		m := reLiteral.FindStringSubmatch(line)
		if m == nil {
			break
		}
		n, err := strconv.Atoi(m[1])
		if err != nil || n > maxLiteralBytes {
			return r, errors.New("literal too large")
		}
		buf := make([]byte, n)
		for rest := buf; len(rest) > 0; { // each part has its own time: a large letter on a slow line arrives
			part := rest[:min(len(rest), 1<<20)]
			if _, err := io.ReadFull(c.r, part); err != nil {
				return r, err
			}
			rest = rest[len(part):]
			c.deadline()
		}
		r.lits = append(r.lits, buf)
	}
	r.line = sb.String()
	return r, nil
}

func (c *Conn) readLine() (string, error) {
	var buf []byte
	for {
		chunk, err := c.r.ReadSlice('\n')
		buf = append(buf, chunk...)
		if len(buf) > maxLineBytes {
			return "", errors.New("response line too long")
		}
		if err == nil {
			break
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return "", err
		}
	}
	return strings.TrimRight(string(buf), "\r\n"), nil
}
