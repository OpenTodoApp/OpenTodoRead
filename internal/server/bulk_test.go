package server

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Many articles are changed together, by hand or as everything of a source, and given back exactly as they were.
func TestBulkItems(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/items/ids", nil)
	b.must(401, "POST", "/api/v1/items/bulk", map[string]any{"ids": []int{1}, "do": "read"})
	b.must(401, "POST", "/api/v1/items/bulk/undo", map[string]string{"undo": "x"})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	source := func(path string) string {
		return b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + path})["source"].(map[string]any)["id"].(string)
	}
	src := source("/feed.xml")
	var many []store.NewItem
	for i := range 120 {
		many = append(many, store.NewItem{GUID: fmt.Sprint("n", i), Title: fmt.Sprintf("Subject%d word%d other%d", i, i, i), Content: "<p>Text</p>", Published: now.Add(-time.Duration(i) * time.Minute)})
	}
	if _, err := s.Store.AddItems(t.Context(), src, many, now); err != nil {
		t.Fatal(err)
	}
	list := func(q string) (ids []int64) {
		t.Helper()
		for _, id := range b.must(200, "GET", "/api/v1/items/ids?"+q, nil)["ids"].([]any) {
			ids = append(ids, int64(id.(float64)))
		}
		return ids
	}
	states := func() (all []map[string]any) {
		t.Helper()
		for _, id := range list("show=all&source=" + src) {
			it, err := s.Store.Item(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			v := itemOf(it)
			all = append(all, map[string]any{"id": v.ID, "state": v.State, "readAt": v.ReadAt, "touched": v.Touched, "later": v.Later, "labels": v.Labels, "kept": v.Kept, "place": v.Place})
		}
		return all
	}
	all := list("source=" + src)
	if len(all) < 120 {
		t.Fatalf("a page only: %d", len(all))
	}
	// One halfway, one read, one put off: a change must give back each.
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%d", all[0]), nil)
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", all[1]), map[string]string{"state": "read"})
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", all[2]), map[string]string{"later": "someday"})
	b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%d/labels/Mine", all[3]), nil)
	was := states()
	now = now.Add(time.Hour)
	for _, c := range []struct {
		do, field string
		with      map[string]any
		want      any
		changed   float64
	}{
		{"read", "state", nil, "read", float64(len(all) - 1)},
		{"later", "state", nil, "later", float64(len(all))},
		{"new", "state", nil, "new", 4},
		{"skip", "", nil, nil, float64(len(all) - 1)},
		{"label", "labels", map[string]any{"label": " Mine "}, []string{"Mine"}, float64(len(all) - 1)},
		{"unlabel", "labels", map[string]any{"label": "Mine"}, []string{}, 1},
		{"keep", "", map[string]any{"category": "Some/Place"}, nil, float64(len(all))},
	} {
		in := map[string]any{"ids": append(slices.Clone(all), all[0], 999999), "do": c.do}
		for k, v := range c.with {
			in[k] = v
		}
		done := b.must(200, "POST", "/api/v1/items/bulk", in)
		if done["changed"] != c.changed {
			t.Errorf("%s: %v changed, want %v", c.do, done["changed"], c.changed)
		}
		after := states()
		for _, it := range after {
			if c.field != "" && !reflect.DeepEqual(it[c.field], c.want) {
				t.Errorf("%s: %v", c.do, it)
				break
			}
			if c.do == "keep" && it["kept"] == int64(0) {
				t.Errorf("not kept: %v", it)
				break
			}
		}
		if c.do == "skip" {
			if n := len(list("source=" + src)); n != 0 {
				t.Errorf("%d unread after skipping", n)
			}
			if after[0]["state"] != "read" || after[5]["state"] != "skipped" || after[5]["touched"] != "" || after[1]["readAt"] != was[1]["readAt"] {
				t.Errorf("skipped: %v %v %v", after[0], after[1], after[5])
			}
		}
		b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
		if back := states(); !reflect.DeepEqual(back, was) {
			for i := range back {
				if !reflect.DeepEqual(back[i], was[i]) {
					t.Fatalf("%s undone: %v, was %v", c.do, back[i], was[i])
				}
			}
		}
		b.must(404, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	}
	// What the person wrote on something kept meanwhile is not lost.
	kept := b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"ids": all[:2], "do": "keep"})
	id := kept["kept"].(map[string]any)[fmt.Sprint(all[0])]
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/memory/%v", id), map[string]string{"note": "Mine"})
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": kept["undo"]})
	if got := b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any); len(got) != 1 {
		t.Errorf("%d kept", len(got))
	}
	// What is no change changes nothing.
	was = states()
	for _, bad := range []map[string]any{
		{"do": "read"}, {"ids": all}, {"ids": all, "do": "burn"}, {"ids": all, "do": "label"}, {"ids": all, "do": "later", "until": "2020-01-01T00:00:00Z"},
		{"ids": all, "do": "keep", "category": "a/b/c/d/e"}, {"ids": make([]int, 0), "do": "read"},
	} {
		b.must(400, "POST", "/api/v1/items/bulk", bad)
	}
	most := make([]int64, 5001)
	for i := range most {
		most[i] = int64(i + 1)
	}
	b.must(400, "POST", "/api/v1/items/bulk", map[string]any{"ids": most, "do": "read"})
	b.must(400, "POST", "/api/v1/items/bulk", map[string]any{"ids": most[:501], "do": "keep"})
	b.must(400, "GET", "/api/v1/items/ids?show=lost", nil)
	if !reflect.DeepEqual(states(), was) {
		t.Error("something changed")
	}
	// An agent names ids or a list, looks first, and takes it back.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	in := map[string]any{"source": src}
	if out, failed := tool(t, agent, "change_articles", map[string]any{"in": in, "except": []any{all[5]}, "preview": true}); failed || out["articles"] != float64(len(list("source="+src))-1) {
		t.Errorf("preview: %v", out)
	}
	if !reflect.DeepEqual(states(), was) {
		t.Error("looking changed something")
	}
	out, failed := tool(t, agent, "change_articles", map[string]any{"in": in, "except": []any{all[5]}, "do": "skip"})
	if left := list("source=" + src); failed || !slices.Equal(left, all[5:6]) {
		t.Errorf("skip: %v, left %v", out, left)
	}
	if out, failed := tool(t, agent, "change_articles", map[string]any{"undo": out["undo"]}); failed || !reflect.DeepEqual(states(), was) {
		t.Errorf("undo: %v", out)
	}
	if out, failed := tool(t, agent, "change_articles", map[string]any{"ids": []any{all[5]}, "do": "label", "to": "Theirs"}); failed || !slices.Equal(list("show=all&label=Theirs"), all[5:6]) {
		t.Errorf("label: %v", out)
	}
	for _, bad := range []map[string]any{{"do": "skip"}, {"do": "skip", "in": map[string]any{}}, {"do": "skip", "ids": []any{1}, "in": in}, {"do": "burn", "in": in}} {
		if out, failed := tool(t, agent, "change_articles", bad); !failed {
			t.Errorf("%v: %v", bad, out)
		}
	}
}

// Of news that several sources carry a list has one row, and skipping it skips the news.
func TestBulkNewsOnce(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b, _ := threePapers(t, s)
	_, all := rows(b, "")
	ids := b.must(200, "GET", "/api/v1/items/ids", nil)["ids"].([]any)
	if len(ids) != len(all) {
		t.Fatalf("%d ids of %d rows", len(ids), len(all))
	}
	done := b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"ids": ids, "do": "skip"})
	if left := b.must(200, "GET", "/api/v1/items/ids", nil)["ids"].([]any); len(left) != 0 || done["changed"] != float64(len(ids)) {
		t.Errorf("%d left, %v changed", len(left), done["changed"])
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	if back := b.must(200, "GET", "/api/v1/items/ids", nil)["ids"].([]any); !reflect.DeepEqual(back, ids) {
		t.Errorf("back: %v, was %v", back, ids)
	}
}
