package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// What is said in an episode is its text once it is opened: read, searched, highlighted and given to agents.
func TestTranscript(t *testing.T) {
	var asked, later atomic.Int32
	long := strings.Repeat("And on we go, one word after the other, as talk does. ", 1200)
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feed":
			item := func(n, file string) string {
				if file != "" {
					file = fmt.Sprintf(`<podcast:transcript url="%s" type="text/vtt"/>`, file)
				}
				return fmt.Sprintf(`<item><title>%[1]s</title><guid>%[1]s</guid><description>&lt;p&gt;Notes of %[1]s.&lt;/p&gt;</description><enclosure url="/%[1]s.mp3" type="audio/mpeg"/>%[2]s</item>`, n, file)
			}
			lateFile := ""
			if later.Load() > 0 {
				lateFile = "/said.vtt"
			}
			fmt.Fprintf(w, `<rss version="2.0" xmlns:podcast="https://podcastindex.org/namespace/1.0"><channel><title>Pod</title>%s%s%s%s</channel></rss>`,
				item("said", "/said.vtt"), item("broken", "/gone.vtt"), item("silent", "/login"), item("late", lateFile))
		case "/said.vtt":
			asked.Add(1)
			fmt.Fprint(w, "WEBVTT\n\n00:01.000 --> 00:02.000\n<v Ada>The octopus <script>alert(1)</script>&lt;img src=x onerror=alert(1)&gt; is here.\n\n01:00:02.000 --> 01:00:04.000\n<v Bo>"+long+"\n\n01:00:05.000 --> 01:00:06.000\n<v Ada>The walrus is last.\n")
		case "/login":
			fmt.Fprint(w, "<html><body><div>Sign in</div></body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer pod.Close()
	s := newServer(t, "http://localhost:8080", false)
	b, at, refresh := listener(t, s, pod.URL+"/feed")

	first := b.must(200, "GET", at["said"], nil)
	if page, _ := item(first); page != "wanted" || first["item"].(map[string]any)["transcript"] != true || asked.Load() != 0 {
		t.Fatalf("before: %v", first)
	}
	page, content := item(b.must(200, "POST", at["said"]+"/page", nil))
	if page != "said" || !strings.HasPrefix(content, "<p>Notes of said.</p>\n<hr>\n") ||
		!strings.Contains(content, `<p data-at="1" data-clock="0:01"><strong>Ada:</strong> The octopus`) ||
		!strings.Contains(content, `<p data-at="3602" data-clock="1:00:02"><strong>Bo:</strong>`) || strings.Contains(content, "<script") || strings.Contains(content, "<img") {
		t.Fatalf("page %q: %.400s", page, content)
	}
	if b.found("octopus") != 1 || b.found("walrus") != 1 {
		t.Error("what is said, from its start to its end, is not found")
	}
	// Reading on moves where one listens, and listening where one reads.
	where := func(patch map[string]any) string {
		b.must(204, "PATCH", at["said"], patch)
		it := b.must(200, "GET", at["said"], nil)["item"].(map[string]any)
		return fmt.Sprint(it["place"], it["position"], it["read"])
	}
	for _, c := range []struct {
		patch map[string]any
		want  string
	}{
		{map[string]any{"position": 3603}, "78 3603 false"},
		{map[string]any{"place": 20}, "15 1 false"},
		{map[string]any{"place": 80}, "78 3602 false"},
		{map[string]any{"place": 0}, "<nil> <nil> false"},
		{map[string]any{"place": 65_000}, "<nil> <nil> true"},
	} {
		if got := where(c.patch); got != c.want {
			t.Errorf("after %v: %s, not %s", c.patch, got, c.want)
		}
	}
	// The end of an hour can be kept and highlighted too.
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": first["item"].(map[string]any)["id"]})["kept"].(map[string]any)["id"]
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept), map[string]any{"quote": "The walrus is last.", "at": 60000})

	// An agent reads it in parts, up to its end.
	id := first["item"].(map[string]any)["id"]
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	var all strings.Builder
	parts, from := 0, 0.0
	for {
		a, failed := tool(t, agent, "read_article", map[string]any{"id": id, "from": from})
		if failed || a["textFrom"] != "transcript" {
			t.Fatalf("textFrom %v: %v", a["textFrom"], a["message"])
		}
		all.WriteString(a["text"].(string))
		parts++
		next, more := a["next"].(float64)
		if !more {
			break
		}
		if next <= from {
			t.Fatalf("part %d does not go on", parts)
		}
		from = next
	}
	if parts < 3 || !strings.HasSuffix(all.String(), "The walrus is last.") || strings.Count(all.String(), "one word after the other") != 1200 {
		t.Errorf("%d parts, %d characters", parts, all.Len())
	}

	// Back to the notes, for good.
	if page, content := item(b.must(200, "DELETE", at["said"]+"/page", nil)); page != "" || content != "<p>Notes of said.</p>" || b.found("octopus") != 0 {
		t.Errorf("the notes: %q %q", page, content)
	}

	b.must(502, "POST", at["broken"]+"/page", nil)
	if e := b.must(502, "POST", at["silent"]+"/page", nil); fmt.Sprint(e["error"]) == "" {
		t.Error("no reason")
	}
	if page, content := item(b.must(200, "GET", at["silent"], nil)); page != "" || content != "<p>Notes of silent.</p>" {
		t.Errorf("an episode whose file says nothing: %q %q", page, content)
	}

	// A transcript often comes days after its episode.
	if page, _ := item(b.must(200, "GET", at["late"], nil)); page != "" {
		t.Errorf("without a transcript: %q", page)
	}
	b.call("POST", at["late"]+"/page", nil) // tried, and nothing there
	later.Store(1)
	refresh()
	if page, _ := item(b.must(200, "GET", at["late"], nil)); page != "wanted" {
		t.Errorf("once it has one: %q", page)
	}
}

// A transcript is reached as a source is, for whoever is signed in, and not on the demo.
func TestTranscriptFromPrivateAddresses(t *testing.T) {
	var asked atomic.Int32
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/feed" {
			asked.Add(1)
		}
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Pod</title><item><title>one</title><enclosure url="/1.mp3" type="audio/mpeg"/><transcript url="/1.vtt" type="text/vtt"/></item></channel></rss>`)
	}))
	defer pod.Close()
	s := newServer(t, "http://localhost:8080", false)
	b, at, _ := listener(t, s, pod.URL+"/feed")
	s.Client = outbound.New("test", false) // the local network is not allowed, as by default
	b.must(502, "POST", at["one"]+"/page", nil)
	(&browser{t: t, s: s}).must(401, "POST", at["one"]+"/page", nil)
	if n := asked.Load(); n != 0 {
		t.Errorf("a private address was asked %d times", n)
	}
}
