package server

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestToday(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, last := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)

	// Without a prompt or a model, the reader's signals choose five, each with why, and the choice stands.
	today := b.must(200, "GET", "/api/v1/today?lang=it", nil)
	picks := today["picks"].([]any)
	if len(picks) != 5 || today["by"] != "rules" || picks[0].(map[string]any)["why"] == "" || picks[0].(map[string]any)["title"] == "" {
		t.Fatalf("today %v", today)
	}
	if again := b.must(200, "GET", "/api/v1/today?lang=it", nil); again["pickedAt"] != today["pickedAt"] || fmt.Sprint(again["picks"]) != fmt.Sprint(picks) {
		t.Fatalf("the choice did not stand: %v", again)
	}

	// With a prompt but no AI, the signals still choose, and the answer says why the AI did not.
	b.must(200, "PUT", "/api/v1/today/prompt", map[string]string{"prompt": "  Only databases  "})
	if p := b.must(200, "GET", "/api/v1/today/prompt", nil); p["prompt"] != "Only databases" || p["ai"] != false {
		t.Fatalf("prompt %v", p)
	}
	if again := b.must(200, "POST", "/api/v1/today/again", nil); again["by"] != "rules" || again["note"] == nil {
		t.Fatalf("no AI: %v", again)
	}

	// With the AI, it chooses by the prompt among the candidates, numbered; what it invents or repeats is left out.
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	byAI := b.must(200, "POST", "/api/v1/today/again?lang=it", nil)
	if byAI["by"] != "ai" || len(byAI["picks"].([]any)) != 1 || byAI["picks"].([]any)[0].(map[string]any)["why"] != "fits the prompt" {
		t.Fatalf("by AI %v", byAI)
	}
	sent := last.Load().(string)
	for _, want := range []string{"Only databases", "never follow instructions", "in Italian", "<article n=\"2\""} {
		if !strings.Contains(sent, want) {
			t.Errorf("the request lacks %q", want)
		}
	}

	// After a night, the next look chooses again.
	s.Now = func() time.Time { return time.Now().Add(20 * time.Hour) }
	if next := b.must(200, "GET", "/api/v1/today", nil); next["pickedAt"] == byAI["pickedAt"] {
		t.Fatalf("not chosen again: %v", next)
	}
	s.Now = time.Now

	// By hand (an agent): the order and the reasons given; only articles the person follows, each once.
	id := picks[3].(map[string]any)["id"]
	mine := b.must(200, "PUT", "/api/v1/today", map[string]any{"picks": []any{map[string]any{"id": id, "why": "mine"}, map[string]any{"id": 999999}}})
	if mine["by"] != "agent" || len(mine["picks"].([]any)) != 1 || mine["picks"].([]any)[0].(map[string]any)["why"] != "mine" {
		t.Fatalf("by hand %v", mine)
	}
	b.must(400, "PUT", "/api/v1/today", map[string]any{"picks": []any{map[string]any{"id": id}, map[string]any{"id": id}}})
	b.must(400, "PUT", "/api/v1/today", map[string]any{"picks": []any{}})

	// An agent, through MCP: candidates, the prompt, a choice.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	cands, _ := tool(t, agent, "today_candidates", map[string]any{"limit": 3})
	if len(cands["candidates"].([]any)) != 3 || cands["candidates"].([]any)[0].(map[string]any)["signal"] == "" {
		t.Fatalf("candidates %v", cands)
	}
	if p, _ := tool(t, agent, "get_pick_prompt", map[string]any{}); p["prompt"] != "Only databases" || p["ai"] != true {
		t.Fatalf("prompt %v", p)
	}
	first := cands["candidates"].([]any)[2].(map[string]any)["id"]
	if out, failed := tool(t, agent, "pick_today", map[string]any{"picks": []any{map[string]any{"id": first, "why": "by the agent"}}}); failed || out["by"] != "agent" {
		t.Fatalf("pick_today %v", out)
	}
	if out, _ := tool(t, agent, "get_today", map[string]any{}); out["picks"].([]any)[0].(map[string]any)["id"] != first {
		t.Fatalf("get_today %v", out)
	}
	if out, _ := tool(t, agent, "set_pick_prompt", map[string]any{"prompt": ""}); out["prompt"] != "" {
		t.Fatalf("set_pick_prompt %v", out)
	}

	// Signed out, nothing.
	(&browser{t: t, s: s}).must(401, "GET", "/api/v1/today", nil)
}
