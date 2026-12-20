package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// growingFeed adds a funding round to its items each time it is asked.
func growingFeed(t *testing.T) (*httptest.Server, *atomic.Int32) {
	var n atomic.Int32
	n.Store(6)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		var items strings.Builder
		for i := range int(n.Load()) {
			fmt.Fprintf(&items, `<item><title>Startup %d raises funding round</title><guid>f%d</guid><description>Money for café número %d</description></item>`, i, i, i)
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>News</title>
<item><title>Why SQLite is enough</title><guid>s1</guid><author>Ada</author><description>A single file and transactions you can trust.</description></item>
%s</channel></rss>`, items.String())
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func TestSearchRulesAndSuggestions(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)

	// Search finds words in the text, without accents, and the start of the last word.
	for q, want := range map[string]int{"transactions": 1, "sqli": 1, "cafe numero": 6, "nothing here": 0, `"); DROP`: 0} {
		got := len(b.must(200, "GET", "/api/v1/items?show=all&q="+url.QueryEscape(q), nil)["items"].([]any))
		if got != want {
			t.Errorf("search %q: %d, want %d", q, got, want)
		}
	}

	// Skipping six funding items without opening them suggests a rule.
	all := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	var sqlite string
	for _, it := range all {
		m := it.(map[string]any)
		if strings.HasPrefix(m["title"].(string), "Startup") {
			b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%v", m["id"]), map[string]bool{"read": true})
		} else {
			sqlite = fmt.Sprint(m["id"])
		}
	}
	b.must(200, "GET", "/api/v1/items/"+sqlite, nil) // opened
	sug := b.must(200, "GET", "/api/v1/suggestions", nil)["suggestions"].([]any)
	if len(sug) == 0 {
		t.Fatal("no suggestion")
	}
	first := sug[0].(map[string]any)
	// "Startup", "raises", "funding" and "round" always come together: one suggestion, the first word.
	if len(sug) != 1 || first["word"] != "startup" || first["skipped"].(float64) != 6 || first["sourceId"] != src["id"] {
		t.Fatalf("suggestion %v", first)
	}

	// The rule it proposes: funding goes read, and the next one too.
	b.must(400, "POST", "/api/v1/rules", map[string]any{"field": "title", "words": []string{" "}, "action": "read"})
	b.must(400, "POST", "/api/v1/rules", map[string]any{"field": "title", "words": []string{"x"}, "action": "label"})
	rule := b.must(201, "POST", "/api/v1/rules", map[string]any{"sourceId": src["id"], "field": "title", "words": []string{"Funding"}, "action": "read"})
	if rule["applied"].(float64) != 0 { // all six were already read
		t.Fatalf("rule %v", rule)
	}
	b.must(201, "POST", "/api/v1/rules", map[string]any{"field": "any", "words": []string{"sqlite"}, "action": "label", "label": "Databases"})
	// A rule on one word of a group answers the group: "startup" is not proposed any more.
	if sg := b.must(200, "GET", "/api/v1/suggestions", nil)["suggestions"].([]any); len(sg) != 0 {
		t.Fatalf("a suggestion already answered by a rule: %v", sg)
	}
	n.Store(8)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	if unread := b.must(200, "GET", "/api/v1/items", nil)["items"].([]any); len(unread) != 1 {
		t.Fatalf("the new funding items are not read: %v", unread)
	}
	labelled := b.must(200, "GET", "/api/v1/items?show=all&label=Databases", nil)["items"].([]any)
	if len(labelled) != 1 || labelled[0].(map[string]any)["labels"].([]any)[0] != "Databases" || labelled[0].(map[string]any)["byRule"] != "Databases" {
		t.Fatalf("label %v", labelled)
	}
	if l := b.must(200, "GET", "/api/v1/labels", nil)["labels"].([]any); len(l) != 1 {
		t.Fatalf("labels %v", l)
	}
	b.must(204, "DELETE", "/api/v1/items/"+sqlite+"/labels/Databases", nil)
	b.must(204, "PUT", "/api/v1/items/"+sqlite+"/labels/Later", nil)
	rules := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any)
	if len(rules) != 2 || rules[0].(map[string]any)["hits"].(float64) != 2 {
		t.Fatalf("rules %v", rules)
	}
	// A preview says what a rule would match, read or not, without keeping it.
	pv := b.must(200, "POST", "/api/v1/rules/preview", map[string]any{"field": "title", "words": []string{"funding", "nothing"}, "action": "read"})
	if pv["matches"].(float64) != 8 || len(pv["items"].([]any)) != 5 || pv["days"].(float64) != 30 {
		t.Fatalf("preview %v", pv)
	}
	b.must(400, "POST", "/api/v1/rules/preview", map[string]any{"field": "title", "words": []string{}, "action": "read"})
	if got := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any); len(got) != 2 {
		t.Fatalf("a preview keeps nothing: %v", got)
	}
	// A changed rule acts on unread articles at once, and keeps its hits.
	id := rules[1].(map[string]any)["id"].(string)
	ch := b.must(200, "PATCH", "/api/v1/rules/"+id, map[string]any{"field": "title", "words": []string{"SQLite"}, "action": "save"})
	if ch["applied"].(float64) != 1 || ch["rule"].(map[string]any)["hits"].(float64) < 1 {
		t.Fatalf("changed %v", ch)
	}
	b.must(404, "PATCH", "/api/v1/rules/nope", map[string]any{"field": "title", "words": []string{"x"}, "action": "read"})
	b.must(204, "DELETE", "/api/v1/rules/"+rules[0].(map[string]any)["id"].(string), nil)
	b.must(404, "DELETE", "/api/v1/rules/"+rules[0].(map[string]any)["id"].(string), nil)
	b.must(204, "POST", "/api/v1/suggestions/dismiss", map[string]string{"key": "x|y"})

	// A label on an article never opened or marked is listed with it.
	second := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/other"})["source"].(map[string]any)
	fresh := b.must(200, "GET", "/api/v1/items?source="+second["id"].(string), nil)["items"].([]any)[0].(map[string]any)
	b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%v/labels/Weekend", fresh["id"]), nil)
	got := b.must(200, "GET", "/api/v1/items?label=Weekend", nil)["items"].([]any)
	if len(got) != 1 || len(got[0].(map[string]any)["labels"].([]any)) != 1 {
		t.Fatalf("labels of an untouched article: %v", got)
	}

	// Someone else sees none of it.
	other := &browser{t: t, s: s}
	link := b.must(201, "POST", "/api/v1/invites", nil)["link"].(string)
	other.must(200, "POST", "/api/v1/join", map[string]string{"invite": link[strings.LastIndex(link, "/")+1:], "email": "b@example.com", "name": "B", "password": "a long password"})
	if r := other.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any); len(r) != 0 {
		t.Fatalf("rules leak %v", r)
	}
	other.must(404, "PUT", "/api/v1/items/"+sqlite+"/labels/Mine", nil)
	if found := other.must(200, "GET", "/api/v1/items?show=all&q=sqlite", nil)["items"].([]any); len(found) != 0 {
		t.Fatalf("search leak %v", found)
	}
}
