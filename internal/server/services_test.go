package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/services/servicestest"
)

// serviceNow is a service as the app sees it.
func serviceNow(b *browser, name string) map[string]any {
	b.t.Helper()
	for _, v := range b.must(200, "GET", "/api/v1/services", nil)["services"].([]any) {
		if v := v.(map[string]any); v["name"] == name {
			return v
		}
	}
	b.t.Fatalf("no service %s", name)
	return nil
}

func pass(t *testing.T, s *Server, name string) {
	t.Helper()
	if _, err := s.servicePass(t.Context(), name); err != nil {
		t.Fatal(err)
	}
}

// withNotion is a server connected to a pretend Notion, with one article kept before that.
func withNotion(t *testing.T, before bool) (*Server, *browser, *servicestest.Notion, int64) {
	t.Helper()
	fake := servicestest.NewNotion(t)
	s := newServer(t, "http://localhost:8080", false)
	s.notionAPI = fake.URL
	b := signedUp(t, s)
	id := keepOne(t, s, b, "Why SQLite", "A single file and the rest of it")
	v := b.must(200, "PUT", "/api/v1/services/notion", map[string]any{"secret": "ntn_good", "page": "p-reading", "before": before,
		"choices": map[string]any{"what": "all", "text": true, "lang": "en"}})
	if v["connected"] != true || v["account"] != "Ada's notes" || v["address"] != "https://www.notion.so/d1" {
		t.Fatalf("connected: %v", v)
	}
	return s, b, fake, id
}

func TestServicesConnectToNotion(t *testing.T) {
	fake := servicestest.NewNotion(t)
	s := newServer(t, "http://localhost:8080", false)
	s.notionAPI = fake.URL
	b := signedUp(t, s)
	if v := serviceNow(b, "notion"); v["connected"] != false {
		t.Fatalf("before: %v", v)
	}
	if v := b.must(200, "POST", "/api/v1/services/notion/try", map[string]any{"secret": "ntn_bad"}); v["ok"] != false || v["why"] != "token" {
		t.Fatalf("a wrong token: %v", v)
	}
	v := b.must(200, "POST", "/api/v1/services/notion/try", map[string]any{"secret": " ntn_good "})
	if v["ok"] != true || v["account"] != "Ada's notes" || len(v["pages"].([]any)) != 2 {
		t.Fatalf("tried: %v", v)
	}
	b.must(400, "PUT", "/api/v1/services/notion", map[string]any{"secret": "ntn_good"}) // no page
	b.must(400, "PUT", "/api/v1/services/notion", map[string]any{"secret": "ntn_bad", "page": "p-reading"})
	b.must(400, "PUT", "/api/v1/services/notion", map[string]any{"secret": "ntn_good", "page": "p-reading", "choices": map[string]any{"what": "some"}})
	b.must(404, "PUT", "/api/v1/services/fax", map[string]any{})
	b.must(409, "PUT", "/api/v1/services/notion/choices", map[string]any{"what": "all"})
	b.must(409, "POST", "/api/v1/services/notion/send", nil)
	if fake.Columns != nil || serviceNow(b, "notion")["connected"] != false {
		t.Fatal("something was made by trying")
	}

	// It is the person who connects, in the app: not a token, and nobody signed out.
	token := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)
	agent := &browser{t: t, s: s, token: token}
	agent.must(403, "PUT", "/api/v1/services/notion", map[string]any{"secret": "ntn_good", "page": "p-reading"})
	agent.must(403, "POST", "/api/v1/services/notion/try", map[string]any{"secret": "ntn_good"})
	agent.must(403, "DELETE", "/api/v1/services/notion", nil)
	agent.must(200, "GET", "/api/v1/services", nil)
	out := &browser{t: t, s: s}
	out.must(401, "GET", "/api/v1/services", nil)
	out.must(401, "PUT", "/api/v1/services/notion/choices", map[string]any{"what": "all"})
}

func TestServicesSendWhatIsKept(t *testing.T) {
	s, b, fake, id := withNotion(t, true)
	if v := serviceNow(b, "notion"); v["waiting"].(float64) != 1 || v["sent"].(float64) != 0 {
		t.Fatalf("waiting: %v", v)
	}
	at := fmt.Sprintf("/api/v1/memory/%d", id)
	b.must(201, "POST", at+"/marks", map[string]any{"quote": "single file", "at": 0, "note": "enough for me"})
	pass(t, s, "notion")
	if len(fake.Pages) != 1 || !strings.Contains(fake.Pages[0].Markdown, "> single file\n\nenough for me") || !strings.Contains(fake.Pages[0].Markdown, "## Text\n\nA single file") {
		t.Fatalf("sent: %+v", fake.Pages)
	}
	if read := fake.Pages[0].Properties[fake.Columns["Open in Read"]]["url"]; read != fmt.Sprintf("http://localhost:8080/memory?kept=%d", id) {
		t.Fatalf("the way back: %v in %v", read, fake.Columns)
	}
	v := serviceNow(b, "notion")
	if v["waiting"].(float64) != 0 || v["sent"].(float64) != 1 || v["checkedAt"] == nil || strings.Contains(fmt.Sprint(v), "ntn_good") {
		t.Fatalf("after: %v", v)
	}

	// Nothing changed: nothing is asked of Notion.
	calls := len(fake.Calls)
	pass(t, s, "notion")
	if len(fake.Calls) != calls {
		t.Fatalf("asked for nothing: %v", fake.Calls[calls:])
	}

	// A later highlight and a note go to the same page.
	b.must(201, "POST", at+"/marks", map[string]any{"quote": "the rest", "at": 0})
	b.must(204, "PATCH", at, map[string]any{"note": "for Anna"})
	pass(t, s, "notion")
	if len(fake.Pages) != 1 || !strings.Contains(fake.Pages[0].Markdown, "> the rest") || !strings.Contains(fake.Pages[0].Markdown, "for Anna") {
		t.Fatalf("again: %+v", fake.Pages[0])
	}

	// Forgotten in Read, it stays in Notion.
	b.must(204, "DELETE", at, nil)
	pass(t, s, "notion")
	if len(fake.Pages) != 1 || fake.Pages[0].Trash || serviceNow(b, "notion")["sent"].(float64) != 0 {
		t.Fatalf("forgotten: %+v", serviceNow(b, "notion"))
	}

	// Disconnecting leaves what went, and stops.
	b.must(204, "DELETE", "/api/v1/services/notion", nil)
	keepOne(t, s, b, "Another", "Something else")
	pass(t, s, "notion")
	if len(fake.Pages) != 1 || serviceNow(b, "notion")["connected"] != false {
		t.Fatal("sent after disconnecting")
	}
}

func TestServicesSendOnlyFromNowOn(t *testing.T) {
	s, b, fake, id := withNotion(t, false)
	pass(t, s, "notion")
	if len(fake.Pages) != 0 {
		t.Fatal("what was kept before went too")
	}
	keepOne(t, s, b, "New", "New words")
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/memory/%d", id), map[string]any{"note": "changed today"}) // touched now, so it goes
	pass(t, s, "notion")
	if len(fake.Pages) != 2 {
		t.Fatalf("%d pages", len(fake.Pages))
	}
}

func TestServicesWhenNotionFails(t *testing.T) {
	s, b, fake, id := withNotion(t, true)
	at := fmt.Sprintf("/api/v1/memory/%d", id)

	// Asked to wait, it keeps its place.
	fake.Do(func() { fake.Say = 429 })
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); v["why"] != "busy" || v["waiting"].(float64) != 1 || len(fake.Pages) != 0 {
		t.Fatalf("busy: %v", v)
	}
	// The answer is lost after the page was made: it is found, not made twice.
	fake.Do(func() { fake.Lose = true })
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); v["why"] != "busy" && v["why"] != "unreachable" {
		t.Fatalf("lost: %v", v)
	}
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); len(fake.Pages) != 1 || v["sent"].(float64) != 1 || v["why"] != nil {
		t.Fatalf("found: %d %v", len(fake.Pages), v)
	}

	// Taken away there, it is not made again.
	fake.Do(func() { fake.Pages[0].Trash = true })
	b.must(204, "PATCH", at, map[string]any{"note": "again"})
	pass(t, s, "notion")
	b.must(204, "PATCH", at, map[string]any{"note": "and again"})
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); len(fake.Pages) != 1 || v["sent"].(float64) != 0 || v["waiting"].(float64) != 0 {
		t.Fatalf("removed there: %v", v)
	}

	// The token no longer works: nothing is lost, and a new one goes on with the same database.
	c, err := s.Store.Service(t.Context(), "notion")
	if err != nil {
		t.Fatal(err)
	}
	c.Secret = "ntn_old"
	if err := s.Store.ConnectService(t.Context(), *c, false); err != nil {
		t.Fatal(err)
	}
	keepOne(t, s, b, "Kept meanwhile", "Words")
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); v["why"] != "token" || v["waiting"].(float64) != 1 {
		t.Fatalf("an old token: %v", v)
	}
	b.must(200, "PUT", "/api/v1/services/notion/choices", map[string]any{"text": false})
	v := b.must(200, "PUT", "/api/v1/services/notion", map[string]any{"secret": "ntn_good"})
	if v["choices"].(map[string]any)["text"] != false {
		t.Fatalf("the choices were lost: %v", v)
	}
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); len(fake.Pages) != 2 || v["why"] != nil || v["sent"].(float64) != 1 {
		t.Fatalf("a new token: %d %v", len(fake.Pages), v)
	}

	// The database is gone: it says so, and makes no other by itself.
	fake.Do(func() { fake.Gone = true })
	keepOne(t, s, b, "One more", "Words")
	pass(t, s, "notion")
	if v := serviceNow(b, "notion"); v["why"] != "place" || v["problem"] == "" {
		t.Fatalf("no database: %v", v)
	}
}

// One thing a service refuses is named, and the others go.
func TestServicesGoOnAfterARefusal(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		raw, _ := io.ReadAll(r.Body)
		var v struct {
			Type string
			Data struct{ Title string }
		}
		_ = json.Unmarshal(raw, &v)
		if r.Header.Get("Webhook-Signature") == "" {
			t.Error("not signed")
		}
		if v.Data.Title == "Odd" {
			w.WriteHeader(400)
			return
		}
		got = append(got, v.Type+" "+v.Data.Title)
	}))
	defer srv.Close()
	s := newServer(t, "http://localhost:8080", false)
	b := signedUp(t, s)
	b.must(400, "PUT", "/api/v1/services/hook", map[string]any{"address": "ftp://x"})
	v := b.must(200, "PUT", "/api/v1/services/hook", map[string]any{"address": srv.URL + "/webhook/very-secret-path"})
	if v["address"] != srv.URL || strings.Contains(fmt.Sprint(v), "very-secret") {
		t.Fatalf("the hook's address: %v", v)
	}
	odd := keepOne(t, s, b, "Odd", "Words")
	keepOne(t, s, b, "Even", "Words")
	pass(t, s, "hook")
	v = serviceNow(b, "hook")
	refused := v["refused"].([]any)
	if strings.Join(got, ",") != "test ,kept.saved Even" || v["sent"].(float64) != 1 || len(refused) != 1 || refused[0].(map[string]any)["title"] != "Odd" || v["why"] != nil {
		t.Fatalf("refused: %v %v", got, v)
	}
	even := int64(0)
	if n, err := s.Store.ServiceThing(t.Context(), "hook", odd); err != nil || n.Refused == "" {
		t.Fatal(n, err)
	}
	for _, k := range b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any) {
		if k := k.(map[string]any); k["title"] == "Even" {
			even = int64(k["id"].(float64))
		}
	}
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/memory/%d", even), nil)
	pass(t, s, "hook")
	if got[len(got)-1] != "kept.removed " {
		t.Fatalf("forgotten: %v", got)
	}
}

func TestServicesOnlyWhatIsMarked(t *testing.T) {
	fake := servicestest.NewFolder(t)
	s := newServer(t, "http://localhost:8080", false)
	b := signedUp(t, s)
	plain := keepOne(t, s, b, "Plain", "Nothing marked here")
	marked := keepOne(t, s, b, "Marked", "The words I liked")
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%d/marks", marked), map[string]any{"quote": "words", "at": 0})
	where := map[string]any{"address": fake.URL + "/dav/Read", "user": "ada", "secret": "app-pass", "before": true, "choices": map[string]any{"what": "marked", "text": false}}
	b.must(200, "PUT", "/api/v1/services/folder", where)
	pass(t, s, "folder")
	file := func(title string) string {
		for name, text := range fake.Files {
			if strings.Contains(name, title) {
				return text
			}
		}
		return ""
	}
	if len(fake.Files) != 1 || !strings.Contains(file("Marked"), "words") || strings.Contains(file("Marked"), "The words I liked") {
		t.Fatalf("files: %v", fake.Files)
	}
	// Everything, with the text: what is there is brought up to date, and the rest is added.
	b.must(200, "PUT", "/api/v1/services/folder/choices", map[string]any{"what": "all", "text": true})
	pass(t, s, "folder")
	if len(fake.Files) != 2 || !strings.Contains(file("Marked"), "The words I liked") || file("Plain") == "" {
		t.Fatalf("files: %v (%d)", fake.Files, plain)
	}
	// The saved password goes only to the address it was given for.
	delete(where, "secret")
	b.must(200, "PUT", "/api/v1/services/folder", where)
	where["address"] = fake.URL + "/dav/Elsewhere"
	b.must(400, "PUT", "/api/v1/services/folder", where)
}

func TestServicesForAgents(t *testing.T) {
	s, b, fake, id := withNotion(t, true)
	token := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)
	agent := &browser{t: t, s: s, token: token}
	call := func(name string, args map[string]any) string {
		return fmt.Sprint(agent.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})["result"])
	}
	if out := call("list_services", nil); !strings.Contains(out, "Ada's notes") || strings.Contains(out, "ntn_good") {
		t.Fatalf("list: %s", out)
	}
	if out := call("send_to_service", map[string]any{"name": "notion"}); !strings.Contains(out, `"sent": 1`) || len(fake.Pages) != 1 {
		t.Fatalf("send: %s", out)
	}
	b.must(200, "POST", "/api/v1/services/notion/send", nil)
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%d/marks", id), map[string]any{"quote": "file", "at": 0})
	if out := call("set_service_choices", map[string]any{"name": "notion", "text": false}); !strings.Contains(out, `"text": false`) || !strings.Contains(out, `"what": "all"`) {
		t.Fatalf("choices: %s", out)
	}
	pass(t, s, "notion")
	if strings.Contains(fake.Pages[0].Markdown, "## Text") {
		t.Fatalf("with its text:\n%s", fake.Pages[0].Markdown)
	}
	if out := call("send_to_service", map[string]any{"name": "folder"}); !strings.Contains(out, "Connect it first") {
		t.Fatalf("not connected: %s", out)
	}
}

func TestServicesOnTheDemo(t *testing.T) {
	s, _ := demoServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	for _, c := range [][2]string{{"POST", "notion/try"}, {"PUT", "notion"}, {"DELETE", "notion"}, {"PUT", "notion/choices"}, {"POST", "notion/send"}} {
		b.must(403, c[0], "/api/v1/services/"+c[1], map[string]any{})
	}
}

// One thing the service trips on is named and passed over; a service that is down holds everything (OpenSpec: services, "What
// is kept arrives by itself").
func TestServicesOneThingDoesNotHoldTheOthers(t *testing.T) {
	var got []string
	down := false
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if down || strings.Contains(string(body), "Cursed") {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var in struct{ Data struct{ Title string } }
		_ = json.Unmarshal(body, &in)
		got = append(got, in.Data.Title)
	}))
	t.Cleanup(hook.Close)
	s := newServer(t, "http://localhost:8080", false)
	b := signedUp(t, s)
	b.must(200, "PUT", "/api/v1/services/hook", map[string]any{"address": hook.URL})
	got = nil
	keepOne(t, s, b, "Cursed", "It breaks the flow of the person")
	pass(t, s, "hook")
	if v := serviceNow(b, "hook"); v["waiting"].(float64) != 1 || v["why"] != "unreachable" {
		t.Fatalf("alone, it may be the service: %v", v)
	}
	down = true
	keepOne(t, s, b, "First", "Good words")
	pass(t, s, "hook")
	if v := serviceNow(b, "hook"); v["waiting"].(float64) != 2 || len(v["refused"].([]any)) != 0 {
		t.Fatalf("down: %v", v)
	}
	down = false
	keepOne(t, s, b, "Second", "More good words")
	pass(t, s, "hook")
	v := serviceNow(b, "hook")
	if fmt.Sprint(got) != "[First Second]" || v["waiting"].(float64) != 0 || v["why"] != nil {
		t.Fatalf("got %v, then %v", got, v)
	}
	if refused := v["refused"].([]any); len(refused) != 1 || refused[0].(map[string]any)["title"] != "Cursed" || refused[0].(map[string]any)["why"] != "answered 500" {
		t.Fatalf("refused: %v", refused)
	}
	pass(t, s, "hook")
	if len(got) != 2 {
		t.Fatalf("sent twice: %v", got)
	}
}
