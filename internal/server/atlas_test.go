package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAtlas(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `<rss version="2.0"><channel><title>News</title>
<item><title>A new model</title><guid>1</guid><description>It rained. Sam Altman, the chief executive of OpenAI, spoke in Italy. Altman smiled.</description></item>
<item><title>Another day</title><guid>2</guid><description>On Monday we saw Sam Altman again, far from OpenAI.</description></item>
<item><title>Late</title><guid>3</guid><description>They say that Altman is late for his train.</description></item>
<item><title>Alone</title><guid>4</guid><description>Here we read of Nokia, and of nothing else.</description></item></channel></rss>`)
	}))
	t.Cleanup(feeds.Close)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/atlas", nil)
	b.must(401, "GET", "/api/v1/atlas/1", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})

	if got := b.must(200, "GET", "/api/v1/atlas", nil); len(got["names"].([]any)) != 0 || got["reading"] != true {
		t.Fatalf("before reading: %v", got)
	}
	if n, err := s.namesPass(t.Context()); n != 4 || err != nil {
		t.Fatalf("read %d: %v", n, err)
	}
	if n, err := s.namesPass(t.Context()); n != 0 || err != nil {
		t.Fatalf("read again %d: %v", n, err)
	}
	all := b.must(200, "GET", "/api/v1/atlas", nil)
	if names := all["names"].([]any); len(names) != 5 || len(all["ties"].([]any)) == 0 || all["reading"] != false {
		t.Fatalf("atlas %v", all)
	}
	b.must(400, "GET", "/api/v1/atlas?kind=planet", nil)
	if got := b.must(200, "GET", "/api/v1/atlas?kind=person", nil)["names"].([]any); len(got) != 1 {
		t.Fatalf("people %v", got)
	}
	found := b.must(200, "GET", "/api/v1/atlas?q=altm", nil)["names"].([]any)
	if len(found) != 2 || found[0].(map[string]any)["name"] != "Sam Altman" {
		t.Fatalf("found %v", found)
	}
	sam, altman := found[0].(map[string]any)["id"], found[1].(map[string]any)["id"]

	// Everything on it, with the sentence that names it in each article.
	item := b.must(200, "GET", "/api/v1/items?show=all&q=rained", nil)["items"].([]any)[0].(map[string]any)["id"]
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": item})["kept"].(map[string]any)["id"]
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept), map[string]any{"quote": "Altman smiled.", "at": 0, "note": "why?"})
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept), map[string]any{"quote": "It rained.", "at": 0})
	if _, err := s.namesPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	page := func(id any) map[string]any {
		return b.must(200, "GET", fmt.Sprintf("/api/v1/atlas/%v", id), nil)["name"].(map[string]any)
	}
	p := page(sam)
	if p["kind"] != "person" || p["articles"] != float64(2) || p["kept"] != float64(1) {
		t.Errorf("counts %v", p)
	}
	if intro := p["intro"].(map[string]any); intro["text"] != "Sam Altman, the chief executive of OpenAI, spoke in Italy." || intro["source"] != "News" {
		t.Errorf("intro %v", intro)
	}
	if marks := p["marks"].([]any); len(marks) != 1 || marks[0].(map[string]any)["quote"] != "Altman smiled." {
		t.Errorf("marks %v", marks)
	}
	if beside := p["beside"].([]any); len(beside) != 1 || beside[0].(map[string]any)["name"] != "OpenAI" {
		t.Errorf("beside %v", beside)
	}
	for _, it := range p["items"].([]any) {
		if !strings.Contains(it.(map[string]any)["saying"].(string), "Altman") {
			t.Errorf("saying %v", it)
		}
	}
	if like := p["like"].([]any); len(like) != 1 || like[0].(map[string]any)["id"] != altman {
		t.Errorf("like %v", like)
	}
	if len(p["memory"].([]any)) != 1 || len(p["sources"].([]any)) != 1 {
		t.Errorf("memory or sources %v", p)
	}
	b.must(404, "GET", "/api/v1/atlas/99999", nil)
	b.must(404, "GET", "/api/v1/atlas/x", nil)

	// The article names what leads somewhere, as it writes it; Nokia is in no other.
	about := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", item), nil)["item"].(map[string]any)["entities"].([]any)
	if first := about[0].(map[string]any); first["name"] != "Sam Altman" || first["written"] != "Sam Altman" || first["others"] != float64(1) {
		t.Errorf("about %v", about)
	}
	alone := b.must(200, "GET", "/api/v1/items?show=all&q=nokia", nil)["items"].([]any)[0].(map[string]any)["id"]
	if e := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", alone), nil)["item"].(map[string]any)["entities"]; e != nil {
		t.Errorf("Nokia leads nowhere: %v", e)
	}

	// The same one, and back.
	name := fmt.Sprintf("/api/v1/atlas/%v", altman)
	b.must(204, "PATCH", name, map[string]any{"sameAs": sam})
	if p := page(altman); p["id"] != sam || p["articles"] != float64(3) || len(p["joined"].([]any)) != 1 || len(p["like"].([]any)) != 0 {
		t.Errorf("joined %v", p)
	}
	b.must(204, "PATCH", name, map[string]any{"sameAs": 0})
	b.must(400, "PATCH", name, map[string]any{"sameAs": altman})
	b.must(400, "PATCH", name, map[string]any{"kind": "planet"})
	b.must(404, "PATCH", "/api/v1/atlas/99999", map[string]any{"hidden": true})
	b.must(204, "PATCH", name, map[string]any{"hidden": true})
	b.must(404, "GET", name, nil)
	b.must(204, "PATCH", name, map[string]any{"hidden": false, "kind": "person"})
	if p := page(altman); p["sure"] != true {
		t.Errorf("said by the person: %v", p)
	}

	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, isErr := tool(t, agent, "atlas", map[string]any{"name": "sam altman"}); isErr || got["articles"] != float64(2) || len(got["newest"].([]any)) != 2 {
		t.Errorf("atlas tool %v", got)
	}
	if got, isErr := tool(t, agent, "atlas", map[string]any{"find": "open"}); isErr || len(got["names"].([]any)) != 1 {
		t.Errorf("atlas tool, found %v", got)
	}
	if _, isErr := tool(t, agent, "atlas", map[string]any{"name": "nobody at all"}); !isErr {
		t.Error("a name that is not there")
	}
	if got, isErr := tool(t, agent, "change_name", map[string]any{"id": altman, "sameAs": sam}); isErr || got["done"] != true {
		t.Errorf("change_name %v", got)
	}
}
