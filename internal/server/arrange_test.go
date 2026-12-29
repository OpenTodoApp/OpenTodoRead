package server

import (
	"fmt"
	"strings"
	"testing"
)

// The folders and the sources stay in the person's order, and each list shows what they chose.
func TestArrangeSources(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	ids := map[string]string{}
	names := map[string]string{}
	for i, name := range []string{"Ant", "Bee", "Cow", "Dog"} {
		src, err := s.Store.Subscribe(t.Context(), fmt.Sprintf("https://%d.example/feed", i), name, "", []string{"Air", "Air", "Land", ""}[i], s.Now())
		if err != nil {
			t.Fatal(err)
		}
		ids[name], names[src.ID] = src.ID, name
	}
	read := func(out map[string]any) string {
		var all []string
		for _, x := range out["sources"].([]any) {
			src := x.(map[string]any)
			all = append(all, src["folder"].(string)+"/"+names[src["id"].(string)])
		}
		return strings.Join(all, " ")
	}
	type folder = map[string]any
	put := func(status int, folders ...folder) map[string]any {
		t.Helper()
		return b.must(status, "PUT", "/api/v1/sources/order", map[string]any{"folders": folders})
	}
	const byName = "/Dog Air/Ant Air/Bee Land/Cow"
	if got := read(b.must(200, "GET", "/api/v1/sources", nil)); got != byName {
		t.Fatalf("at first %s", got)
	}
	// Land before Air, Dog into Air before Bee; Ant, which is not named, stays after.
	if got := read(put(200, folder{"folder": "Land"}, folder{"folder": "Air", "sources": []string{ids["Dog"], ids["Bee"]}})); got != "Land/Cow Air/Dog Air/Bee Air/Ant" {
		t.Errorf("arranged %s", got)
	}
	// One followed later comes after those with a place.
	if _, err := s.Store.Subscribe(t.Context(), "https://new.example/feed", "Aardvark", "", "Air", s.Now()); err != nil {
		t.Fatal(err)
	}
	if got := read(b.must(200, "GET", "/api/v1/sources", nil)); got != "Land/Cow Air/Dog Air/Bee Air/Ant Air/" {
		t.Errorf("with a new one %s", got)
	}
	put(404, folder{"folder": "Air", "sources": []string{"none"}})
	put(400, folder{"folder": "Air"}, folder{"folder": "Air "})
	put(400, folder{"folder": "Air", "sources": []string{ids["Dog"], ids["Dog"]}})

	show := func(status int, in map[string]string) { b.must(status, "PUT", "/api/v1/items/order", in) }
	show(204, map[string]string{"source": ids["Bee"], "show": "read"})
	show(204, map[string]string{"folder": "Air", "show": "all", "order": "oldest"})
	show(400, map[string]string{"folder": "Air", "show": "later"})
	show(404, map[string]string{"folder": "Sea", "show": "all"})
	out := b.must(200, "GET", "/api/v1/sources", nil)
	if out["shows"].(map[string]any)["Air"] != "all" {
		t.Errorf("the folder shows %v", out["shows"])
	}
	for _, x := range out["sources"].([]any) {
		if src := x.(map[string]any); (src["show"] == "read") != (src["id"] == ids["Bee"]) {
			t.Errorf("%v shows %v", src["id"], src["show"])
		}
	}

	// An agent does the same, and by name again.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if _, bad := tool(t, agent, "arrange_sources", map[string]any{"folders": []any{}}); bad {
		t.Error("an agent cannot arrange")
	}
	if got := read(b.must(200, "GET", "/api/v1/sources", nil)); got != "Air/ Air/Ant Air/Bee Air/Dog Land/Cow" {
		t.Errorf("by name again %s", got)
	}
}
