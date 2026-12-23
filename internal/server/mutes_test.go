package server

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMutes(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Now()
	s.Now = func() time.Time { return now }
	s.Fetcher.Now = s.Now
	feeds, n := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/mutes", nil)
	b.must(401, "POST", "/api/v1/mutes", map[string]string{"words": "funding", "for": "week"})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)["id"].(string)
	list := func(query string) []map[string]any {
		t.Helper()
		var all []map[string]any
		for _, it := range b.must(200, "GET", "/api/v1/items?"+query, nil)["items"].([]any) {
			all = append(all, it.(map[string]any))
		}
		return all
	}
	unread := func() float64 {
		t.Helper()
		return b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)["unread"].(float64)
	}
	see := func(when string, want int) { // in all there is the one put off too
		t.Helper()
		if got, all := len(list("show=unread")), len(list("show=all")); got != want || all != want+1 || unread() != float64(want) {
			t.Fatalf("%s: %d unread, %d in all, %v counted, want %d", when, got, all, unread(), want)
		}
	}
	mutes := func() []any { t.Helper(); return b.must(200, "GET", "/api/v1/mutes", nil)["mutes"].([]any) }
	path := func(it map[string]any) string { return "/api/v1/items/" + itemKey(it["id"]) }

	for _, in := range []map[string]string{
		{"words": "", "for": "week"}, {"words": "-funding", "for": "week"}, {"words": "funding"}, {"words": "funding", "for": "year"},
		{"words": strings.Repeat("a", 201), "for": "week"},
	} {
		b.must(400, "POST", "/api/v1/mutes", in)
	}
	b.must(400, "POST", "/api/v1/mutes/preview", map[string]string{"words": " "})
	b.must(404, "DELETE", "/api/v1/mutes/nope", nil)

	// Five of seven articles are today's; the person puts one funding round off, keeps one and collects one.
	picks := b.must(200, "GET", "/api/v1/today", nil)["picks"].([]any)
	if len(picks) != 5 {
		t.Fatalf("picks %v", picks)
	}
	rounds := list("show=all&q=funding")
	b.must(204, "PATCH", path(rounds[0]), map[string]string{"later": now.Add(24 * time.Hour).UTC().Format(time.RFC3339)})
	b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": rounds[1]["id"]})
	b.must(204, "PUT", path(rounds[2])+"/labels/mine", nil)

	pre := b.must(200, "POST", "/api/v1/mutes/preview", map[string]string{"words": "funding"})
	if pre["matches"].(float64) != 3 || len(pre["items"].([]any)) != 3 {
		t.Fatalf("preview %v", pre)
	}
	see("a preview mutes nothing", 6)
	m := b.must(201, "POST", "/api/v1/mutes", map[string]string{"words": "funding", "for": "week"})["mute"].(map[string]any)
	if m["hidden"].(float64) != 3 || m["until"] != now.AddDate(0, 0, 7).UTC().Format(time.RFC3339) {
		t.Fatalf("mute %v", m)
	}
	see("what the person kept or collected stays", 3)
	if len(list("show=later")) != 1 || len(list("show=all&q=funding")) != 6 || len(list("show=unread&label=mine")) != 1 {
		t.Fatal("what was put off is in its list, and a search finds everything")
	}
	hidden := []string{}
	for _, it := range rounds[3:] {
		hidden = append(hidden, itemKey(it["id"]))
	}
	for _, p := range b.must(200, "GET", "/api/v1/today", nil)["picks"].([]any) {
		if slices.Contains(hidden, itemKey(p.(map[string]any)["id"])) {
			t.Fatalf("a muted article is among the five: %v", p)
		}
	}

	// What arrives is hidden too, but a watcher asked for it by name.
	b.must(201, "POST", "/api/v1/watchers", map[string]string{"words": "startup"})
	n.Store(8)
	b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	see("new ones are hidden", 3)
	if w := b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any)[0].(map[string]any); w["new"].(float64) != 2 {
		t.Fatalf("the watcher finds them: %v", w)
	}
	// Marking all read leaves them unread; opening one brings it back to the person.
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"source": src, "upTo": 1 << 40})
	b.must(200, "GET", "/api/v1/items/"+hidden[0], nil)
	if got := list("show=unread"); len(got) != 1 || itemKey(got[0]["id"]) != hidden[0] {
		t.Fatalf("only the one opened: %v", got)
	}

	// The same words set the new end, and by hand it ends at once.
	again := b.must(201, "POST", "/api/v1/mutes", map[string]string{"words": "Funding", "for": "always"})["mute"].(map[string]any)
	if again["id"] != m["id"] || again["until"] != nil || len(mutes()) != 1 {
		t.Fatalf("again %v", again)
	}
	if back := b.must(200, "DELETE", "/api/v1/mutes/"+m["id"].(string), nil)["back"].(float64); back != 4 || len(list("show=unread")) != 5 {
		t.Fatalf("back %v", back)
	}

	// Another one ends by itself: what it hid stays away, what comes later is shown.
	b.must(201, "POST", "/api/v1/mutes", map[string]string{"words": "funding", "for": "day"})
	if got := len(list("show=unread")); got != 1 {
		t.Fatalf("muted again: %d", got)
	}
	now = now.Add(25 * time.Hour)
	if len(mutes()) != 0 {
		t.Fatal("it ended")
	}
	n.Store(9)
	b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	var titles []string
	for _, it := range list("show=unread&source=" + src) {
		titles = append(titles, it["title"].(string))
	}
	if !slices.Contains(titles, "Startup 8 raises funding round") || slices.Contains(titles, "Startup 7 raises funding round") {
		t.Fatalf("after the end: %v", titles)
	}
}

func TestMutedPickGivesItsPlace(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	before := b.must(200, "GET", "/api/v1/today", nil)
	title := before["picks"].([]any)[0].(map[string]any)["title"].(string)
	b.must(201, "POST", "/api/v1/mutes", map[string]string{"words": `title:"` + title + `"`, "for": "day"})
	after := b.must(200, "GET", "/api/v1/today", nil)
	if len(after["picks"].([]any)) != 5 || after["pickedAt"] != before["pickedAt"] {
		t.Fatalf("the next best takes the place, in the same choice: %v", after)
	}
	for _, p := range after["picks"].([]any) {
		if p.(map[string]any)["title"] == title {
			t.Fatalf("%s is muted", title)
		}
	}
}

func TestMutesForAgents(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}

	if out, bad := tool(t, agent, "mute_subject", map[string]any{"words": "funding", "for": "ages"}); !bad {
		t.Fatalf("for how long? %v", out)
	}
	if out, _ := tool(t, agent, "preview_mute", map[string]any{"words": "funding"}); out["matches"].(float64) != 6 || len(out["articles"].([]any)) != 5 {
		t.Fatalf("preview %v", out)
	}
	out, _ := tool(t, agent, "mute_subject", map[string]any{"words": "funding", "for": "month"})
	id := out["mute"].(map[string]any)["id"].(string)
	if list, _ := tool(t, agent, "list_articles", nil); len(list["articles"].([]any)) != 1 {
		t.Fatalf("articles %v", list)
	}
	if list, _ := tool(t, agent, "list_muted", nil); list["mutes"].([]any)[0].(map[string]any)["hidden"].(float64) != 6 {
		t.Fatalf("muted %v", list)
	}
	if out, _ := tool(t, agent, "end_mute", map[string]any{"id": id}); out["back"].(float64) != 6 {
		t.Fatalf("end %v", out)
	}
	if out, bad := tool(t, agent, "end_mute", map[string]any{"id": id}); !bad {
		t.Fatalf("ended already: %v", out)
	}
}

// itemKey is an article's id as an answer has it, for an address.
func itemKey(id any) string { return strconv.FormatInt(int64(id.(float64)), 10) }
