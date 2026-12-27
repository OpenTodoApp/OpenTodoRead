package server

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Beyond the five: one article of a source seldom opened, and two for each folder from different sources.
func TestExplore(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/explore", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	if got := b.must(200, "GET", "/api/v1/explore", nil); got["unusual"] != nil || len(got["shelves"].([]any)) != 0 {
		t.Errorf("following nothing: %v", got)
	}
	ids := map[string]string{}
	add := func(name, folder string, articles int) {
		t.Helper()
		src, err := s.Store.Subscribe(t.Context(), "https://"+name+".example/feed", name, "", folder, now)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = src.ID
		var items []store.NewItem
		for i := range articles {
			items = append(items, store.NewItem{GUID: fmt.Sprint(i), Title: fmt.Sprintf("%s %d", name, i), Published: now.Add(-time.Duration(i+1) * time.Hour)})
		}
		if _, err := s.Store.AddItems(t.Context(), src.ID, items, now); err != nil {
			t.Fatal(err)
		}
	}
	add("busy", "Home", 9)
	add("calm", "Home", 2)
	add("daily", "City", 4)
	if got := b.must(200, "GET", "/api/v1/explore", nil); got["unusual"] != nil {
		t.Errorf("out of the ordinary with three sources: %v", got["unusual"])
	}
	add("alone", "", 3)
	add("rare", "Work", 2)
	// Every source but one is opened; some are as if they never were. What was opened and not finished is not offered.
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all&limit=100", nil)["items"].([]any) {
		m := it.(map[string]any)
		if m["sourceId"] == ids["rare"] {
			continue
		}
		at := fmt.Sprintf("/api/v1/items/%v", m["id"])
		b.must(200, "GET", at, nil)
		if slices.Contains([]any{"busy 1", "busy 2", "calm 0", "alone 2"}, m["title"]) {
			b.must(204, "PATCH", at, map[string]any{"state": "new"})
		} else if m["title"] != "busy 0" {
			b.must(204, "PATCH", at, map[string]any{"read": true})
		}
	}
	s.exploreExpect(t, b, "rare 0", "Home: calm 0, busy 1", "Work: rare 1", ": alone 2")
	now = now.AddDate(0, 0, 15)
	if got := b.must(200, "GET", "/api/v1/explore", nil); got["unusual"] != nil {
		t.Errorf("two weeks old: %v", got["unusual"])
	}
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "explore", nil); failed || len(out["shelves"].([]any)) != 3 {
		t.Errorf("explore on MCP: %v", out)
	}
}

func (s *Server) exploreExpect(t *testing.T, b *browser, unusual string, shelves ...string) {
	t.Helper()
	got := b.must(200, "GET", "/api/v1/explore", nil)
	if u, _ := got["unusual"].(map[string]any); u["title"] != unusual {
		t.Errorf("unusual: %v", got["unusual"])
	}
	var all []string
	for _, sh := range got["shelves"].([]any) {
		m := sh.(map[string]any)
		line := m["folder"].(string) + ": "
		for i, it := range m["items"].([]any) {
			if i > 0 {
				line += ", "
			}
			line += it.(map[string]any)["title"].(string)
		}
		all = append(all, line)
	}
	if !slices.Equal(all, shelves) {
		t.Errorf("shelves: %q", all)
	}
}

// The places at hand: watchers and folders until the person chooses, then theirs, in their order, while they are there.
func TestPins(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/pins", nil)
	b.must(401, "PUT", "/api/v1/pins", map[string]any{"pins": []any{}})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml", "folder": "Home"})["source"].(map[string]any)["id"].(string)
	w := b.must(201, "POST", "/api/v1/watchers", map[string]string{"words": "harbour"})["watcher"].(map[string]any)["id"].(string)
	refs := func(got map[string]any) (all []string) {
		for _, p := range got["pins"].([]any) {
			m := p.(map[string]any)
			all = append(all, m["kind"].(string)+":"+m["ref"].(string))
		}
		return all
	}
	got := b.must(200, "GET", "/api/v1/pins", nil)
	if want := []string{"watcher:" + w, "folder:Home"}; got["chosen"] != false || !slices.Equal(refs(got), want) {
		t.Errorf("nothing chosen: %v", got)
	}
	source, folder, watcher := map[string]string{"kind": "source", "ref": src}, map[string]string{"kind": "folder", "ref": "Home"}, map[string]string{"kind": "watcher", "ref": w}
	got = b.must(200, "PUT", "/api/v1/pins", map[string]any{"pins": []any{source, folder, watcher, source}})
	if want := []string{"source:" + src, "folder:Home", "watcher:" + w}; got["chosen"] != true || !slices.Equal(refs(got), want) {
		t.Errorf("chosen: %v", got)
	}
	if name := got["pins"].([]any)[2].(map[string]any)["name"]; name != "harbour" {
		t.Errorf("name: %v", name)
	}
	b.must(400, "PUT", "/api/v1/pins", map[string]any{"pins": []any{map[string]string{"kind": "folder", "ref": "Nowhere"}}})
	b.must(400, "PUT", "/api/v1/pins", map[string]any{"pins": []any{map[string]string{"kind": "planet", "ref": "Mars"}}})
	// A folder keeps its pin under a new name, and what is gone is not listed.
	if err := s.Store.RenameFolder(t.Context(), "Home", "House"); err != nil {
		t.Fatal(err)
	}
	if err := s.movePin(t.Context(), "folder", "Home", "House"); err != nil {
		t.Fatal(err)
	}
	b.must(204, "DELETE", "/api/v1/watchers/"+w, nil)
	if got := refs(b.must(200, "GET", "/api/v1/pins", nil)); !slices.Equal(got, []string{"source:" + src, "folder:House"}) {
		t.Errorf("renamed and removed: %v", got)
	}
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "set_pins", map[string]any{"pins": []any{folder}}); !failed {
		t.Errorf("a folder that is gone: %v", out)
	}
	if out, failed := tool(t, agent, "set_pins", map[string]any{"pins": []any{}}); failed || out["chosen"] != true || len(out["pins"].([]any)) != 0 {
		t.Errorf("set_pins: %v", out)
	}
	if out, failed := tool(t, agent, "list_pins", nil); failed || len(out["pins"].([]any)) != 0 {
		t.Errorf("list_pins: %v", out)
	}
}
