package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/opentodo"
)

// fakeOpenTodo answers the few routes of OpenTodo's API that Read uses, for the token "ot_good".
type fakeOpenTodo struct {
	mu    sync.Mutex
	tasks map[string]*opentodo.Task
	keys  map[string]string
	n     int
}

func newFakeOpenTodo(t *testing.T) (*fakeOpenTodo, *httptest.Server) {
	f := &fakeOpenTodo{tasks: map[string]*opentodo.Task{}, keys: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeOpenTodo) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	answer := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	if r.Header.Get("Authorization") != "Bearer ot_good" {
		answer(401, map[string]any{"error": map[string]string{"code": "unauthorized", "message": "no"}})
		return
	}
	switch {
	case r.URL.Path == "/api/v1/me":
		answer(200, map[string]any{"user": map[string]string{"name": "Anna"}, "auth": map[string]string{"scope": "full"}})
	case r.URL.Path == "/api/v1/projects":
		answer(200, map[string]any{"projects": []map[string]any{{"id": "p1", "name": "Da leggere"}, {"id": "p2", "name": "Old", "archived": true}}})
	case r.URL.Path == "/api/v1/labels":
		answer(200, map[string]any{"labels": []map[string]any{{"id": "l1", "name": "lettura"}}})
	case r.URL.Path == "/api/v1/tasks" && r.Method == "POST":
		if id, ok := f.keys[r.Header.Get("Idempotency-Key")]; ok {
			answer(201, f.tasks[id])
			return
		}
		var t opentodo.Task
		_ = json.NewDecoder(r.Body).Decode(&t)
		f.n++
		t.ID = fmt.Sprintf("t%d", f.n)
		f.tasks[t.ID] = &t
		f.keys[r.Header.Get("Idempotency-Key")] = t.ID
		answer(201, t)
	case r.URL.Path == "/api/v1/tasks":
		out := []opentodo.Task{}
		for _, t := range f.tasks {
			if t.CompletedAt != nil {
				out = append(out, *t)
			}
		}
		answer(200, map[string]any{"tasks": out})
	case strings.HasPrefix(r.URL.Path, "/api/v1/tasks/"):
		t, ok := f.tasks[strings.TrimPrefix(r.URL.Path, "/api/v1/tasks/")]
		if !ok {
			answer(404, map[string]any{"error": map[string]string{"code": "not_found"}})
			return
		}
		if r.Method == "PATCH" {
			var in opentodo.Task
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in.CompletedAt != nil {
				t.CompletedAt = in.CompletedAt
			}
			if in.Description != nil {
				t.Description = in.Description
			}
			if in.Title != "" {
				t.Title = in.Title
			}
		}
		answer(200, t)
	default:
		answer(404, nil)
	}
}

func (f *fakeOpenTodo) all() []opentodo.Task {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []opentodo.Task
	for i := 1; i <= f.n; i++ {
		out = append(out, *f.tasks[fmt.Sprintf("t%d", i)])
	}
	return out
}

func (f *fakeOpenTodo) change(id string, do func(*opentodo.Task)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	do(f.tasks[id])
}

func TestOpenTodoBothWays(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	otd, otdSrv := newFakeOpenTodo(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	unread := b.must(200, "GET", "/api/v1/items?show=unread", nil)["items"].([]any)
	if len(unread) < 6 {
		t.Fatalf("unread: %d", len(unread))
	}
	item := func(i int) string { return fmt.Sprintf("/api/v1/items/%v", unread[i].(map[string]any)["id"]) }
	readNow := func(i int) bool {
		return b.must(200, "GET", item(i), nil)["item"].(map[string]any)["read"] == true
	}

	// Not linked: nothing to sync, and a wrong token is said to be one.
	if got := b.must(200, "GET", "/api/v1/opentodo", nil); got["linked"] != false {
		t.Fatalf("not linked: %v", got)
	}
	b.must(409, "POST", "/api/v1/opentodo/sync", nil)
	if got := b.must(200, "POST", "/api/v1/opentodo/try", map[string]any{"url": otdSrv.URL, "token": "ot_bad"}); got["ok"] != false || got["why"] != "token" {
		t.Fatalf("bad token: %v", got)
	}
	tried := b.must(200, "POST", "/api/v1/opentodo/try", map[string]any{"url": otdSrv.URL, "token": "ot_good"})
	if tried["ok"] != true || tried["account"] != "Anna" || len(tried["projects"].([]any)) != 1 {
		t.Fatalf("good token: %v", tried)
	}
	b.must(400, "PUT", "/api/v1/opentodo", map[string]any{"url": otdSrv.URL, "token": "ot_bad"})
	linked := b.must(200, "PUT", "/api/v1/opentodo", map[string]any{"url": otdSrv.URL + "/", "token": "ot_good",
		"choices": map[string]any{"moments": []string{"later"}, "shape": "each", "link": "read", "project": "p1",
			"projectName": "Da leggere", "labels": []string{"l1"}, "back": true, "forth": true, "lang": "it"}})
	if linked["linked"] != true || linked["account"] != "Anna" || strings.Contains(fmt.Sprint(linked), "ot_good") {
		t.Fatalf("linked, without the token: %v", linked)
	}
	if p := b.must(200, "GET", "/api/v1/opentodo/projects", nil); len(p["projects"].([]any)) != 1 {
		t.Fatalf("projects %v", p)
	}

	// Put off until a day: a task with the link to Read, the project, the label and the day.
	until := time.Now().Add(48 * time.Hour).UTC()
	b.must(204, "PATCH", item(0), map[string]any{"later": until.Format(time.RFC3339)})
	if got := b.must(200, "POST", "/api/v1/opentodo/sync", nil); got["sent"] != float64(1) {
		t.Fatalf("one sent: %v", got)
	}
	b.must(200, "POST", "/api/v1/opentodo/sync", nil) // sends nothing twice
	tasks := otd.all()
	if len(tasks) != 1 {
		t.Fatalf("one task: %+v", tasks)
	}
	first := tasks[0]
	want := fmt.Sprintf("http://localhost:8080/?item=%v", unread[0].(map[string]any)["id"])
	if first.Origin == nil || first.Origin.Provider != opentodo.Provider || first.Origin.URL != want ||
		*first.ProjectID != "p1" || first.Labels[0] != "l1" || first.Due == nil ||
		first.Due.Date != until.In(time.Local).Format(time.DateOnly) || !strings.Contains(*first.Description, want) {
		t.Fatalf("the task: %+v %+v", first, first.Origin)
	}
	if got := b.must(200, "GET", item(0)+"/opentodo", nil); got["sent"] != true || !strings.HasSuffix(got["task"].(string), "/task/t1") {
		t.Fatalf("in OpenTodo: %v", got)
	}

	// Done in OpenTodo: read here.
	done := time.Now().UnixMilli()
	otd.change("t1", func(t *opentodo.Task) { t.CompletedAt = &done })
	if got := b.must(200, "POST", "/api/v1/opentodo/sync", nil); got["doneHere"] != float64(1) || !readNow(0) {
		t.Fatalf("read here: %v", got)
	}

	// Read here: done in OpenTodo.
	b.must(204, "PATCH", item(1), map[string]any{"later": "someday"})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	if tasks := otd.all(); len(tasks) != 2 || tasks[1].Due != nil {
		t.Fatalf("someday has no date: %+v", tasks)
	}
	b.must(204, "PATCH", item(1), map[string]any{"read": true})
	if got := b.must(200, "POST", "/api/v1/opentodo/sync", nil); got["doneThere"] != float64(1) || otd.all()[1].CompletedAt == nil {
		t.Fatalf("done there: %v", got)
	}

	// By hand, whatever the moments.
	if got := b.must(200, "POST", item(2)+"/opentodo", nil); got["sent"] != true || len(otd.all()) != 3 {
		t.Fatalf("by hand: %v", got)
	}

	// A digest of the day: one task, a checklist; a ticked item is read here.
	b.must(200, "PUT", "/api/v1/opentodo/choices", map[string]any{"moments": []string{"later"}, "shape": "day", "link": "original",
		"back": true, "forth": true, "lang": "it"})
	b.must(400, "PUT", "/api/v1/opentodo/choices", map[string]any{"shape": "month"})
	b.must(204, "PATCH", item(3), map[string]any{"later": "someday"})
	b.must(204, "PATCH", item(4), map[string]any{"later": "someday"})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	tasks = otd.all()
	if len(tasks) != 4 || !strings.HasPrefix(tasks[3].Title, "Da leggere · ") || !strings.HasSuffix(tasks[3].Title, "2 articoli") {
		t.Fatalf("one digest: %+v", tasks)
	}
	note := *tasks[3].Description
	// These articles have no address of their own, so their links lead to Read even when the originals are chosen.
	if strings.Count(note, "- [ ] [") != 2 || strings.Count(note, "?item=") != 2 {
		t.Fatalf("a checklist: %q", note)
	}
	third := fmt.Sprintf("?item=%v)", unread[3].(map[string]any)["id"])
	otd.change("t4", func(t *opentodo.Task) {
		lines := strings.Split(*t.Description, "\n")
		for i, l := range lines {
			if strings.Contains(l, third) {
				lines[i] = strings.Replace(l, "- [ ]", "- [x]", 1)
			}
		}
		n := strings.Join(lines, "\n")
		t.Description = &n
	})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	if !readNow(3) || readNow(4) {
		t.Fatal("the ticked one is read, the other not")
	}
	// The other read here: ticked there, and the digest is done.
	b.must(204, "PATCH", item(4), map[string]any{"read": true})
	b.must(200, "POST", "/api/v1/opentodo/sync", nil)
	if d := otd.all()[3]; strings.Contains(*d.Description, "- [ ]") || d.CompletedAt == nil {
		t.Fatalf("digest done: %+v %q", d, *d.Description)
	}

	view := b.must(200, "GET", "/api/v1/opentodo", nil)
	if view["sent"] != float64(5) || view["open"] != float64(1) || len(view["passages"].([]any)) < 5 {
		t.Fatalf("passages: %v", view)
	}

	// An agent sees the link, changes the choices, sends and syncs; it cannot link or unlink.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	agent.must(403, "PUT", "/api/v1/opentodo", map[string]any{"url": otdSrv.URL, "token": "ot_good"})
	agent.must(403, "DELETE", "/api/v1/opentodo", nil)
	if got, isErr := tool(t, agent, "opentodo_link", nil); isErr || got["linked"] != true || strings.Contains(fmt.Sprint(got), "ot_good") {
		t.Fatalf("opentodo_link: %v", got)
	}
	if got, isErr := tool(t, agent, "set_opentodo_choices", map[string]any{"shape": "each", "link": "read", "moments": []string{"five"}, "back": true, "forth": true}); isErr ||
		got["choices"].(map[string]any)["shape"] != "each" {
		t.Fatalf("set_opentodo_choices: %v", got)
	}
	id5 := unread[5].(map[string]any)["id"]
	if got, isErr := tool(t, agent, "send_to_opentodo", map[string]any{"ids": []any{id5, 999999}}); isErr || len(got["sent"].([]any)) != 1 || len(got["notFound"].([]any)) != 1 {
		t.Fatalf("send_to_opentodo: %v", got)
	}
	if _, isErr := tool(t, agent, "sync_opentodo", nil); isErr {
		t.Fatal("sync_opentodo")
	}

	// Unlinked: nothing is known of it any more; the tasks stay in OpenTodo.
	b.must(204, "DELETE", "/api/v1/opentodo", nil)
	if got := b.must(200, "GET", "/api/v1/opentodo", nil); got["linked"] != false || len(otd.all()) != 5 {
		t.Fatalf("unlinked: %v", got)
	}
}

func TestOpenTodoClosedOnTheDemo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "PUT", "/api/v1/opentodo", map[string]any{"url": "https://todo.example.com", "token": "ot_x"})
	b.must(403, "POST", "/api/v1/opentodo/try", map[string]any{"url": "https://todo.example.com", "token": "ot_x"})
}

func TestTickedLinks(t *testing.T) {
	got := tickedLinks("- [x] [A \\] b](https://a.example/1) · S\n- [ ] [B](https://a.example/2)\n* [X] [C](http://c)\n")
	if len(got) != 2 || !got["https://a.example/1"] || !got["http://c"] {
		t.Fatalf("ticked: %v", got)
	}
}

// Ukrainian uses genitive months in dates, with three article-count forms.
func TestDigestTitleUkrainian(t *testing.T) {
	now := time.Date(2026, time.December, 21, 0, 0, 0, 0, time.UTC)
	ch := otdChoices{Lang: "uk"}
	for i, month := range []string{"січня", "лютого", "березня", "квітня", "травня", "червня", "липня", "серпня", "вересня", "жовтня", "листопада", "грудня"} {
		key := fmt.Sprintf("2026-%02d-21", i+1)
		want := "Читати · 21 " + month
		if got := digestTitle(ch, key, now); got != want {
			t.Errorf("digestTitle(%q) = %q, want %q", key, got, want)
		}
	}
	for _, tc := range []struct {
		n    int
		word string
	}{
		{0, "статей"}, {1, "стаття"}, {2, "статті"}, {4, "статті"}, {5, "статей"},
		{11, "статей"}, {12, "статей"}, {14, "статей"}, {21, "стаття"}, {22, "статті"},
		{25, "статей"}, {111, "статей"},
	} {
		want := fmt.Sprintf("Читати · тиждень 52 · %d %s", tc.n, tc.word)
		if got := digestTitle(ch, "2026-W52", now, tc.n); got != want {
			t.Errorf("digestTitle(uk, %d) = %q, want %q", tc.n, got, want)
		}
	}
}

func TestDigestTitleRussian(t *testing.T) {
	now := time.Date(2026, time.December, 21, 0, 0, 0, 0, time.UTC)
	ch := otdChoices{Lang: "ru"}
	if got := digestTitle(ch, "2026-12-21", now); got != "Прочитать · 21 декабря" {
		t.Errorf("day: %q", got)
	}
	for n, word := range map[int]string{0: "статей", 1: "статья", 3: "статьи", 5: "статей", 11: "статей", 21: "статья", 112: "статей"} {
		want := fmt.Sprintf("Прочитать · неделя 2 · %d %s", n, word)
		if got := digestTitle(ch, "2026-W02", now, n); got != want {
			t.Errorf("digestTitle(ru, %d) = %q, want %q", n, got, want)
		}
	}
}

func TestDigestTitleOtherLanguages(t *testing.T) {
	now := time.Date(2026, time.December, 21, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		lang string
		want string
	}{
		{"en", "To read · 21 December · 3 articles"},
		{"it", "Da leggere · 21 dicembre · 3 articoli"},
		{"unknown", "To read · 21 December · 3 articles"},
	} {
		if got := digestTitle(otdChoices{Lang: tc.lang}, "2026-12-21", now, 3); got != tc.want {
			t.Errorf("digestTitle(%q) = %q, want %q", tc.lang, got, tc.want)
		}
	}
}
