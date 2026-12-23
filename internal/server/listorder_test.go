package server

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A list goes from the first article when asked, page by page, and a source or a folder remembers it.
func TestListOrder(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml", "folder": "Tech"})["source"].(map[string]any)["id"].(string)
	// Two at the same moment, to be told apart by id, and fetched after the newest.
	day := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	if _, err := s.Store.AddItems(t.Context(), src, []store.NewItem{
		{GUID: "a", Title: "Noon A", Published: day}, {GUID: "b", Title: "Noon B", Published: day}}, s.Now()); err != nil {
		t.Fatal(err)
	}
	// list walks every page and gives the titles, the order said and the last id to mark read.
	list := func(query string) (titles, order string, upTo float64) {
		t.Helper()
		var all []string
		for next := ""; ; {
			out := b.must(200, "GET", "/api/v1/items?limit=1&show=all&"+query+next, nil)
			for _, it := range out["items"].([]any) {
				all = append(all, it.(map[string]any)["title"].(string))
			}
			order, upTo = out["order"].(string), out["upTo"].(float64)
			if out["next"] == nil {
				return strings.Join(all, ", "), order, upTo
			}
			next = "&before=" + url.QueryEscape(out["next"].(string))
		}
	}
	const newest, oldest = "Two, Noon B, Noon A, One", "One, Noon A, Noon B, Two"
	expect := func(query, want, order string) {
		t.Helper()
		if got, said, _ := list(query); got != want || said != order {
			t.Errorf("%s: %s (%s)", query, got, said)
		}
	}
	expect("", newest, "newest")
	expect("order=oldest", oldest, "oldest")
	expect("order=oldest&q=noon", "Noon A, Noon B", "oldest")
	expect("order=chosen&source="+src, newest, "newest")
	b.must(400, "GET", "/api/v1/items?order=random", nil)

	// The source remembers, and its folder has a choice of its own; who does not ask for it still gets the newest.
	b.must(204, "PUT", "/api/v1/items/order", map[string]string{"source": src, "order": "oldest"})
	expect("order=chosen&source="+src, oldest, "oldest")
	expect("source="+src, newest, "newest")
	expect("order=chosen&folder=Tech", newest, "newest")
	b.must(204, "PUT", "/api/v1/items/order", map[string]string{"folder": "Tech", "order": "oldest"})
	expect("order=chosen&folder=Tech", oldest, "oldest")
	b.must(204, "PUT", "/api/v1/items/order", map[string]string{"source": src, "order": "newest"})
	expect("order=chosen&source="+src, newest, "newest")

	b.must(400, "PUT", "/api/v1/items/order", map[string]string{"order": "oldest"})
	b.must(400, "PUT", "/api/v1/items/order", map[string]string{"source": src, "folder": "Tech", "order": "oldest"})
	b.must(400, "PUT", "/api/v1/items/order", map[string]string{"source": src, "order": "chosen"})
	b.must(404, "PUT", "/api/v1/items/order", map[string]string{"source": "none", "order": "oldest"})
	b.must(404, "PUT", "/api/v1/items/order", map[string]string{"folder": "None", "order": "oldest"})
	(&browser{t: t, s: s}).must(401, "PUT", "/api/v1/items/order", map[string]string{"source": src, "order": "oldest"})

	// An agent does the same.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, bad := tool(t, agent, "list_articles", map[string]any{"folder": "Tech", "order": "chosen"}); bad || out["order"] != "oldest" ||
		out["articles"].([]any)[0].(map[string]any)["title"] != "One" {
		t.Errorf("an agent's list %v", out)
	}
	if _, bad := tool(t, agent, "set_list_order", map[string]any{"folder": "Tech", "order": "newest"}); bad {
		t.Error("an agent cannot set the order")
	}
	expect("order=chosen&folder=Tech", newest, "newest")
	if _, bad := tool(t, agent, "set_list_order", map[string]any{"order": "newest"}); !bad {
		t.Error("the order of nothing is set")
	}

	// Marking all read from the first page of the oldest reaches those not shown yet.
	_, _, upTo := list("order=oldest")
	if n := b.must(200, "POST", "/api/v1/items/read", map[string]any{"source": src, "upTo": upTo})["marked"].(float64); n != 4 {
		t.Errorf("%v marked", n)
	}
}
