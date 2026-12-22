package server

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

// memoryOf signs in with some articles and gives a way to keep them by title.
func memoryOf(t *testing.T) (*Server, *browser, func(title string) string) {
	t.Helper()
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/routes", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	ids := map[string]any{}
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		ids[it.(map[string]any)["title"].(string)] = it.(map[string]any)["id"]
	}
	return s, b, func(title string) string {
		k := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": ids[title]})["kept"].(map[string]any)
		return fmt.Sprint(k["id"])
	}
}

func TestRoutes(t *testing.T) {
	s, b, keep := memoryOf(t)
	// A subject is as good as a question, and nothing has to be thought of it.
	if c := b.must(201, "POST", "/api/v1/routes", map[string]string{"title": "French cooking"}); len(c["steps"].([]any)) != 0 {
		t.Fatalf("a subject %v", c)
	} else {
		b.must(204, "DELETE", fmt.Sprintf("/api/v1/routes/%v", c["route"].(map[string]any)["id"]), nil)
	}
	first, second, sqlite := keep("Startup 0 raises funding round"), keep("Startup 1 raises funding round"), keep("Why SQLite is enough")
	if _, err := s.memoryPass(t.Context()); err != nil {
		t.Fatal(err)
	}

	b.must(400, "POST", "/api/v1/routes", map[string]string{"title": "  "})
	b.must(400, "POST", "/api/v1/routes", map[string]string{"title": strings.Repeat("x", 201)})
	made := b.must(201, "POST", "/api/v1/routes", map[string]string{"title": " Do small  teams win? ", "answer": "Yes."})
	q := made["route"].(map[string]any)
	if q["title"] != "Do small teams win?" || q["answer"] != "Yes." || len(made["steps"].([]any)) != 1 {
		t.Fatalf("made %v", made)
	}
	path := "/api/v1/routes/" + fmt.Sprint(q["id"])

	// A kept article, once; then a thought, which becomes the answer while the first stays where it was.
	add := func(status int, body map[string]any) map[string]any {
		return b.must(status, "POST", path+"/steps", body)
	}
	page := add(201, map[string]any{"keptId": num(first), "bond": "contradicts", "text": "Money did it."})
	if next := page["next"].([]any); len(next) == 0 || fmt.Sprint(next[0].(map[string]any)["id"]) != second {
		t.Fatalf("next %v, want the other round %s first", next, second)
	}
	for _, n := range page["next"].([]any) {
		if fmt.Sprint(n.(map[string]any)["id"]) == first {
			t.Fatal("suggests what is already in it")
		}
	}
	add(409, map[string]any{"keptId": num(first)})
	add(404, map[string]any{"keptId": 9999})
	add(400, map[string]any{"keptId": num(second), "bond": "likes"})
	add(400, map[string]any{"text": " "})
	b.must(404, "POST", "/api/v1/routes/999/steps", map[string]any{"text": "x"})
	page = add(201, map[string]any{"text": "Only with money."})
	steps := page["steps"].([]any)
	if page["route"].(map[string]any)["answer"] != "Only with money." || len(steps) != 3 || steps[0].(map[string]any)["text"] != "Yes." {
		t.Fatalf("changed my mind: %v", page)
	}

	// Moving the last thought to the front: the first one is the answer again. Then back to the end.
	stepID := func(i int) string { return fmt.Sprint(steps[i].(map[string]any)["id"]) }
	b.must(204, "PATCH", "/api/v1/steps/"+stepID(2), map[string]any{"place": 0})
	moved := b.must(200, "GET", path, nil)
	if moved["route"].(map[string]any)["answer"] != "Yes." || moved["steps"].([]any)[0].(map[string]any)["text"] != "Only with money." {
		t.Fatalf("moved %v", moved)
	}
	b.must(400, "PATCH", "/api/v1/steps/"+stepID(2), map[string]any{"place": -1})
	b.must(204, "PATCH", "/api/v1/steps/"+stepID(2), map[string]any{"place": 99})
	// A step taken out comes back where it was.
	b.must(204, "DELETE", "/api/v1/steps/"+stepID(1), nil)
	steps = add(201, map[string]any{"keptId": num(first), "bond": "contradicts", "text": "Money did it.", "place": 1})["steps"].([]any)
	if steps[1].(map[string]any)["kept"] == nil || steps[2].(map[string]any)["text"] != "Only with money." {
		t.Fatalf("back in its place %v", steps)
	}
	// What could come next goes from near to far: the other round first, SQLite last.
	next := b.must(200, "GET", path+"?ways=100", nil)["next"].([]any)
	if len(next) != 2 || fmt.Sprint(next[0].(map[string]any)["id"]) != second || fmt.Sprint(next[1].(map[string]any)["id"]) != sqlite {
		t.Fatalf("next %v, want %s then %s", next, second, sqlite)
	}
	if none := b.must(200, "GET", path+"?ways=0", nil)["next"].([]any); len(none) != 0 {
		t.Fatalf("no ways asked, got %v", none)
	}
	b.must(400, "GET", path+"?ways=x", nil)

	// The closest routes to a kept thing, and whether it is in them.
	other := b.must(201, "POST", "/api/v1/routes", map[string]string{"title": "Is one file enough?"})["route"].(map[string]any)
	b.must(201, "POST", fmt.Sprintf("/api/v1/routes/%v/steps", other["id"]), map[string]any{"keptId": num(sqlite)})
	near := b.must(200, "GET", "/api/v1/memory/"+second+"/routes", nil)["routes"].([]any)
	if len(near) != 2 || near[0].(map[string]any)["id"] != q["id"] || near[0].(map[string]any)["in"] != false {
		t.Fatalf("near %v", near)
	}
	if in := b.must(200, "GET", "/api/v1/memory/"+first+"/routes", nil)["routes"].([]any)[0].(map[string]any); in["in"] != true {
		t.Fatalf("in %v", in)
	}
	b.must(404, "GET", "/api/v1/memory/999/routes", nil)

	// Changing and removing.
	step := func(i int) string { return fmt.Sprint(steps[i].(map[string]any)["id"]) }
	b.must(204, "PATCH", "/api/v1/steps/"+step(1), map[string]any{"bond": "supports"})
	b.must(400, "PATCH", "/api/v1/steps/"+step(2), map[string]any{"bond": "supports"}) // a thought bears on nothing
	b.must(404, "PATCH", "/api/v1/steps/999", map[string]any{"text": "x"})
	b.must(204, "PATCH", path, map[string]string{"title": "Do small teams last?"})
	b.must(400, "PATCH", path, map[string]string{"title": ""})

	// The export has them.
	w, _ := b.call("GET", "/api/v1/memory/export", nil)
	if !strings.Contains(w.Body.String(), `"routes":[{`) || !strings.Contains(w.Body.String(), "Do small teams last?") {
		t.Fatalf("json export without the routes: %s", w.Body)
	}
	w, _ = b.call("GET", "/api/v1/memory/export?format=markdown", nil)
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open(fmt.Sprintf("routes/Do small teams last (%v).md", q["id"]))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(f)
	for _, want := range []string{"# Do small teams last?\n\nOnly with money.", ", supports", "Money did it.", "Yes."} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("markdown without %q: %s", want, raw)
		}
	}

	b.must(204, "DELETE", "/api/v1/steps/"+step(2), nil)
	b.must(404, "DELETE", "/api/v1/steps/"+step(2), nil)
	if a := b.must(200, "GET", path, nil)["route"].(map[string]any)["answer"]; a != "Yes." {
		t.Fatalf("answer after removing the last thought: %v", a)
	}
	// Forgetting an article takes it out; the thoughts stay.
	b.must(204, "DELETE", "/api/v1/memory/"+first, nil)
	if left := b.must(200, "GET", path, nil)["steps"].([]any); len(left) != 1 {
		t.Fatalf("left %v", left)
	}
	b.must(204, "DELETE", path, nil)
	b.must(404, "GET", path, nil)
	b.must(404, "DELETE", path, nil)
	b.must(404, "PATCH", path, map[string]string{"title": "x"})
	b.must(200, "GET", "/api/v1/memory/"+second, nil)
	if all := b.must(200, "GET", "/api/v1/routes", nil)["routes"].([]any); len(all) != 1 {
		t.Fatalf("all %v", all)
	}
}

func TestRoutesForAgents(t *testing.T) {
	_, b, keep := memoryOf(t)
	kept := num(keep("Why SQLite is enough"))
	agent := &browser{t: t, s: b.s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	do := func(name string, args map[string]any) map[string]any {
		t.Helper()
		out, failed := tool(t, agent, name, args)
		if failed {
			t.Fatalf("%s: %v", name, out)
		}
		return out
	}
	q := do("open_route", map[string]any{"title": "Is one file enough?"})["route"].(map[string]any)["id"]
	page := do("add_to_route", map[string]any{"id": q, "kept": kept, "bond": "supports", "text": "One file, no server."})
	step := page["steps"].([]any)[0].(map[string]any)
	if step["addedBy"] != "ai" || step["bond"] != "supports" {
		t.Fatalf("step %v", step)
	}
	if _, failed := tool(t, agent, "add_to_route", map[string]any{"id": q, "kept": kept}); !failed {
		t.Fatal("added twice")
	}
	// What the person changes is theirs.
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/steps/%v", step["id"]), map[string]any{"text": "One file."})
	if st := do("read_route", map[string]any{"id": q})["steps"].([]any)[0].(map[string]any); st["addedBy"] != nil || st["text"] != "One file." {
		t.Fatalf("after the person's change %v", st)
	}
	if near := do("list_routes", map[string]any{"kept": kept})["routes"].([]any); near[0].(map[string]any)["in"] != true {
		t.Fatalf("near %v", near)
	}
	do("change_step", map[string]any{"step": step["id"], "bond": "deepens"})
	do("change_step", map[string]any{"step": step["id"], "remove": true})
	do("change_route", map[string]any{"id": q, "title": "Is a file enough?"})
	if all := do("list_routes", nil)["routes"].([]any); len(all) != 1 || all[0].(map[string]any)["title"] != "Is a file enough?" {
		t.Fatalf("all %v", all)
	}
	do("change_route", map[string]any{"id": q, "remove": true})
	if _, failed := tool(t, agent, "read_route", map[string]any{"id": q}); !failed {
		t.Fatal("still there")
	}
}

func num(id string) int64 {
	var n int64
	_, _ = fmt.Sscan(id, &n)
	return n
}

func TestSpread(t *testing.T) {
	ids := make([]int64, 4000)
	for i := range ids {
		ids[i] = int64(i)
	}
	got := spread(ids, 40)
	if len(got) != 40 || got[0] != 0 || got[1] != 1 || got[39] != 3999 {
		t.Fatalf("spread %v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i] <= got[i-1] {
			t.Fatalf("not in order at %d: %v", i, got)
		}
	}
	if len(spread(ids[:5], 40)) != 5 || len(spread(ids, 0)) != 0 || len(spread(ids, 1)) != 1 {
		t.Fatal("short lists and small numbers")
	}
}
