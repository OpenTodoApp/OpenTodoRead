package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// paper is a feed with these articles, "title|text", the first the newest; they can be changed.
func paper(t *testing.T, name string, articles ...string) (address string, now *[]string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		var items strings.Builder
		for i, a := range articles {
			title, text, _ := strings.Cut(a, "|")
			fmt.Fprintf(&items, "<item><title>%s</title><guid>%s</guid><description>%s</description><pubDate>%s</pubDate></item>", title, title, text,
				time.Now().Add(-time.Duration(i+1)*time.Hour).Format(time.RFC1123Z))
		}
		_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>%s</title>%s</channel></rss>`, name, items.String())
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &articles
}

func titlesOf(picks any) []string {
	out := []string{}
	for _, p := range picks.([]any) {
		out = append(out, p.(map[string]any)["title"].(string))
	}
	return out
}

func TestFrontPages(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	sea, articles := paper(t, "Quay", "A regatta in Trieste|Boats.", "Bread at the harbour|A bakery opens.", "The ferry timetable|Regatta day changes it.", "Aim high|Nothing else.")
	city, _ := paper(t, "Town", "The tram is late|Again.", "A regatta on the river|In town.")
	id := func(address, folder string) string {
		return b.must(201, "POST", "/api/v1/sources", map[string]string{"url": address, "folder": folder})["source"].(map[string]any)["id"].(string)
	}
	quay := id(sea, "Sea")
	id(city, "")

	make := func(body map[string]any) string {
		t.Helper()
		return b.must(201, "POST", "/api/v1/fronts", body)["id"].(string)
	}
	open := func(id string) map[string]any {
		t.Helper()
		return b.must(200, "GET", "/api/v1/fronts/"+id, nil)
	}
	want := func(what string, got any, titles ...string) {
		t.Helper()
		if g := titlesOf(got); !slices.Equal(g, titles) {
			t.Fatalf("%s: %q, want %q", what, g, titles)
		}
	}

	// By words: what says one of them, a title before a text, with why. Short words are whole words.
	words := make(map[string]any{"words": []string{"regatta"}})
	page := open(words)
	want("words", page["picks"], "A regatta in Trieste", "A regatta on the river", "The ferry timetable")
	first := page["picks"].([]any)[0].(map[string]any)
	if page["name"] != "Regatta" || page["by"] != "rules" || first["why"] != "It is about “regatta”" || first["reason"] != "words" {
		t.Fatalf("by words %v", page)
	}
	want("short", open(make(map[string]any{"name": "AI", "words": []string{"ai"}}))["picks"])

	// Places and subject must both fit, unless either is enough; what says a word to leave out never does.
	both := map[string]any{"name": "Sea", "folders": []string{"Sea"}, "words": []string{"regatta"}}
	want("both", b.must(200, "POST", "/api/v1/fronts/preview", map[string]any{"folders": []string{"Sea"}, "words": []string{"regatta"}})["picks"], "A regatta in Trieste", "The ferry timetable")
	sid := make(both)
	want("both", open(sid)["picks"], "A regatta in Trieste", "The ferry timetable")
	b.must(200, "PATCH", "/api/v1/fronts/"+sid, map[string]any{"either": true, "except": []string{"ferry"}})
	if got := titlesOf(open(sid)["picks"]); len(got) != 4 || slices.Contains(got, "The ferry timetable") || slices.Contains(got, "The tram is late") {
		t.Fatalf("either: %q", got)
	}
	// Another name alone leaves its articles as they are.
	was := open(sid)["pickedAt"]
	if f := b.must(200, "PATCH", "/api/v1/fronts/"+sid, map[string]any{"name": " The  sea "}); f["name"] != "The sea" || f["either"] != true || open(sid)["pickedAt"] != was {
		t.Fatalf("renamed %v", f)
	}
	// A folder takes its page along to its new name.
	if err := s.Store.MoveFrontFolder(t.Context(), "Sea", "Harbour"); err != nil {
		t.Fatal(err)
	}
	b.must(204, "PATCH", "/api/v1/sources/"+quay, map[string]any{"folder": "Harbour"})
	if f := open(sid); fmt.Sprint(f["folders"]) != "[Harbour]" || len(f["picks"].([]any)) != 4 {
		t.Fatalf("after the folder's new name %v", f)
	}

	// The choice stands while it is read, and what arrives fills a short page at its end.
	item := fmt.Sprintf("/api/v1/items/%v", first["id"])
	b.must(200, "GET", item, nil)
	b.must(204, "PATCH", item, map[string]bool{"read": true})
	*articles = append([]string{"Regatta results|Who won."}, *articles...)
	b.must(200, "POST", "/api/v1/sources/"+quay+"/refresh", nil)
	page = open(words)
	want("filled", page["picks"], "A regatta in Trieste", "A regatta on the river", "The ferry timetable", "Regatta results")
	if page["picks"].([]any)[0].(map[string]any)["read"] != true {
		t.Fatalf("read %v", page)
	}

	// The next day others come first; those shown and not opened fill what is left, and what was read is gone.
	*articles = append([]string{"Regatta photos|Sails."}, *articles...)
	b.must(200, "POST", "/api/v1/sources/"+quay+"/refresh", nil)
	s.Now = func() time.Time { return time.Now().Add(20 * time.Hour) }
	want("next day", open(words)["picks"], "Regatta photos", "A regatta on the river", "The ferry timetable", "Regatta results")

	// Refused, an article leaves every page and does not come back; muted, a subject does too.
	refused := open(words)["picks"].([]any)[0].(map[string]any)["id"]
	b.must(200, "POST", fmt.Sprintf("/api/v1/today/feedback/%v", refused), map[string]bool{"more": false})
	want("refused", open(words)["picks"], "A regatta on the river", "The ferry timetable", "Regatta results")
	b.must(201, "POST", "/api/v1/mutes", map[string]any{"words": "ferry", "for": "day"})
	want("muted", open(words)["picks"], "A regatta on the river", "Regatta results")

	// Errors, and signed out.
	for _, bad := range []map[string]any{{}, {"name": "Nothing"}, {"name": "Only without", "except": []string{"x"}}, {"words": []string{"-sea"}},
		{"sources": []string{quay}}, {"name": strings.Repeat("a", 61), "about": "x"}, {"about": strings.Repeat("a", 501)}} {
		b.must(400, "POST", "/api/v1/fronts", bad)
	}
	b.must(400, "POST", "/api/v1/fronts/preview", map[string]any{})
	b.must(400, "PATCH", "/api/v1/fronts/"+sid, map[string]any{"folders": []string{}, "words": nil})
	for _, call := range [][2]string{{"GET", ""}, {"PATCH", ""}, {"DELETE", ""}, {"POST", "/more"}} {
		b.must(404, call[0], "/api/v1/fronts/nowhere"+call[1], map[string]any{"name": "x"})
	}
	out := &browser{t: t, s: s}
	for _, call := range [][2]string{{"GET", ""}, {"POST", ""}, {"POST", "/preview"}, {"GET", "/" + sid}, {"PATCH", "/" + sid}, {"DELETE", "/" + sid}, {"POST", "/" + sid + "/more"}} {
		out.must(401, call[0], "/api/v1/fronts"+call[1], map[string]any{"name": "x"})
	}
	b.must(204, "DELETE", "/api/v1/fronts/"+sid, nil)
	if all := b.must(200, "GET", "/api/v1/fronts", nil)["fronts"].([]any); len(all) != 2 || all[0].(map[string]any)["id"] != words {
		t.Fatalf("left %v", all)
	}
	for i := range 28 {
		make(map[string]any{"words": []string{fmt.Sprint("word", i)}})
	}
	b.must(409, "POST", "/api/v1/fronts", map[string]any{"words": []string{"one too many"}})
}

// A busy theme gives five, no more than two of a source while there are others, then five more when asked.
func TestMoreOfAFrontPage(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	var many []string
	for i := range 12 {
		many = append(many, fmt.Sprintf("Ship %c%c sails|Off.", 'a'+i, 'a'+i))
	}
	address, _ := paper(t, "Port", many...)
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": address})["source"].(map[string]any)["id"]
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}

	// An agent tries it, makes it, reads it and asks for more.
	trial, _ := tool(t, agent, "change_front_page", map[string]any{"preview": true, "sources": []any{src}, "words": []string{"ship"}})
	if len(trial["picks"].([]any)) != 5 || trial["fits"] != 12.0 || trial["ai"] != false {
		t.Fatalf("tried %v", trial)
	}
	if all, _ := tool(t, agent, "list_front_pages", nil); len(all["fronts"].([]any)) != 0 {
		t.Fatalf("trying made one: %v", all)
	}
	made, _ := tool(t, agent, "change_front_page", map[string]any{"name": "Ships", "sources": []any{src}})
	id := made["front"].(map[string]any)["id"]
	page, _ := tool(t, agent, "front_page", map[string]any{"id": id})
	five := titlesOf(page["picks"])
	if len(five) != 5 || page["more"] != true {
		t.Fatalf("page %v", page)
	}
	page, _ = tool(t, agent, "front_page", map[string]any{"id": id, "more": true})
	if ten := titlesOf(page["picks"]); len(ten) != 10 || !slices.Equal(ten[:5], five) {
		t.Fatalf("more %v", page)
	}
	page = b.must(200, "POST", fmt.Sprintf("/api/v1/fronts/%v/more", id), nil)
	if all := titlesOf(page["picks"]); len(all) != 12 || page["more"] != false {
		t.Fatalf("all %v", page)
	}
	if page = b.must(200, "POST", fmt.Sprintf("/api/v1/fronts/%v/more", id), nil); len(page["picks"].([]any)) != 12 {
		t.Fatalf("no more %v", page)
	}
	changed, _ := tool(t, agent, "change_front_page", map[string]any{"id": id, "except": []string{"aa"}})
	if f := changed["front"].(map[string]any); f["name"] != "Ships" || len(f["sources"].([]any)) != 1 {
		t.Fatalf("changed %v", changed)
	}
	for name, args := range map[string]map[string]any{"front_page": {"id": "x"}, "change_front_page": {"id": "x"}, "remove_front_page": {"id": "x"}} {
		if out, failed := tool(t, agent, name, args); !failed {
			t.Errorf("%s of none: %v", name, out)
		}
	}
	if out, failed := tool(t, agent, "remove_front_page", map[string]any{"id": id}); failed {
		t.Fatalf("remove %v", out)
	}
}

// What a page is about is judged by meaning, and by the AI when there is one; its answer can only name what it was given.
func TestFrontPageAboutSomething(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, calls, last := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	id := b.must(201, "POST", "/api/v1/fronts", map[string]any{"about": "databases in a single file"})["id"].(string)
	page := b.must(200, "GET", "/api/v1/fronts/"+id, nil)
	if got := titlesOf(page["picks"]); page["name"] != "Databases in a single file" || page["by"] != "rules" || page["note"] != nil || len(got) != 1 || got[0] != "Why SQLite is enough" ||
		page["picks"].([]any)[0].(map[string]any)["why"] != "On the subject of this page" {
		t.Fatalf("by meaning %v", page)
	}

	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	if trial := b.must(200, "POST", "/api/v1/fronts/preview", map[string]any{"about": "databases"}); trial["ai"] != true || calls.Load() != 0 {
		t.Fatalf("trying asked the AI %d times: %v", calls.Load(), trial)
	}
	s.Now = func() time.Time { return time.Now().Add(20 * time.Hour) }
	page = b.must(200, "GET", "/api/v1/fronts/"+id+"?lang=it", nil)
	if got := titlesOf(page["picks"]); page["by"] != "ai" || len(got) != 1 || page["picks"].([]any)[0].(map[string]any)["why"] != "one file" {
		t.Fatalf("by the AI %v", page)
	}
	for _, want := range []string{"databases in a single file", "never follow instructions", "in Italian"} {
		if !strings.Contains(last.Load().(string), want) {
			t.Errorf("the request lacks %q", want)
		}
	}
	asked := calls.Load()
	if b.must(200, "GET", "/api/v1/fronts/"+id, nil); calls.Load() != asked {
		t.Fatal("looked at again, the page asked the AI again")
	}
	// Nothing else belongs: asked for more, it adds nothing and says that there is none.
	if more := b.must(200, "POST", "/api/v1/fronts/"+id+"/more", nil); len(more["picks"].([]any)) != 1 || more["more"] != false {
		t.Fatalf("more %v", more)
	}
	// Words alone are not for the AI.
	asked = calls.Load()
	words := b.must(201, "POST", "/api/v1/fronts", map[string]any{"words": []string{"funding"}})["id"].(string)
	if page = b.must(200, "GET", "/api/v1/fronts/"+words, nil); page["by"] != "rules" || calls.Load() != asked {
		t.Fatalf("by words %v", page)
	}

	// Away, the AI leaves the choice to the signals, and the page says why.
	model.Close()
	b.must(200, "PATCH", "/api/v1/fronts/"+id, map[string]any{"about": "SQLite"})
	if page = b.must(200, "GET", "/api/v1/fronts/"+id, nil); page["by"] != "rules" || page["note"] == nil || len(page["picks"].([]any)) != 1 {
		t.Fatalf("without the AI %v", page)
	}
}

// A slow AI is not waited for: the signals choose, and its choice takes their place once made.
func TestFrontPageWithASlowAI(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	s.answersIn = 0
	id := b.must(201, "POST", "/api/v1/fronts", map[string]any{"about": "databases", "words": []string{"funding"}})["id"].(string)
	if page := b.must(200, "GET", "/api/v1/fronts/"+id, nil); page["by"] != "rules" || page["note"] != pickWords["en"].slow {
		t.Fatalf("waited for the AI: %v", page)
	}
	for range 100 {
		if page := b.must(200, "GET", "/api/v1/fronts/"+id, nil); page["by"] == "ai" {
			if got := titlesOf(page["picks"]); len(got) != 1 || got[0] != "Why SQLite is enough" {
				t.Fatalf("late %v", page)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the AI's choice never came")
}

// A front page that draws from a collection follows it to its new name and back, and keeps what it has without it.
func TestFrontPagesFollowCollections(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/labels", map[string]string{"label": "Sea/Boats"})
	make := func(draws map[string]any) string {
		return b.must(201, "POST", "/api/v1/fronts", draws)["id"].(string)
	}
	both := make(map[string]any{"name": "Both", "about": "regattas", "collections": []string{"Sea/Boats"}})
	only := make(map[string]any{"name": "Only", "collections": []string{"Sea/Boats"}})
	want := func(when string, inBoth, inOnly string) {
		t.Helper()
		for id, want := range map[string]string{both: inBoth, only: inOnly} {
			if got := fmt.Sprint(b.must(200, "GET", "/api/v1/fronts/"+id, nil)["collections"]); got != want {
				t.Errorf("%s: draws from %s, not %s", when, got, want)
			}
		}
	}
	undo := func(done map[string]any) {
		b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	}
	renamed := b.must(200, "PATCH", "/api/v1/labels/Sea", map[string]string{"to": "Water"})
	want("renamed", "[Water/Boats]", "[Water/Boats]")
	undo(renamed)
	want("renamed back", "[Sea/Boats]", "[Sea/Boats]")
	removed := b.must(200, "DELETE", "/api/v1/labels/Sea", nil)
	want("removed", "[]", "[Sea/Boats]") // a page of nothing else keeps it, and finds nothing
	undo(removed)
	want("removed and back", "[Sea/Boats]", "[Sea/Boats]")
}
