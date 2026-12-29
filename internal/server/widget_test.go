package server

import (
	"fmt"
	"testing"
)

func TestTheWidgetAsksForTheFiveWithItsOwnKey(t *testing.T) {
	s, b, _, _ := withApp(t)
	token := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "cli"})["secret"].(string)
	old := b.must(200, "POST", "/api/v1/widget/key", nil)["key"].(string)
	key := b.must(200, "POST", "/api/v1/widget/key", nil)["key"].(string)
	widget := &browser{t: t, s: s, token: key}
	picks := widget.must(200, "GET", "/api/v1/widget/today", nil)["picks"].([]any)
	if len(picks) == 0 {
		t.Fatal("no five")
	}
	first := picks[0].(map[string]any)
	if len(first) != 5 || first["title"] == "" || first["source"] == "" || first["read"] != false {
		t.Fatalf("only what a widget shows: %v", first)
	}
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": []any{first["id"]}})
	if p := widget.must(200, "GET", "/api/v1/widget/today", nil)["picks"].([]any)[0].(map[string]any); p["read"] != true {
		t.Fatalf("read elsewhere: %v", p)
	}

	// The key opens nothing else, and nothing else opens the widget's route.
	for _, path := range []string{"/api/v1/today", "/api/v1/items", "/api/v1/tokens", "/api/v1/mail", fmt.Sprintf("/api/v1/items/%v", first["id"])} {
		widget.must(401, "GET", path, nil)
	}
	widget.must(401, "POST", "/api/v1/widget/key", nil)
	b.must(401, "GET", "/api/v1/widget/today", nil)
	agent := &browser{t: t, s: s, token: token}
	agent.must(401, "GET", "/api/v1/widget/today", nil)
	agent.must(403, "POST", "/api/v1/widget/key", nil)
	(&browser{t: t, s: s, token: old}).must(401, "GET", "/api/v1/widget/today", nil)

	// It ends when the phone says so, and with the sign-in that made it.
	widget.must(204, "DELETE", "/api/v1/widget/key", nil)
	widget.must(401, "GET", "/api/v1/widget/today", nil)
	widget.token = b.must(200, "POST", "/api/v1/widget/key", nil)["key"].(string)
	widget.must(200, "GET", "/api/v1/widget/today", nil)
	b.must(204, "POST", "/api/v1/signout", nil)
	widget.must(401, "GET", "/api/v1/widget/today", nil)
}
