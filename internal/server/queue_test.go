package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// What is lined up to hear keeps its order, moves what is there already, and loses only what was heard to the end.
func TestQueue(t *testing.T) {
	late := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		episode := func(n, minutes int) string {
			return fmt.Sprintf(`<item><title>E%d</title><guid>e%d</guid><description>Notes.</description><itunes:duration>%d</itunes:duration><enclosure url="/%d.mp3" type="audio/mpeg" length="1"/><pubDate>Mon, 0%d Jun 2026 10:00:00 GMT</pubDate></item>`, n, n, minutes*60, n, n)
		}
		all := episode(1, 10) + episode(2, 25) + episode(3, 12) + `<item><title>A</title><guid>a</guid><description>About the sea.</description></item><item><title>Bare</title><guid>b</guid><link>https://a.example/b</link></item>`
		if late {
			all += episode(4, 8)
		}
		fmt.Fprint(w, `<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Pod</title>`+all+`</channel></rss>`)
	}))
	t.Cleanup(srv.Close)
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	source := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": srv.URL})["source"].(map[string]any)["id"].(string)
	b.must(200, "POST", "/api/v1/sources/"+source+"/refresh", nil)
	ids, names := map[string]int64{}, map[int64]string{}
	learn := func() {
		for _, it := range b.must(200, "GET", "/api/v1/items?show=all&source="+source, nil)["items"].([]any) {
			it := it.(map[string]any)
			ids[it["title"].(string)] = int64(it["id"].(float64))
			names[int64(it["id"].(float64))] = it["title"].(string)
		}
	}
	learn()
	of := func(titles ...string) []int64 {
		out := []int64{}
		for _, n := range titles {
			out = append(out, ids[n])
		}
		return out
	}
	is := func(got map[string]any, want ...string) {
		t.Helper()
		have := []string{}
		for _, it := range got["items"].([]any) {
			have = append(have, it.(map[string]any)["title"].(string))
		}
		if !slices.Equal(have, want) && len(have)+len(want) > 0 {
			t.Errorf("queue %v, not %v", have, want)
		}
	}
	const at = "/api/v1/queue"
	is(b.must(200, "GET", at, nil))
	is(b.must(200, "POST", at, map[string]any{"ids": of("E1", "A", "E1")}), "E1", "A")
	is(b.must(200, "POST", at, map[string]any{"ids": of("E2"), "after": ids["E1"]}), "E1", "E2", "A")
	is(b.must(200, "POST", at, map[string]any{"ids": of("A"), "after": 0}), "A", "E1", "E2")
	is(b.must(200, "POST", at, map[string]any{"ids": of("A")}), "E1", "E2", "A")
	b.must(404, "POST", at, map[string]any{"ids": of("E3", "Bare")})
	b.must(400, "POST", at, map[string]any{"ids": []int64{}})
	b.must(400, "PUT", at, map[string]any{})
	is(b.must(200, "GET", at, nil), "E1", "E2", "A")

	// Heard to the end, it leaves; taken out, it is not heard.
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", ids["E1"]), map[string]any{"position": 600, "finished": true})
	is(b.must(200, "GET", at, nil), "E2", "A")
	is(b.must(200, "DELETE", fmt.Sprintf("%s/%d", at, ids["E2"]), nil), "A")
	if it := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%d", ids["E2"]), nil)["item"].(map[string]any); it["read"] == true {
		t.Error("taken out of the queue, it is read")
	}

	// What fits: E3 (12 minutes) does with 5 of E2 left, half heard, and E1 was heard.
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", ids["E2"]), map[string]any{"position": 20 * 60})
	is(b.must(200, "POST", at+"/fill", map[string]any{"minutes": 20}), "A", "E2", "E3")
	b.must(400, "POST", at+"/fill", map[string]any{"minutes": 1})

	// A rule puts what comes at the end, whatever is there.
	b.must(201, "POST", "/api/v1/rules", map[string]any{"when": []any{map[string]any{"field": "kind", "values": []string{"podcast"}}}, "then": []any{map[string]any{"do": "queue"}}})
	late = true
	b.must(200, "POST", "/api/v1/sources/"+source+"/refresh", nil)
	learn()
	is(b.must(200, "GET", at, nil), "A", "E2", "E3", "E4")

	token := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "agent"})["secret"].(string)
	agent := &browser{t: t, s: s, token: token}
	out, bad := tool(t, agent, "change_queue", map[string]any{"remove": of("E3", "A")})
	if text := fmt.Sprint(out); bad || strings.Contains(text, "E3") || !strings.Contains(text, "E4") {
		t.Errorf("change_queue: %v", out)
	}
	if _, bad = tool(t, agent, "change_queue", map[string]any{"set": []int64{}, "fill": 30}); !bad {
		t.Error("two things at once")
	}
	is(b.must(200, "PUT", at, map[string]any{"ids": []int64{}}))
}
