package server

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// skyFeed is a feed of three subjects, 20 articles each.
func skyFeed(t *testing.T) *httptest.Server {
	subjects := [3][5]string{
		{"whales sing in the ocean", "whales migrate across the ocean", "ocean whales and their calves", "ships disturb whales in the ocean", "counting whales from the ocean surface"},
		{"football club wins the league match", "football striker scores in the league", "league match ends in a football draw", "football coach leaves the league club", "injured football players miss the league match"},
		{"bread recipe with sourdough flour", "baking sourdough bread at home", "flour and water for sourdough bread", "a crisp crust for sourdough bread", "why sourdough bread needs a long rise"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, `<rss version="2.0"><channel><title>Three subjects</title><link>http://example.org</link>`)
		for i := range 60 {
			title := fmt.Sprintf("%s, part %d", subjects[i%3][i/3%5], i/15+1)
			_, _ = fmt.Fprintf(w, `<item><title>%s</title><link>http://example.org/%d</link><guid>%d</guid><pubDate>%s</pubDate><description>%s</description></item>`,
				title, i, i, time.Now().Add(-time.Duration(i)*time.Hour).UTC().Format(time.RFC1123Z), title)
		}
		_, _ = fmt.Fprint(w, `</channel></rss>`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestGalaxy(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feed := skyFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	draw := func() {
		t.Helper()
		if _, err := s.vectorPass(t.Context()); err != nil {
			t.Fatal(err)
		}
		if err := s.drawSky(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	// A look asks for the first map and does not wait for it.
	if v := b.must(200, "GET", "/api/v1/galaxy", nil); v["state"] != "making" || len(s.skyWake) != 1 {
		t.Fatalf("first look %v, asked %d", v, len(s.skyWake))
	}
	<-s.skyWake
	draw()
	if v := b.must(200, "GET", "/api/v1/galaxy", nil); v["state"] != "few" || v["needs"] != float64(galaxyFew) {
		t.Fatalf("empty %v", v)
	}

	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feed.URL})
	draw()
	v := b.must(200, "GET", "/api/v1/galaxy", nil)
	stars := v["stars"].([]any)
	if v["state"] != "ready" || len(stars) != 60 {
		t.Fatalf("map %v with %d stars", v["state"], len(stars))
	}
	if len(s.skyWake) != 0 {
		t.Fatal("a fresh map is drawn again")
	}
	// Every star is among those on its subject.
	about := func(x any) string {
		for _, w := range []string{"whales", "football", "bread"} {
			if strings.Contains(x.(map[string]any)["title"].(string), w) {
				return w
			}
		}
		return ""
	}
	byID, themes := map[any]any{}, map[any]string{}
	for _, st := range stars {
		byID[st.(map[string]any)["id"]] = st
	}
	for _, st := range stars {
		one := st.(map[string]any)
		if th := one["theme"]; th != float64(-1) {
			if was, ok := themes[th]; ok && was != about(st) {
				t.Fatalf("theme %v is about %s and %s", th, was, about(st))
			}
			themes[th] = about(st)
		}
		if near := one["near"].([]any); len(near) == 0 || about(byID[near[0]]) != about(st) {
			t.Fatalf("%v is near %v", one["title"], near)
		}
	}
	if len(themes) < 3 {
		t.Fatalf("themes %v", themes)
	}

	list := b.must(200, "GET", "/api/v1/galaxy/themes", nil)["themes"].([]any)
	first := list[0].(map[string]any)
	if len(first["names"].([]any)) == 0 || first["unread"] != first["articles"] || len(first["weeks"].([]any)) != galaxyWeeks {
		t.Fatalf("first theme %v", first)
	}
	theme := fmt.Sprintf("/api/v1/galaxy/themes/%v", first["id"])
	articles := b.must(200, "GET", theme, nil)["articles"].([]any)
	if float64(len(articles)) != first["articles"] {
		t.Fatalf("%d articles of %v", len(articles), first["articles"])
	}
	b.must(404, "GET", "/api/v1/galaxy/themes/999", nil)
	b.must(404, "GET", "/api/v1/galaxy/themes/x", nil)

	// A theme is marked read at once, and back; the map says so without being drawn again.
	var ids []any
	for _, a := range articles {
		ids = append(ids, a.(map[string]any)["id"])
	}
	if got := b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": ids}); got["marked"] != float64(len(ids)) {
		t.Fatalf("marked %v", got)
	}
	if got := b.must(200, "GET", theme, nil)["theme"].(map[string]any); got["unread"] != 0.0 {
		t.Fatalf("still unread %v", got)
	}
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": ids, "read": false})
	if got := b.must(200, "GET", theme, nil)["theme"].(map[string]any); got["unread"] != first["unread"] {
		t.Fatalf("not undone %v", got)
	}
	b.must(400, "POST", "/api/v1/items/read", map[string]any{"ids": ids, "upTo": 3})
	b.must(400, "POST", "/api/v1/items/read", map[string]any{"read": false})
	b.must(400, "POST", "/api/v1/items/read", map[string]any{"ids": make([]int, markMost+1)})

	// Keeping one shows on its star.
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": ids[0]})["kept"].(map[string]any)
	if got := b.must(200, "GET", theme, nil)["theme"].(map[string]any); got["kept"] != 1.0 {
		t.Fatalf("kept %v, %v", kept["id"], got)
	}

	found := b.must(200, "GET", "/api/v1/galaxy/search?q=whales", nil)["stars"].([]any)
	if len(found) == 0 || byID[found[0]] != nil && about(byID[found[0]]) != "whales" {
		t.Fatalf("found %v", found)
	}
	b.must(400, "GET", "/api/v1/galaxy/search?q=", nil)

	// What is close to a collection and not in it is found; what is in a collection below it is in it.
	var whales []any
	for _, st := range stars {
		if about(st) == "whales" {
			whales = append(whales, st.(map[string]any)["id"])
		}
	}
	b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"ids": whales[:10], "do": "label", "label": "Sea"})
	b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"ids": whales[10:13], "do": "label", "label": "Sea/Deep"})
	near := b.must(200, "GET", "/api/v1/galaxy/close?collection=Sea", nil)["articles"].([]any)
	if len(near) == 0 || near[0].(map[string]any)["ties"].(float64) < galaxyTies {
		t.Fatalf("close to the sea: %v", near)
	}
	for _, x := range near {
		if in := x.(map[string]any)["collections"]; about(x) != "whales" || in != nil {
			t.Fatalf("%v is close to the sea, in %v", x, in)
		}
	}
	b.must(400, "GET", "/api/v1/galaxy/close", nil)
	for _, st := range b.must(200, "GET", "/api/v1/galaxy", nil)["stars"].([]any) {
		if one := st.(map[string]any); one["id"] == whales[11] && (one["collections"].([]any)[0] != "Sea/Deep" || one["sourceId"] == nil) {
			t.Fatalf("a star in a collection: %v", one)
		}
	}
	// A closer look at some of them.
	if got := b.must(200, "GET", fmt.Sprintf("/api/v1/galaxy/articles?ids=%.0f,%.0f", whales[0], whales[1]), nil)["items"].([]any); len(got) != 2 || got[0].(map[string]any)["summary"] == "" {
		t.Fatalf("looked at %v", got)
	}
	b.must(400, "GET", "/api/v1/galaxy/articles?ids=x", nil)
	b.must(400, "GET", "/api/v1/galaxy/articles?ids=1"+strings.Repeat(",1", galaxyLooked), nil)

	// It is compressed for who takes it.
	r := httptest.NewRequest("GET", "/api/v1/galaxy", nil)
	r.Header.Set("Cookie", b.cookie)
	r.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	zr, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	var zipped galaxyView
	if err := json.NewDecoder(zr).Decode(&zipped); err != nil || len(zipped.Stars) != 60 {
		t.Fatalf("compressed: %d stars, %v", len(zipped.Stars), err)
	}

	// Agents ask for the themes, then for one.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, isErr := tool(t, agent, "article_themes", map[string]any{}); isErr || len(got["themes"].([]any)) != len(list) {
		t.Fatalf("article_themes %v", got)
	}
	if got, isErr := tool(t, agent, "article_themes", map[string]any{"theme": first["id"]}); isErr || len(got["articles"].([]any)) != len(ids) {
		t.Fatalf("article_themes of one %v", got)
	}
	if got, isErr := tool(t, agent, "article_themes", map[string]any{"collection": "Sea"}); isErr || len(got["articles"].([]any)) != len(near) {
		t.Fatalf("article_themes of a collection %v", got)
	}
	if _, isErr := tool(t, agent, "article_themes", map[string]any{"theme": 999}); !isErr {
		t.Fatal("an unknown theme was found")
	}

	// The map outlives the server, an old one is drawn again behind the answer, a spoiled one anew.
	s.sky.chart, s.sky.looked = nil, false
	if v := b.must(200, "GET", "/api/v1/galaxy/themes", nil); v["state"] != "ready" {
		t.Fatalf("after a restart %v", v["state"])
	}
	s.sky.chart.Made = s.Now().Add(-galaxyEvery)
	if v := b.must(200, "GET", "/api/v1/galaxy/themes", nil); v["state"] != "ready" || len(s.skyWake) != 1 {
		t.Fatalf("old map %v, asked %d", v["state"], len(s.skyWake))
	}
	s.sky.chart, s.sky.looked = nil, false
	if err := os.WriteFile(s.chartFile(), []byte(`{"Stars":[{"Item":1}],"Themes":[{"Parent":-1}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if v := b.must(200, "GET", "/api/v1/galaxy/themes", nil); v["state"] != "making" {
		t.Fatalf("spoiled map %v", v["state"])
	}
}
