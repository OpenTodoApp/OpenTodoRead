package mail_test

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/mail"
	"github.com/OpenTodoApp/OpenTodoRead/internal/mail/mailtest"
)

var dial = (&net.Dialer{}).DialContext

func TestReadsWithoutChanging(t *testing.T) {
	s := mailtest.New(t)
	now := time.Now()
	s.Add("INBOX", 1, "From: Anna <anna@example.com>\r\nSubject: Ciao\r\nDate: "+now.Add(-48*time.Hour).Format(time.RFC1123Z)+"\r\n\r\nci vediamo\r\n")
	s.Add("INBOX", 2, mailtest.Letter("Stratechery <email@stratechery.com>", "=?UTF-8?Q?L=E2=80=99accordo?=", now.Add(-24*time.Hour), "<h1>Titolo</h1><p>Testo</p>"))
	s.Add("INBOX", 3, mailtest.Letter("Old <old@example.com>", "Old", now.Add(-60*24*time.Hour), "<p>old</p>"))
	ctx := context.Background()
	c, err := mail.Open(ctx, dial, mail.Account{Addr: s.Addr(), User: s.User, Password: s.Password, TLSConfig: s.Client})
	if err != nil {
		t.Fatal(err)
	}
	folders, err := c.Folders()
	if err != nil || !slices.Equal(folders, []string{"INBOX", "Newsletter"}) {
		t.Fatalf("folders = %v, %v", folders, err)
	}
	f, err := c.Examine("INBOX")
	if err != nil || f.Validity != 7 || f.Next != 4 {
		t.Fatalf("examine = %+v, %v", f, err)
	}
	uids, err := c.Since(now.Add(-30*24*time.Hour), "")
	if err != nil || !slices.Equal(uids, []uint32{1, 2}) {
		t.Fatalf("since = %v, %v", uids, err)
	}
	if uids, _ := c.Since(now.Add(-30*24*time.Hour), "email@stratechery.com"); !slices.Equal(uids, []uint32{2}) {
		t.Fatalf("since from = %v", uids)
	}
	if uids, _ := c.After(2); !slices.Equal(uids, []uint32{3}) {
		t.Fatalf("after 2 = %v", uids)
	}
	if uids, _ := c.After(3); len(uids) != 0 {
		t.Fatalf("after 3 = %v", uids)
	}
	hs, err := c.Headers([]uint32{1, 2})
	if err != nil || len(hs) != 2 {
		t.Fatalf("headers = %+v, %v", hs, err)
	}
	if h := hs[0]; h.From != "anna@example.com" || h.Name != "Anna" || h.List || h.Size == 0 {
		t.Fatalf("a person = %+v", h)
	}
	if h := hs[1]; h.From != "email@stratechery.com" || h.Name != "Stratechery" || !h.List || h.Subject != "L’accordo" {
		t.Fatalf("a newsletter = %+v", h)
	}
	raw, err := c.Fetch(2)
	if err != nil {
		t.Fatal(err)
	}
	l, err := mail.Parse(raw)
	if err != nil || l.Subject != "L’accordo" || l.From != "email@stratechery.com" || !strings.Contains(l.HTML, "<h1>Titolo</h1>") ||
		l.Unsubscribe != "https://example.com/unsubscribe?u=1" || !strings.HasPrefix(l.MessageID, "<") {
		t.Fatalf("letter = %+v, %v", l, err)
	}
	_ = c.Close()
	for _, cmd := range s.Commands() {
		if strings.Contains(cmd, "STORE") || strings.Contains(cmd, "SELECT") || strings.Contains(cmd, "MOVE") ||
			strings.Contains(cmd, "EXPUNGE") || strings.Contains(cmd, "COPY") {
			t.Fatalf("changed the mailbox: %v", s.Commands())
		}
		if strings.HasPrefix(cmd, "LOGIN") && cmd != "LOGIN secure" {
			t.Fatalf("password sent without TLS: %v", s.Commands())
		}
	}
}

func TestWrongPassword(t *testing.T) {
	s := mailtest.New(t)
	_, err := mail.Open(context.Background(), dial, mail.Account{Addr: s.Addr(), User: s.User, Password: "wrong-secret", TLSConfig: s.Client})
	if !errors.Is(err, mail.ErrSignIn) || strings.Contains(err.Error(), "wrong-secret") {
		t.Fatalf("err = %v", err)
	}
}

func TestPlainTextAndCharsets(t *testing.T) {
	raw := "From: =?ISO-8859-1?Q?Caf=E9?= <cafe@example.com>\r\nSubject: =?ISO-8859-1?Q?caf=E9?=\r\nContent-Type: text/plain; charset=iso-8859-1\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\nUn caf=E9 <b>\r\nsecond\r\n\r\nthird\r\n"
	l, err := mail.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if l.Name != "Café" || l.Subject != "café" || l.HTML != "<p>Un café &lt;b&gt;<br>second</p>\n<p>third</p>\n" || !strings.HasPrefix(l.MessageID, "sha256:") {
		t.Fatalf("letter = %+v", l)
	}
}

func TestRecipientsAndFiles(t *testing.T) {
	s := mailtest.New(t)
	raw := "From: Ada <ada@example.com>\r\nTo: \"Read, mine\" <Me+Later@example.com>, other@example.com\r\nCc: me+news@example.com\r\n" +
		"Delivered-To: me@example.com\r\nDelivered-To: box@example.com\r\nX-Original-To: me+blind@example.com\r\nSubject: Two files\r\n" +
		"Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\nContent-Type: multipart/mixed; boundary=b\r\n\r\n" +
		"--b\r\nContent-Type: text/plain\r\n\r\nHere they are.\r\n" +
		"--b\r\nContent-Type: application/pdf\r\nContent-Disposition: attachment; filename=\"=?UTF-8?Q?Caf=C3=A9.pdf?=\"\r\nContent-Transfer-Encoding: base64\r\n\r\nJVBERi0=\r\n" +
		"--b\r\nContent-Type: application/octet-stream; name=book.EPUB\r\n\r\nPK\r\n" +
		"--b\r\nContent-Type: application/zip\r\nContent-Disposition: attachment; filename=other.zip\r\n\r\nPK\r\n--b--\r\n"
	s.Add("INBOX", 1, raw)
	s.Add("INBOX", 2, mailtest.Letter("A <a@news.example>", "To nobody here", time.Now(), "<p>x</p>"))
	c, err := mail.Open(context.Background(), dial, mail.Account{Addr: s.Addr(), User: s.User, Password: s.Password, TLSConfig: s.Client})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if _, err := c.Examine("INBOX"); err != nil {
		t.Fatal(err)
	}
	uids, err := c.SinceTo(time.Now().Add(-24*time.Hour), "me+blind@example.com")
	if err != nil || len(uids) != 1 || uids[0] != 1 {
		t.Fatalf("sent to an address: %v, %v", uids, err)
	}
	hs, err := c.Headers(uids)
	want := "me+later@example.com other@example.com me+news@example.com me@example.com box@example.com me+blind@example.com"
	if err != nil || len(hs) != 1 || strings.Join(hs[0].To, " ") != want {
		t.Fatalf("recipients: %+v, %v", hs, err)
	}
	l, err := mail.Parse([]byte(raw))
	if err != nil || len(l.Files) != 2 || l.Files[0].Name != "Café.pdf" || string(l.Files[0].Data) != "%PDF-" || l.Files[1].Name != "book.EPUB" ||
		l.HTML != "<p>Here they are.</p>\n" {
		t.Fatalf("letter = %+v, %v", l, err)
	}
}

func TestAddress(t *testing.T) {
	for in, want := range map[string]string{" Me+Any.thing@Example.com ": "me+any.thing@example.com", "me@localhost": "", "me": "",
		"a@b.example, c@d.example": "", "Me <me@example.com>": "", "a b@example.com": ""} {
		if got := mail.Address(in); got != want {
			t.Errorf("Address(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestServer(t *testing.T) {
	for address, want := range map[string]string{
		"a@gmail.com": "imap.gmail.com:993", "a@Fastmail.com": "imap.fastmail.com:993", "a@example.org": "imap.example.org:993",
		"a@proton.me": "127.0.0.1:1143", "nope": "",
	} {
		if got := mail.Server(address); got != want {
			t.Errorf("Server(%q) = %q, want %q", address, got, want)
		}
	}
	if got := mail.WithPort("mail.example.org:143"); got != "mail.example.org:143" {
		t.Errorf("WithPort kept = %q", got)
	}
}
