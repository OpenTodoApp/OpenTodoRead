package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

const serviceBody = `<html><body><article>
<p>The harbour wakes before the town does. By four the boats are back, and the first crates are on the quay.</p>
<p>%s Nobody shouts any more: a screen counts down, and a thumb decides what the octopus is worth today. <script>alert(1)</script></p>
<p><img src="quay.jpg"> What is left goes to the smokehouse, which has bought the rest since nineteen sixty-one, and <a href="/harbour">more</a>.</p>
</article></body></html>`

// textService is a person's own service for the whole text. Its mode is how it answers; asked are the articles it was asked
// for, by their path.
type textService struct {
	*httptest.Server
	mu    sync.Mutex
	mode  string
	word  string
	asked []string
	heads http.Header
}

func newTextService(t *testing.T) *textService {
	ts := &textService{word: "First."}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ts.mu.Lock()
		defer ts.mu.Unlock()
		page, err := url.Parse(r.URL.Query().Get("url"))
		if err != nil || r.URL.Query().Get("key") != "k&1" {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}
		ts.asked, ts.heads = append(ts.asked, page.Path), r.Header
		switch ts.mode {
		case "down":
			http.Error(w, "<p>"+strings.Repeat("An error page, longer than the lines of the feed. ", 20), http.StatusServiceUnavailable)
		case "elsewhere":
			http.Redirect(w, r, page.String(), http.StatusFound)
		case "empty":
			fmt.Fprint(w, "<html><body><p>No.</p></body></html>")
		default:
			fmt.Fprintf(w, serviceBody, ts.word)
		}
	}))
	t.Cleanup(ts.Close)
	return ts
}

func (ts *textService) set(mode, word string) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.mode, ts.word, ts.asked = mode, word, nil
}

func (ts *textService) address() string { return ts.URL + "/text?key=k%261&url={url}" }

func TestTheWholeTextFromAServiceOfMine(t *testing.T) {
	s, b, f, ids, src := cutReader(t)
	ts := newTextService(t)
	choose := func(status int, address string) map[string]any {
		t.Helper()
		return b.must(status, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "textService": address})
	}
	chosen := func(answer map[string]any) any {
		return answer["sources"].([]any)[0].(map[string]any)["textService"]
	}
	at := func(name string) string { return "/api/v1/items/" + ids[name] }
	take := func(name string) (byService bool, content string) {
		t.Helper()
		it := b.must(200, "POST", at(name)+"/page", nil)["item"].(map[string]any)
		byService, _ = it["byService"].(bool)
		return byService, it["content"].(string)
	}

	// What is no address of a service, or does not answer, changes nothing.
	for _, wrong := range []string{"https://text.example.org/", "{url}", "https://{url}/", "ftp://text.example.org/{url}", "https://a:b@text.example.org/{url}",
		"https://text.example.org/{url}/" + strings.Repeat("a", serviceMost)} {
		if code := choose(400, wrong)["error"].(map[string]any)["code"]; code != "text_service" {
			t.Fatalf("%s: %v", wrong, code)
		}
	}
	ts.set("down", "")
	choose(502, ts.address())
	if got := chosen(b.must(200, "GET", "/api/v1/sources", nil)); got != nil {
		t.Fatalf("kept %v", got)
	}

	// An article whose page is gone was tried before there was a service.
	b.must(502, "POST", at("gone")+"/page", nil)

	ts.set("", "First.")
	if got := chosen(choose(200, " "+ts.address()+" ")); got != ts.address() {
		t.Fatalf("chosen %v", got)
	}
	ts.set("", "First.")
	asked := f.times("/cut")
	mine, content := take("cut")
	if !mine || !strings.Contains(content, "smokehouse") || strings.Contains(content, "script") || strings.Contains(content, "[…]") {
		t.Fatalf("by the service %v: %s", mine, content)
	}
	if !strings.Contains(content, f.URL+"/harbour") || !strings.Contains(content, "/api/v1/image?u=") {
		t.Fatalf("links and pictures start from the service: %s", content)
	}
	if f.times("/cut") != asked || len(ts.asked) != 1 || ts.asked[0] != "/cut" {
		t.Fatalf("page asked %d times, the service for %v", f.times("/cut")-asked, ts.asked)
	}
	if ts.heads.Get("Cookie") != "" || ts.heads.Get("Authorization") != "" || ts.heads.Get("Referer") != "" {
		t.Fatalf("the service got %v", ts.heads)
	}
	if b.found("smokehouse") != 1 {
		t.Fatal("the text is not searched")
	}
	if page, _ := item(b.must(200, "GET", at("gone"), nil)); page != "wanted" {
		t.Fatalf("what failed before the service is not tried again: %q", page)
	}

	// Down, sending elsewhere or without the text, the article's own page is read.
	for article, mode := range map[string]string{"kept": "down", "slow": "elsewhere", "comment": "empty"} {
		ts.set(mode, "")
		if mine, content := take(article); mine || !strings.Contains(content, "cannery") || strings.Contains(content, "error page") {
			t.Fatalf("%s: by the service %v: %s", mode, mine, content)
		}
	}

	// A text is looked at again where it came from, so that another place is not taken for an edit.
	later := func(mode, word string) map[string]any {
		t.Helper()
		ts.set(mode, word)
		if err := s.Store.LookLater(t.Context(), atoi(t, ids["cut"]), time.Unix(0, 0)); err != nil {
			t.Fatal(err)
		}
		if err := s.lookAgain(t.Context(), 0); err != nil {
			t.Fatal(err)
		}
		return b.must(200, "GET", at("cut"), nil)["item"].(map[string]any)
	}
	b.must(204, "PATCH", at("cut"), map[string]any{"later": "someday"})
	if it := later("down", ""); !strings.Contains(it["content"].(string), "First.") || f.times("/cut") != asked {
		t.Fatalf("down, the text became %v", it["content"])
	}
	if it := later("", "Second."); !strings.Contains(it["content"].(string), "Second.") || it["byService"] != true {
		t.Fatalf("not renewed: %v", it["content"])
	}

	// Without the service what it gave stays, and the page is asked again.
	if got := chosen(choose(200, "")); got != nil {
		t.Fatalf("still %v", got)
	}
	if it := later("", "Third."); !strings.Contains(it["content"].(string), "Second.") || len(ts.asked) != 0 {
		t.Fatalf("asked without being chosen: %v", ts.asked)
	}
	b.must(200, "DELETE", at("cut")+"/page", nil)
	if mine, content := take("cut"); mine || !strings.Contains(content, "cannery") {
		t.Fatalf("by the service %v: %s", mine, content)
	}
}

func TestTheServiceIsAskedAheadAndOverMCP(t *testing.T) {
	s, b, f, ids, src := cutReader(t)
	ts := newTextService(t)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	out, failed := tool(t, agent, "change_sources", map[string]any{"ids": []string{src}, "textService": ts.address()})
	if failed || out["sources"].([]any)[0].(map[string]any)["textService"] != ts.address() {
		t.Fatalf("change_sources %v", out)
	}
	tool(t, agent, "change_sources", map[string]any{"ids": []string{src}, "pages": "always"})
	if _, err := s.pagesPass(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if f.times("/cut")+f.times("/gone") != 0 {
		t.Fatal("the pages were asked though the service answers")
	}
	if out, failed := tool(t, agent, "read_article", map[string]any{"id": atoi(t, ids["gone"])}); failed || out["textFrom"] != "service" {
		t.Fatalf("read_article %v", out)
	}
}

func TestAServiceOnAPrivateNetworkIsRefused(t *testing.T) {
	s, b, _, _, src := cutReader(t)
	ts := newTextService(t)
	s.Client = outbound.New("test", false)
	for _, address := range []string{ts.address(), "http://localhost:1/{url}", "http://169.254.169.254/latest/meta-data/?u={url}"} {
		got := b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "textService": address})
		if code := got["error"].(map[string]any)["code"]; code != "text_service_private" {
			t.Fatalf("%s: %v", address, code)
		}
	}
	if len(ts.asked) != 0 {
		t.Fatal("it was asked")
	}
}

func TestTheDemoTakesNoService(t *testing.T) {
	s, _ := demoServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	id := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)["id"]
	b.must(403, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []any{id}, "textService": "https://text.example.org/{url}"})
}
