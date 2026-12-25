package mail

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Letter is a newsletter as Read keeps it. HTML is the message's own markup, not yet safe to show: it goes through
// internal/content like any fetched article.
type Letter struct {
	MessageID string
	From      string // address, lowercased
	Name      string
	Subject   string
	Date      time.Time
	HTML      string
	// Unsubscribe is the https address of List-Unsubscribe, if the sender gave one.
	Unsubscribe string
	// Files are the PDF and EPUB files it brings, as it names them: what they are is for the reader of files to say.
	Files []File
}

// File is a file attached to a letter.
type File struct {
	Name string
	Data []byte
}

// ErrMalformed says that the message's header cannot be read.
var ErrMalformed = errors.New("malformed message")

const (
	maxDepth = 12  // multipart in multipart
	maxParts = 500 // parts walked in one message
	maxFiles = 10  // files taken from one message
)

var wordDecoder = &mime.WordDecoder{CharsetReader: charsetReader}

func decodeHeader(v string) string {
	if d, err := wordDecoder.DecodeHeader(v); err == nil {
		v = d
	}
	return strings.Join(strings.Fields(v), " ")
}

var anyAddr = regexp.MustCompile(`[^\s@<>"(),;:\\\[\]]+@[^\s@<>"(),;:\\\[\]]+`)

// Address is an address as the person wrote it, lowercased, or empty when it is not one a letter could name.
func Address(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if len(v) > 254 || anyAddr.FindString(v) != v || !strings.Contains(v[strings.LastIndex(v, "@")+1:], ".") {
		return ""
	}
	return v
}

var angleAddr = regexp.MustCompile(`<([^<>@\s]+@[^<>\s]+)>`)

// sender reads the From header: the address lowercased, and the display name (the address when there is none).
func sender(h mail.Header) (address, name string) {
	raw := h.Get("From")
	if list, err := (&mail.AddressParser{WordDecoder: wordDecoder}).ParseList(raw); err == nil && len(list) > 0 {
		address, name = strings.ToLower(list[0].Address), list[0].Name
	} else if m := angleAddr.FindStringSubmatch(raw); m != nil {
		address = strings.ToLower(m[1])
		name = decodeHeader(strings.Trim(strings.TrimSpace(strings.Split(raw, "<")[0]), `"`))
	}
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		name = address
	}
	return address, name
}

// headerOf reads the header fields fetched with HEADER.FIELDS.
func headerOf(raw []byte) Header {
	msg, err := mail.ReadMessage(bytes.NewReader(append(bytes.TrimRight(raw, "\r\n"), "\r\n\r\n"...)))
	if err != nil {
		return Header{}
	}
	var h Header
	h.From, h.Name = sender(msg.Header)
	h.Subject = decodeHeader(msg.Header.Get("Subject"))
	h.Date, _ = msg.Header.Date()
	for _, f := range recipientFields {
		for _, v := range msg.Header[f] {
			for _, a := range anyAddr.FindAllString(v, -1) {
				if a = strings.ToLower(a); !slices.Contains(h.To, a) {
					h.To = append(h.To, a)
				}
			}
		}
	}
	h.List = msg.Header.Get("List-Id") != "" || msg.Header.Get("List-Unsubscribe") != ""
	return h
}

// Parse reads a message: who sent it, its subject and date, and its HTML (the plain text made into paragraphs when
// it has no HTML). Content is never run or loaded here; it is only text.
func Parse(raw []byte) (*Letter, error) {
	if len(raw) > MaxSent {
		return nil, errors.New("message larger than 35 MB")
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	l := &Letter{MessageID: messageID(msg.Header.Get("Message-Id"), raw)}
	l.From, l.Name = sender(msg.Header)
	l.Subject = decodeHeader(msg.Header.Get("Subject"))
	l.Date, _ = msg.Header.Date()
	l.Unsubscribe = unsubscribe(msg.Header.Get("List-Unsubscribe"))
	w := &walker{}
	w.walk(textproto.MIMEHeader(msg.Header), msg.Body, 0)
	l.HTML, l.Files = w.html(), w.files
	return l, nil
}

// messageID is the Message-ID, or a digest of the message when it has none, so that a message is kept once.
func messageID(v string, raw []byte) string {
	v = strings.TrimSpace(v)
	if v != "" && len(v) <= 255 {
		return v
	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

var reBracketed = regexp.MustCompile(`<([^<>]+)>`)

// unsubscribe is the first https address of a List-Unsubscribe header (RFC 2369); mailto addresses are left out,
// because Read never sends mail.
func unsubscribe(v string) string {
	for _, m := range reBracketed.FindAllStringSubmatch(v, -1) {
		u, err := url.Parse(strings.TrimSpace(m[1]))
		if err == nil && u.Scheme == "https" && u.Host != "" {
			return u.String()
		}
	}
	return ""
}

type walker struct {
	plain, rich []string
	files       []File
	parts       int
}

// html is the rich part when there is one, else the plain text as paragraphs.
func (w *walker) html() string {
	if len(w.rich) > 0 {
		return strings.Join(w.rich, "\n")
	}
	var b strings.Builder
	for _, p := range strings.Split(strings.ReplaceAll(strings.Join(w.plain, "\n\n"), "\r\n", "\n"), "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			b.WriteString("<p>" + strings.ReplaceAll(html.EscapeString(p), "\n", "<br>") + "</p>\n")
		}
	}
	return b.String()
}

func (w *walker) walk(h textproto.MIMEHeader, body io.Reader, depth int) {
	w.parts++
	if depth > maxDepth || w.parts > maxParts {
		return
	}
	ct, params, err := mime.ParseMediaType(h.Get("Content-Type"))
	if err != nil || ct == "" {
		ct, params = "text/plain", map[string]string{}
	}
	disp, how, _ := mime.ParseMediaType(h.Get("Content-Disposition"))
	if strings.HasPrefix(ct, "multipart/") {
		boundary := params["boundary"]
		if boundary == "" {
			return
		}
		mr := multipart.NewReader(body, boundary)
		for {
			part, err := mr.NextRawPart()
			if err != nil {
				return
			}
			w.walk(part.Header, part, depth+1)
			if w.parts > maxParts {
				return
			}
		}
	}
	name := decodeHeader(how["filename"])
	if name == "" {
		name = decodeHeader(params["name"])
	}
	if isFile(ct, name) {
		if len(w.files) < maxFiles {
			if data, err := io.ReadAll(decodeTransfer(h.Get("Content-Transfer-Encoding"), body)); err == nil {
				w.files = append(w.files, File{Name: name, Data: data})
			}
		}
		return
	}
	if disp == "attachment" || (ct != "text/plain" && ct != "text/html") {
		return
	}
	data, _ := io.ReadAll(io.LimitReader(decodeTransfer(h.Get("Content-Transfer-Encoding"), body), MaxBytes))
	s := toUTF8(params["charset"], data)
	if ct == "text/html" {
		w.rich = append(w.rich, s)
	} else {
		w.plain = append(w.plain, s)
	}
}

// isFile says whether a part is a PDF or an EPUB, by its type or, as many senders give a general one, by its name.
func isFile(ct, name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".pdf", ".epub":
		return true
	}
	return ct == "application/pdf" || ct == "application/epub+zip"
}

func decodeTransfer(cte string, r io.Reader) io.Reader {
	switch strings.ToLower(strings.TrimSpace(cte)) {
	case "base64":
		return base64.NewDecoder(base64.StdEncoding, &spaceStripper{r: bufio.NewReader(r)})
	case "quoted-printable":
		return quotedprintable.NewReader(r)
	default:
		return r
	}
}

// spaceStripper drops the whitespace some senders put in base64.
type spaceStripper struct{ r *bufio.Reader }

func (s *spaceStripper) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		c, err := s.r.ReadByte()
		if err != nil {
			if n > 0 {
				return n, nil
			}
			return 0, err
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			continue
		}
		p[n] = c
		n++
	}
	return n, nil
}
