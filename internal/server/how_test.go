package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestFiveExplained(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})

	// Each pick says what the signals said of it, with weights; the next in line waits; what came in the last day.
	today := b.must(200, "GET", "/api/v1/today?lang=it", nil)
	first := today["picks"].([]any)[0].(map[string]any)
	sig := first["signals"].([]any)
	if len(sig) == 0 || sig[0].(map[string]any)["kind"] != "recent" || sig[0].(map[string]any)["text"] != "Appena uscito" || sig[0].(map[string]any)["weight"].(float64) <= 0 {
		t.Fatalf("signals %v", sig)
	}
	next := today["next"].(map[string]any)
	for _, p := range today["picks"].([]any) {
		if p.(map[string]any)["id"] == next["id"] {
			t.Fatalf("the next is already among the five: %v", next)
		}
	}
	if up := today["upcoming"].([]any); len(up) != 2 || up[0].(map[string]any)["id"] != next["id"] || up[0].(map[string]any)["reason"] != "recent" {
		t.Fatalf("upcoming %v", up)
	}

	// Once read, a pick still says why it was chosen.
	path := fmt.Sprintf("/api/v1/items/%v", first["id"])
	b.must(204, "PATCH", path, map[string]bool{"read": true})
	if p := b.must(200, "GET", "/api/v1/today?lang=it", nil)["picks"].([]any)[0].(map[string]any); p["reason"] != "recent" || fmt.Sprint(p["signals"]) != fmt.Sprint(sig) {
		t.Fatalf("read, it no longer explains itself: %v", p)
	}
	// What came in stays the same as the day is read.
	today = b.must(200, "GET", "/api/v1/today", nil)
	b.must(204, "PATCH", path, map[string]bool{"read": false})
	if fresh := today["fresh"].(map[string]any); fresh["articles"] != 7.0 || fresh["sources"] != 1.0 {
		t.Fatalf("fresh %v", fresh)
	}

	// How they are chosen: every signal at its usual weight; turned off, a signal says nothing more.
	how := b.must(200, "GET", "/api/v1/today/how", nil)
	if fmt.Sprint(how["signals"]) != "[map[kind:covered weight:1] map[kind:echo weight:1] map[kind:taste weight:1] map[kind:rule weight:1] map[kind:recent weight:1]]" || len(how["learned"].([]any)) != 0 {
		t.Fatalf("how %v", how)
	}
	b.must(400, "PUT", "/api/v1/today/signals", map[string]float64{"loudness": 1})
	b.must(400, "PUT", "/api/v1/today/signals", map[string]float64{"recent": 3})
	how = b.must(200, "PUT", "/api/v1/today/signals", map[string]float64{"recent": 0, "covered": 1.6})
	if !strings.Contains(fmt.Sprint(how["signals"]), "map[kind:covered weight:1.5]") || !strings.Contains(fmt.Sprint(how["signals"]), "map[kind:recent weight:0]") {
		t.Fatalf("weighed %v", how["signals"])
	}
	again := b.must(200, "POST", "/api/v1/today/again", nil)
	if sig := again["picks"].([]any)[0].(map[string]any)["signals"].([]any); len(sig) != 0 {
		t.Fatalf("recent still counts: %v", sig)
	}

	// A correction shows in what it learned.
	b.must(200, "POST", fmt.Sprintf("/api/v1/today/feedback/%v", first["id"]), map[string]bool{"more": true})
	if l := b.must(200, "GET", "/api/v1/today/how", nil)["learned"].([]any); len(l) != 1 || l[0].(map[string]any)["more"] != 1.0 || l[0].(map[string]any)["effect"] != 0.5 {
		t.Fatalf("learned %v", l)
	}

	// The same through MCP.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "weigh_signals", map[string]any{"signals": map[string]any{"recent": 1}}); failed || !strings.Contains(fmt.Sprint(out["signals"]), "map[kind:recent weight:1]") {
		t.Fatalf("weigh_signals %v", out)
	}
	if out, failed := tool(t, agent, "how_five_are_chosen", nil); failed || len(out["learned"].([]any)) != 1 {
		t.Fatalf("how_five_are_chosen %v", out)
	}
}
