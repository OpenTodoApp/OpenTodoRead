package server

import (
	"fmt"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
)

// Where the person stopped reading is kept, for every way of asking, until the text is another one.
func TestReadingPlace(t *testing.T) {
	s, b, _, ids, _ := cutReader(t)
	at := "/api/v1/items/" + ids["cut"]
	place := func() any { return b.must(200, "GET", at, nil)["item"].(map[string]any)["place"] }
	b.must(204, "PATCH", at, map[string]any{"place": 12})
	if place() != 12.0 {
		t.Fatalf("place %v", place())
	}
	if page, _ := item(b.must(200, "POST", at+"/page", nil)); page != "read" || place() != nil {
		t.Errorf("a place in the feed's lines is not one in the page: %q %v", page, place())
	}

	_, html := item(b.must(200, "GET", at, nil))
	start := strings.Index(content.Text(html, content.MaxText), "Nobody shouts")
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	var id int
	_, _ = fmt.Sscan(ids["cut"], &id)
	if got, failed := tool(t, agent, "set_reading_place", map[string]any{"id": id, "place": start}); failed {
		t.Fatal(got)
	}
	a, _ := tool(t, agent, "read_article", map[string]any{"id": id})
	rest, _ := tool(t, agent, "read_article", map[string]any{"id": id, "from": a["place"]})
	if !strings.HasPrefix(fmt.Sprint(rest["text"]), "Nobody shouts") {
		t.Errorf("going on from %v: %v", a["place"], rest["text"])
	}

	b.must(204, "PATCH", at, map[string]any{"place": 0})
	if place() != nil {
		t.Errorf("from the start: %v", place())
	}
	b.must(400, "PATCH", at, map[string]any{"place": -1})
	b.must(400, "PATCH", at, map[string]any{"place": content.MaxText + 1})
	b.must(404, "PATCH", "/api/v1/items/99999", map[string]any{"place": 1})
	(&browser{t: t, s: s}).must(401, "PATCH", at, map[string]any{"place": 1})
	if _, failed := tool(t, agent, "set_reading_place", map[string]any{"id": 99999, "place": 1}); !failed {
		t.Error("a place in no article")
	}
}
