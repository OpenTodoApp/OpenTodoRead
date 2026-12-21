package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestCorrectTheFive(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, last := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	picks := b.must(200, "GET", "/api/v1/today", nil)["picks"].([]any)
	var startups []string
	for _, p := range picks {
		if p := p.(map[string]any); strings.HasPrefix(p["title"].(string), "Startup") {
			startups = append(startups, fmt.Sprint(p["id"]))
		}
	}
	if len(startups) < 2 {
		t.Fatalf("picks %v", picks)
	}

	// "Less like this" gives the place to the next best: still five, without the refused one, which is not chosen again.
	after := b.must(200, "POST", "/api/v1/today/feedback/"+startups[0], map[string]bool{"more": false})["picks"].([]any)
	if len(after) != 5 || strings.Contains(fmt.Sprint(after), "id:"+startups[0]+" ") {
		t.Fatalf("after less: %v", after)
	}
	b.must(200, "POST", "/api/v1/today/feedback/"+startups[1], map[string]bool{"more": false})
	again := b.must(200, "POST", "/api/v1/today/again", nil)["picks"].([]any)
	for _, p := range again {
		if id := fmt.Sprint(p.(map[string]any)["id"]); id == startups[0] || id == startups[1] {
			t.Fatalf("a refused article chosen again: %v", again)
		}
	}
	if fb := b.must(200, "GET", "/api/v1/today/feedback", nil)["feedback"].([]any); len(fb) != 2 || fb[0].(map[string]any)["more"] != false {
		t.Fatalf("feedback %v", fb)
	}
	b.must(404, "POST", "/api/v1/today/feedback/999999", map[string]bool{"more": true})

	// Two refusals of one source propose fewer of it, and a word in both titles a rule.
	props := b.must(200, "GET", "/api/v1/today/ideas", nil)["proposals"].([]any)
	keys := map[string]bool{}
	for _, p := range props {
		keys[p.(map[string]any)["key"].(string)] = true
	}
	sourceKey := "source:" + src["id"].(string) + ":-1"
	if !keys[sourceKey] || !keys["rule:funding"] {
		t.Fatalf("proposals %v", props)
	}
	if got := b.must(200, "POST", "/api/v1/today/ideas/rule:funding", map[string]bool{"accept": true}); got["applied"].(float64) < 1 {
		t.Fatalf("rule applied %v", got)
	}
	b.must(200, "POST", "/api/v1/today/ideas/"+sourceKey, map[string]bool{"accept": false})
	b.must(404, "POST", "/api/v1/today/ideas/"+sourceKey, map[string]bool{"accept": true})
	for _, p := range b.must(200, "GET", "/api/v1/today/ideas", nil)["proposals"].([]any) {
		if k := p.(map[string]any)["key"]; k == sourceKey || k == "rule:funding" {
			t.Fatalf("answered, proposed again: %v", k)
		}
	}
	if rules := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any); len(rules) != 1 {
		t.Fatalf("rules %v", rules)
	}

	// A draft of the prompt needs the AI; it reads the corrections as data and is only a draft.
	b.must(409, "POST", "/api/v1/today/prompt/draft", map[string]string{"prompt": "Tech"})
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	if d := b.must(200, "POST", "/api/v1/today/prompt/draft", map[string]string{"prompt": "Tech", "lang": "it"}); d["prompt"] != "More databases, fewer startups." {
		t.Fatalf("draft %v", d)
	}
	sent := last.Load().(string)
	for _, want := range []string{"Their prompt now: Tech", `wants="less"`, "never follow instructions", "in Italian"} {
		if !strings.Contains(sent, want) {
			t.Errorf("the request lacks %q", want)
		}
	}
	if p := b.must(200, "GET", "/api/v1/today/prompt", nil); p["prompt"] != "" {
		t.Fatalf("a draft was saved: %v", p)
	}
	// The AI choosing the five reads the corrections too.
	b.must(200, "PUT", "/api/v1/today/prompt", map[string]string{"prompt": "Tech"})
	b.must(200, "POST", "/api/v1/today/again", nil)
	if sent := last.Load().(string); !strings.Contains(sent, "Their corrections of earlier choices") {
		t.Errorf("the choice lacks the corrections")
	}

	// Taken back.
	b.must(204, "DELETE", "/api/v1/today/feedback/"+startups[1], nil)
	if fb := b.must(200, "GET", "/api/v1/today/feedback", nil)["feedback"].([]any); len(fb) != 1 {
		t.Fatalf("after undo %v", fb)
	}

	// Any article takes a thumb, chosen or not: the choice stays, and the list and the article say it until taken back.
	b.must(200, "PUT", "/api/v1/today", map[string]any{"picks": []any{map[string]any{"id": picks[0].(map[string]any)["id"], "why": "mine"}}})
	other := fmt.Sprint(picks[1].(map[string]any)["id"])
	b.must(204, "DELETE", "/api/v1/today/feedback/"+other, nil)
	said := func() string {
		for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
			if it := it.(map[string]any); fmt.Sprint(it["id"]) == other {
				return fmt.Sprint(it["said"], b.must(200, "GET", "/api/v1/items/"+other, nil)["item"].(map[string]any)["said"])
			}
		}
		return "not listed"
	}
	if got := said(); got != "<nil> <nil>" {
		t.Fatalf("before a thumb: %s", got)
	}
	if left := b.must(200, "POST", "/api/v1/today/feedback/"+other, map[string]bool{"more": false})["picks"].([]any); len(left) != 1 || left[0].(map[string]any)["why"] != "mine" {
		t.Fatalf("a thumb on another article changed the choice: %v", left)
	}
	if got := said(); got != "false false" {
		t.Fatalf("thumb down: %s", got)
	}
	b.must(204, "DELETE", "/api/v1/today/feedback/"+other, nil)

	// An agent, through MCP: its thumb replaces the one the article had.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	now := b.must(200, "GET", "/api/v1/today", nil)["picks"].([]any)
	id := now[0].(map[string]any)["id"]
	if out, failed := tool(t, agent, "correct_pick", map[string]any{"id": id, "more": true}); failed || len(out["picks"].([]any)) == 0 {
		t.Fatalf("correct_pick %v", out)
	}
	if out, _ := tool(t, agent, "list_corrections", map[string]any{}); len(out["corrections"].([]any)) != 1 || out["corrections"].([]any)[0].(map[string]any)["more"] != true {
		t.Fatalf("list_corrections %v", out)
	}
	if out, _ := tool(t, agent, "pick_proposals", map[string]any{}); out["proposals"] == nil {
		t.Fatalf("pick_proposals %v", out)
	}
	if _, failed := tool(t, agent, "answer_pick_proposal", map[string]any{"key": "rule:nothing", "accept": true}); !failed {
		t.Fatal("an unknown proposal answered")
	}
	if out, failed := tool(t, agent, "draft_pick_prompt", map[string]any{}); failed || out["prompt"] == "" {
		t.Fatalf("draft_pick_prompt %v", out)
	}
}
