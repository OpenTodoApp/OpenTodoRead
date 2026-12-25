package server

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/mail/mailtest"
)

// sentTo is a letter with the address it was sent to.
func sentTo(to, letter string) string { return "To: " + to + "\r\n" + letter }

// plainLetter is one a person writes, with no sign of a list.
func plainLetter(from, subject string, at time.Time, rest string) string {
	return "From: " + from + "\r\nSubject: " + subject + "\r\nDate: " + at.UTC().Format(time.RFC1123Z) +
		"\r\nMessage-ID: <" + strings.ReplaceAll(subject, " ", ".") + "@example.com>\r\n" + rest
}

func smallBook(t *testing.T) []byte {
	t.Helper()
	var file bytes.Buffer
	z := zip.NewWriter(&file)
	for _, f := range [][2]string{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container><rootfiles><rootfile full-path="book.opf"/></rootfiles></container>`},
		{"book.opf", `<package><metadata><title>Autumn at the Harbour</title></metadata><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`},
		{"a.xhtml", `<html><body><p>Boats at dawn.</p></body></html>`},
	} {
		w, err := z.CreateHeader(&zip.FileHeader{Name: f[0], Method: zip.Store})
		if err == nil {
			_, err = w.Write([]byte(f[1]))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return file.Bytes()
}

func TestLettersSentToTheAddressesOfThePerson(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	m := mailtest.New(t)
	s.MailTLS = m.Client
	now := time.Now()
	const news, later = "me+news@example.com", "me+anything@example.com"
	m.Add("INBOX", 1, plainLetter("Anna <anna@example.com>", "Dinner", now.Add(-5*time.Hour), "\r\nAre you in tonight?\r\n"))
	m.Add("INBOX", 2, sentTo(news, mailtest.Letter("Harbour Weekly <hello@harbour.example>", "Five ports", now.Add(-4*time.Hour), "<p>Ports.</p>")))
	m.Add("INBOX", 3, sentTo(news, plainLetter("Harbour Weekly <confirm@harbour.example>", "Confirm your subscription", now.Add(-3*time.Hour), "\r\nPress the link.\r\n")))
	// Longer than the person's: a mail server finds it too.
	m.Add("INBOX", 4, sentTo("x"+news, mailtest.Letter("Other <other@news.example>", "Not mine", now.Add(-2*time.Hour), "<p>No.</p>")))
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	set := func(want int, list ...map[string]string) map[string]any {
		t.Helper()
		return b.must(want, "PUT", "/api/v1/mail/addresses", map[string]any{"addresses": list})
	}
	titles := func() string {
		t.Helper()
		var out []string
		for _, show := range []string{"unread", "later"} {
			for _, x := range b.must(200, "GET", "/api/v1/items?show="+show, nil)["items"].([]any) {
				out = append(out, show+": "+fmt.Sprint(x.(map[string]any)["title"]))
			}
		}
		return strings.Join(out, "|")
	}
	set(404, map[string]string{"address": news, "for": "newsletters"})
	b.must(200, "PUT", "/api/v1/mail", map[string]any{"address": m.User, "host": m.Addr(), "password": m.Password, "mode": "senders"})
	set(400, map[string]string{"address": "nobody", "for": "newsletters"})
	set(400, map[string]string{"address": news, "for": "spam"})
	set(400, map[string]string{"address": news, "for": "newsletters"}, map[string]string{"address": strings.ToUpper(news), "for": "later"})
	if got := titles(); got != "" {
		t.Fatalf("before any address: %s", got)
	}

	// Once written, what was already sent to it comes in: the newsletter as a source, its confirmation in Later.
	got := set(200, map[string]string{"address": " Me+News@Example.com ", "for": "newsletters"}, map[string]string{"address": later, "for": "later"})
	if fmt.Sprint(got["addresses"]) != fmt.Sprintf("[map[address:%s for:newsletters] map[address:%s for:later]]", news, later) {
		t.Fatalf("addresses: %v", got["addresses"])
	}
	all := titles()
	if !strings.Contains(all, "unread: Five ports") || !strings.Contains(all, "later: Confirm your subscription") || strings.Contains(all, "Not mine") || strings.Contains(all, "Dinner") {
		t.Fatalf("already sent: %s", all)
	}
	sources := func() (out string, id string) {
		for _, x := range b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any) {
			x := x.(map[string]any)
			out += fmt.Sprint(x["title"], ";")
			if x["title"] == "Harbour Weekly" {
				id = x["id"].(string)
			}
		}
		return out, id
	}
	names, harbour := sources()
	if harbour == "" || strings.Count(names, "Harbour") != 1 {
		t.Fatalf("sources: %s", names)
	}

	// A letter forwarded for Later, with a book, a broken PDF and a file of another kind; read twice, kept once.
	book := base64.StdEncoding.EncodeToString(smallBook(t))
	m.Add("INBOX", 5, sentTo(later, plainLetter("Me <me@example.com>", "Fwd: The programme", now.Add(-time.Hour),
		"Content-Type: multipart/mixed; boundary=b\r\n\r\n--b\r\nContent-Type: text/html\r\n\r\n<p>See the programme.</p><script>alert(1)</script>\r\n"+
			"--b\r\nContent-Type: application/octet-stream; name=programme.epub\r\nContent-Transfer-Encoding: base64\r\n\r\n"+book+"\r\n"+
			"--b\r\nContent-Type: application/pdf; name=broken.pdf\r\n\r\n%PDF-1.4 no\r\n"+
			"--b\r\nContent-Type: application/zip; name=x.zip\r\n\r\nPK\r\n--b--\r\n")))
	b.must(200, "POST", "/api/v1/mail/check", nil)
	b.must(200, "POST", "/api/v1/mail/check", nil)
	letters, files := 0, 0
	for _, x := range b.must(200, "GET", "/api/v1/items?show=later", nil)["items"].([]any) {
		it := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", x.(map[string]any)["id"]), nil)["item"].(map[string]any)
		switch {
		case it["title"] == "The programme":
			letters++
			if strings.Contains(fmt.Sprint(it["content"]), "<script") {
				t.Fatalf("not cleaned: %v", it["content"])
			}
		case it["title"] != "Confirm your subscription":
			files++
		}
	}
	if letters != 1 || files != 1 {
		t.Fatalf("in Later: %d letters, %d files", letters, files)
	}

	// Unfollowed, a newsletter is refused: its next letter does not bring it back.
	b.must(204, "DELETE", "/api/v1/sources/"+harbour, nil)
	m.Add("INBOX", 6, sentTo(news, mailtest.Letter("Harbour Weekly <hello@harbour.example>", "Six ports", now.Add(-time.Minute), "<p>Ports.</p>")))
	b.must(200, "POST", "/api/v1/mail/check", nil)
	if names, id := sources(); id != "" {
		t.Fatalf("followed again: %s", names)
	}

	// An agent sees the addresses and cannot change them; disconnecting forgets them.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	agent.must(403, "PUT", "/api/v1/mail/addresses", map[string]any{"addresses": []any{}})
	if got, failed := tool(t, agent, "mail_newsletters", nil); failed || len(got["addresses"].([]any)) != 2 {
		t.Fatalf("mail_newsletters %v", got)
	}
	(&browser{t: t, s: s}).must(401, "PUT", "/api/v1/mail/addresses", map[string]any{"addresses": []any{}})
	b.must(200, "DELETE", "/api/v1/mail", nil)
	if list, err := s.Store.MailAddresses(t.Context()); err != nil || len(list) != 0 {
		t.Fatalf("addresses kept: %v, %v", list, err)
	}
	for _, c := range m.Commands() {
		if strings.Contains(c, "STORE") || strings.Contains(c, "SELECT") || strings.Contains(c, "MOVE") || strings.Contains(c, "EXPUNGE") {
			t.Fatalf("the mailbox was changed: %v", m.Commands())
		}
	}
}
