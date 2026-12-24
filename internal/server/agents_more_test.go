package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Every rule, the questions and the summaries are also for agents (pixari: everything on the API, MCP and the CLI).
func TestAgentsRulesQuestionsAndSummaries(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}

	// Rules: preview, add, list, change, remove.
	preview, failed := tool(t, agent, "preview_rule", map[string]any{"words": []string{"funding"}, "field": "title", "action": "read"})
	if failed || preview["matches"] != 6.0 || len(preview["articles"].([]any)) != 5 {
		t.Fatalf("preview_rule %v", preview)
	}
	added, failed := tool(t, agent, "add_rule", map[string]any{"words": []string{"funding"}, "field": "title", "action": "label", "label": "Money"})
	if failed {
		t.Fatalf("add_rule %v", added)
	}
	id := added["rule"].(map[string]any)["id"].(string)
	if list, failed := tool(t, agent, "list_rules", nil); failed || len(list["rules"].([]any)) != 1 {
		t.Fatalf("list_rules %v", list)
	}
	if changed, failed := tool(t, agent, "change_rule", map[string]any{"id": id, "words": []string{"sqlite"}, "field": "title", "action": "save"}); failed || changed["rule"].(map[string]any)["action"] != "keep" {
		t.Fatalf("change_rule %v", changed)
	}
	if out, failed := tool(t, agent, "change_rule", map[string]any{"id": id, "words": []string{}, "field": "title", "action": "keep"}); !failed {
		t.Fatalf("a rule without words %v", out)
	}
	// Conditions and actions, and a pause.
	when := []map[string]any{{"field": "title", "values": []string{"sqlite"}}, {"field": "kind", "values": []string{"article"}}}
	then := []map[string]any{{"do": "label", "label": "Databases"}, {"do": "later"}}
	if seen, failed := tool(t, agent, "preview_rule", map[string]any{"when": when, "then": then}); failed || seen["matches"] != 1.0 || seen["total"].(float64) < 2 {
		t.Fatalf("preview_rule with conditions %v", seen)
	}
	changed, failed := tool(t, agent, "change_rule", map[string]any{"id": id, "when": when, "then": then})
	if r, _ := changed["rule"].(map[string]any); failed || r["field"] != "" || len(r["when"].([]any)) != 2 || len(r["then"].([]any)) != 2 {
		t.Fatalf("change_rule with conditions %v", changed)
	}
	if out, failed := tool(t, agent, "change_rule", map[string]any{"id": id, "words": []string{"x"}, "field": "title", "action": "read"}); !failed {
		t.Fatalf("the short form forgets conditions %v", out)
	}
	if out, failed := tool(t, agent, "change_rule", map[string]any{"id": id, "paused": true}); failed || out["rule"].(map[string]any)["paused"] != true {
		t.Fatalf("paused %v", out)
	}
	if out, failed := tool(t, agent, "remove_rule", map[string]any{"id": id}); failed || out["removed"] != id {
		t.Fatalf("remove_rule %v", out)
	}
	if out, failed := tool(t, agent, "remove_rule", map[string]any{"id": id}); !failed {
		t.Fatalf("removed twice %v", out)
	}
	if out, failed := tool(t, agent, "rule_suggestions", nil); failed || out["suggestions"] == nil {
		t.Fatalf("rule_suggestions %v", out)
	}
	if out, failed := tool(t, agent, "dismiss_suggestion", map[string]any{"key": "x:y"}); failed || out["dismissed"] != "x:y" {
		t.Fatalf("dismiss_suggestion %v", out)
	}

	// Questions and summaries need an AI.
	if out, failed := tool(t, agent, "ask_articles", map[string]any{"question": "is sqlite enough?"}); !failed || !strings.Contains(out["message"].(string), "No AI") {
		t.Fatalf("ask without an AI %v", out)
	}
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	ask, failed := tool(t, agent, "ask_articles", map[string]any{"question": "is sqlite enough?", "lang": "it"})
	if failed || !strings.Contains(ask["answer"].(string), "[1]") || len(ask["sources"].([]any)) != 1 {
		t.Fatalf("ask_articles %v", ask)
	}
	item := ask["sources"].([]any)[0].(map[string]any)["id"]
	sum, failed := tool(t, agent, "summarize_article", map[string]any{"id": json.Number(fmt.Sprint(item))})
	if failed || !strings.Contains(sum["summary"].(string), "\n- **One file.**") {
		t.Fatalf("summarize_article %v", sum)
	}
	if out, failed := tool(t, agent, "summarize_article", map[string]any{"id": 999999}); !failed {
		t.Fatalf("summary of nothing %v", out)
	}
}
