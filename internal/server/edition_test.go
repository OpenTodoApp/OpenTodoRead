package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// twoPapers serves two feeds that both carry the same news, each with one story of its own.
func twoPapers(t *testing.T) (*httptest.Server, *httptest.Server) {
	feed := func(title string, items ...[2]string) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, `<rss version="2.0"><channel><title>%s</title>`, title)
			for i, it := range items {
				fmt.Fprintf(w, `<item><title>%s</title><guid>%s%d</guid><description>%s</description></item>`, it[0], title, i, it[1])
			}
			fmt.Fprint(w, `</channel></rss>`)
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	a := feed("Daily",
		[2]string{"SQLite 3.50 released with faster JSON functions", "The SQLite team released version 3.50, with faster JSON functions and a new query planner for large databases."},
		[2]string{"Crows remember human faces for years", "A ten-year study shows wild crows hold grudges against people and pass them on."})
	b := feed("Weekly",
		[2]string{"New SQLite release speeds up JSON", "SQLite 3.50 is out: JSON functions are faster and the query planner handles large databases better."},
		[2]string{"The ocean floor mapped deeper than ever", "A fleet of sonar drones made the deepest map of the ocean floor yet."})
	return a, b
}

func TestStoriesAndEdition(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	a, c := twoPapers(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": a.URL})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": c.URL})
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}

	// The SQLite news of both papers is one story, first because two sources cover it; the others stand alone.
	e := b.must(200, "GET", "/api/v1/edition", nil)
	stories := e["stories"].([]any)
	if len(stories) != 3 {
		t.Fatalf("edition %v", e)
	}
	first := stories[0].(map[string]any)
	if first["sources"] != float64(2) || len(first["also"].([]any)) != 1 || first["story"] == nil {
		t.Fatalf("first story %v", first)
	}
	if got := b.must(200, "GET", fmt.Sprintf("/api/v1/stories/%v", first["story"]), nil)["items"].([]any); len(got) != 2 {
		t.Fatalf("story %v", got)
	}
	b.must(404, "GET", "/api/v1/stories/999999", nil)
	// In the list one has the row, and says that one other source writes about it.
	covered := 0
	for _, it := range b.must(200, "GET", "/api/v1/items", nil)["items"].([]any) {
		if it.(map[string]any)["covered"] == float64(1) {
			covered++
		}
	}
	if covered != 1 {
		t.Fatalf("one row covered by one other source: %d", covered)
	}

	// Agents read the same edition.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, isErr := tool(t, agent, "get_edition", nil); isErr || len(got["stories"].([]any)) != 3 {
		t.Fatalf("get_edition %v", got)
	}

	// Finishing it marks what it showed read; the next edition is empty until something new arrives.
	var ids []int64
	for _, st := range stories {
		g := st.(map[string]any)
		ids = append(ids, int64(g["lead"].(map[string]any)["id"].(float64)))
		for _, o := range g["also"].([]any) {
			ids = append(ids, int64(o.(map[string]any)["id"].(float64)))
		}
	}
	b.must(204, "POST", "/api/v1/edition/done", map[string]any{"ids": ids})
	if left := b.must(200, "GET", "/api/v1/edition", nil)["stories"].([]any); len(left) != 0 {
		t.Fatalf("after finishing %v", left)
	}
	if unread := b.must(200, "GET", "/api/v1/items", nil)["items"].([]any); len(unread) != 0 {
		t.Fatalf("unread after finishing %v", unread)
	}
}
