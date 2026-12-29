package server

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/mail/mailtest"
)

func TestNewslettersFromTheMailbox(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	m := mailtest.New(t)
	s.MailTLS = m.Client
	now := time.Now()
	m.Add("INBOX", 1, "From: Anna <anna@example.com>\r\nSubject: Cena?\r\nDate: "+now.Add(-3*time.Hour).Format(time.RFC1123Z)+"\r\n\r\nci sei stasera?\r\n")
	m.Add("INBOX", 2, mailtest.Letter("Stratechery <email@stratechery.com>", "Apple e Google", now.Add(-48*time.Hour),
		`<h1>Apple e Google</h1><p>Il rinnovo dell’accordo.</p><script>alert(1)</script><img src="https://t.example.com/open.gif">`))
	m.Add("INBOX", 3, mailtest.Letter("Stratechery <email@stratechery.com>", "Netflix", now.Add(-24*time.Hour), "<p>Netflix.</p>"))
	m.Add("INBOX", 4, mailtest.Letter("Morning Brew <crew@morningbrew.com>", "Il mercato", now.Add(-5*time.Hour), "<p>Mercato.</p>"))
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})

	if got := b.must(200, "GET", "/api/v1/mail", nil); got["connected"] != false {
		t.Fatalf("not connected: %v", got)
	}
	if got := b.must(200, "GET", "/api/v1/mail/server?address=me@fastmail.com", nil); got["host"] != "imap.fastmail.com:993" {
		t.Fatalf("server: %v", got)
	}
	b.must(404, "POST", "/api/v1/mail/check", nil)
	connect := map[string]any{"address": m.User, "host": m.Addr(), "password": "wrong-secret", "mode": "senders"}
	if _, got := b.call("PUT", "/api/v1/mail", connect); fmt.Sprint(got["error"]) == "" || strings.Contains(fmt.Sprint(got), "wrong-secret") {
		t.Fatalf("wrong password: %v", got)
	}
	b.must(400, "PUT", "/api/v1/mail", map[string]any{"address": m.User, "host": m.Addr(), "password": m.Password, "folder": "Nope"})
	connect["password"] = m.Password
	got := b.must(200, "PUT", "/api/v1/mail", connect)
	if got["connected"] != true || got["host"] != m.Addr() || got["mode"] != "senders" || strings.Contains(fmt.Sprint(got), m.Password) {
		t.Fatalf("connected, without the password: %v", got)
	}
	// Only newsletters are listed: Anna wrote as a person, and nothing of her letter is kept.
	senders := got["senders"].([]any)
	if len(senders) != 2 || strings.Contains(fmt.Sprint(got), "anna") || strings.Contains(fmt.Sprint(got), "Cena") {
		t.Fatalf("senders: %v", senders)
	}
	strat := senders[1].(map[string]any)
	if strat["address"] != "email@stratechery.com" || strat["name"] != "Stratechery" || strat["lastSubject"] != "Netflix" ||
		strat["perWeek"] != 0.5 || strat["following"] != false {
		t.Fatalf("stratechery: %v", strat)
	}
	if box, err := s.Store.Mailbox(t.Context()); err != nil || box.Password != m.Password {
		t.Fatalf("the password is kept, in the secrets file: %v", err)
	}

	// Following reads its last 30 days at once; dismissing hides the other.
	got = b.must(200, "POST", "/api/v1/mail/senders", map[string]any{"follow": []string{"email@stratechery.com"},
		"dismiss": []string{"crew@morningbrew.com"}, "folder": "Lettere"})
	for _, x := range got["senders"].([]any) {
		x := x.(map[string]any)
		if (x["address"] == "email@stratechery.com") != (x["following"] == true) || (x["address"] == "crew@morningbrew.com") != (x["dismissed"] == true) {
			t.Fatalf("after choosing: %v", x)
		}
	}
	items := b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("newsletters: %v", items)
	}
	first := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", items[1].(map[string]any)["id"]), nil)["item"].(map[string]any)
	if first["title"] != "Apple e Google" || first["author"] != "Stratechery" || strings.Contains(fmt.Sprint(first["content"]), "<script") ||
		strings.Contains(fmt.Sprint(first["content"]), "t.example.com/open.gif\"") {
		t.Fatalf("a newsletter, cleaned, images through this server: %v", first)
	}
	sources := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)
	if len(sources) != 1 || sources[0].(map[string]any)["folder"] != "Lettere" {
		t.Fatalf("its source: %v", sources)
	}

	// A new letter arrives: a pass reads it, once.
	m.Add("INBOX", 5, mailtest.Letter("Stratechery <email@stratechery.com>", "Microsoft", now.Add(-time.Hour), "<p>Microsoft.</p>"))
	b.must(200, "POST", "/api/v1/mail/check", nil)
	b.must(200, "POST", "/api/v1/mail/check", nil)
	if n := len(b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any)); n != 3 {
		t.Fatalf("after a new letter: %d", n)
	}
	if f := b.must(200, "GET", "/api/v1/mail/folders", nil)["folders"].([]any); len(f) != 2 {
		t.Fatalf("folders: %v", f)
	}
	for _, c := range m.Commands() {
		if strings.Contains(c, "STORE") || strings.Contains(c, "SELECT") || strings.Contains(c, "MOVE") || strings.Contains(c, "EXPUNGE") {
			t.Fatalf("the mailbox was changed: %v", m.Commands())
		}
	}

	// Agents see and choose senders, and read the mailbox; connecting stays a person's, in the app.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	agent.must(403, "PUT", "/api/v1/mail", connect)
	agent.must(403, "DELETE", "/api/v1/mail", nil)
	if got, failed := tool(t, agent, "mail_newsletters", nil); failed || got["connected"] != true || len(got["senders"].([]any)) != 2 {
		t.Fatalf("mail_newsletters %v", got)
	}
	if got, failed := tool(t, agent, "follow_newsletters", map[string]any{"follow": []string{"crew@morningbrew.com"}}); failed {
		t.Fatalf("follow_newsletters %v", got)
	}
	if n := len(b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any)); n != 4 {
		t.Fatalf("after following by MCP: %d", n)
	}
	if got, failed := tool(t, agent, "follow_newsletters", map[string]any{"follow": []string{"nobody@example.com"}}); !failed {
		t.Fatalf("an unknown sender %v", got)
	}
	if got, failed := tool(t, agent, "check_mail", nil); failed || got["problem"] != nil {
		t.Fatalf("check_mail %v", got)
	}

	// Disconnecting forgets the password and the senders; what was read stays.
	if got := b.must(200, "DELETE", "/api/v1/mail", nil); got["connected"] != false {
		t.Fatalf("disconnected: %v", got)
	}
	if box, err := s.Store.Mailbox(t.Context()); err == nil {
		t.Fatalf("the mailbox stayed: %+v", box.Address)
	}
	if n := len(b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any)); n != 4 {
		t.Fatalf("kept after disconnecting: %d", n)
	}
}

func TestMailboxOfAWholeFolder(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	m := mailtest.New(t)
	s.MailTLS = m.Client
	now := time.Now()
	m.Add("Newsletter", 1, mailtest.Letter("A <a@news.example>", "Uno", now.Add(-2*time.Hour), "<p>Uno.</p>"))
	m.Add("Newsletter", 2, "From: B <b@news.example>\r\nSubject: Due\r\nDate: "+now.Add(-time.Hour).Format(time.RFC1123Z)+"\r\n\r\nDue.\r\n")
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	got := b.must(200, "PUT", "/api/v1/mail", map[string]any{"address": m.User, "host": m.Addr(), "password": m.Password,
		"folder": "Newsletter", "mode": "folder"})
	if len(got["senders"].([]any)) != 2 {
		t.Fatalf("every sender of the folder: %v", got)
	}
	if n := len(b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any)); n != 2 {
		t.Fatalf("every letter of the folder: %d", n)
	}
}

func TestAnAddressForNewsletters(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	m := mailtest.New(t)
	s.MailTLS = m.Client
	now := time.Now()
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(404, "POST", "/api/v1/mail/address", nil)
	b.must(200, "PUT", "/api/v1/mail", map[string]any{"address": m.User, "host": m.Addr(), "password": m.Password})
	first := b.must(200, "POST", "/api/v1/mail/address", nil)["letters"].(string)
	if !regexp.MustCompile(`^me\+read-[a-z2-7]{12}@example\.com$`).MatchString(first) {
		t.Fatalf("the address: %q", first)
	}
	letter := func(uid uint32, from, to, subject string) {
		m.Add("INBOX", uid, "To: "+to+"\r\n"+mailtest.Letter(from, subject, now.Add(-time.Duration(100-uid)*time.Minute), "<p>"+subject+".</p>"))
	}
	unread := func() int {
		t.Helper()
		b.must(200, "POST", "/api/v1/mail/check", nil)
		return len(b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any))
	}
	// Who writes to the address is followed by itself, a letter without a list too, such as the one that asks to confirm;
	// who writes to the person is only listed, or not even that.
	letter(1, "Uno <uno@news.example>", strings.ToUpper(first), "Uno")
	m.Add("INBOX", 2, "Delivered-To: "+first+"\r\nFrom: Due <due@news.example>\r\nSubject: Confirm\r\nDate: "+
		now.Add(-time.Hour).Format(time.RFC1123Z)+"\r\n\r\nConfirm.\r\n")
	letter(3, "Tre <tre@news.example>", m.User, "Tre")
	m.Add("INBOX", 4, "From: Anna <anna@example.com>\r\nTo: "+m.User+"\r\nSubject: Cena\r\nDate: "+now.Add(-time.Hour).Format(time.RFC1123Z)+"\r\n\r\nCena?\r\n")
	if n := unread(); n != 2 {
		t.Fatalf("letters to the address: %d", n)
	}
	if got := b.must(200, "GET", "/api/v1/mail", nil); len(got["senders"].([]any)) != 3 || strings.Contains(fmt.Sprint(got), "anna") {
		t.Fatalf("senders: %v", got)
	}

	// A sender the person stops following does not come back by itself.
	for _, x := range b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any) {
		if x := x.(map[string]any); x["title"] == "Uno" {
			b.must(204, "DELETE", fmt.Sprintf("/api/v1/sources/%v", x["id"]), nil)
		}
	}
	letter(5, "Uno <uno@news.example>", first, "Ancora uno")
	if n := unread(); n != 1 {
		t.Fatalf("after leaving one: %d", n)
	}

	// A new address ends the one of before, for an agent too; without one, nobody is followed by itself.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	got, failed := tool(t, agent, "newsletter_address", nil)
	second, _ := got["letters"].(string)
	if failed || second == "" || second == first {
		t.Fatalf("newsletter_address: %v", got)
	}
	letter(6, "Quattro <quattro@news.example>", first, "Quattro")
	letter(7, "Cinque <cinque@news.example>", second, "Cinque")
	if n := unread(); n != 2 {
		t.Fatalf("only to the new address: %d", n)
	}
	if got := b.must(200, "DELETE", "/api/v1/mail/address", nil); got["letters"] != nil {
		t.Fatalf("ended: %v", got)
	}
	letter(8, "Sei <sei@news.example>", second, "Sei")
	if n := unread(); n != 2 {
		t.Fatalf("after ending it: %d", n)
	}
}

func TestMailClosedToTokensAndTheDemo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "PUT", "/api/v1/mail", map[string]any{"address": "me@example.com", "password": "x"})
	b.must(403, "POST", "/api/v1/mail/check", nil)
	b.must(403, "POST", "/api/v1/mail/address", nil)
}
