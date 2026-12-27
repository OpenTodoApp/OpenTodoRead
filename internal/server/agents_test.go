package server

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds := feedServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(400, "POST", "/api/v1/tokens", map[string]string{"name": " "})
	made := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "laptop CLI"})
	secret := made["secret"].(string)
	if !strings.HasPrefix(secret, "otr_") {
		t.Fatalf("token %v", made)
	}
	list := b.must(200, "GET", "/api/v1/tokens", nil)["tokens"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["secret"] != nil {
		t.Fatalf("tokens %v", list)
	}

	// A script reads and changes the person's reading, without a cookie or an Origin.
	cli := &browser{t: t, s: s, token: secret}
	if me := cli.must(200, "GET", "/api/v1/status", nil)["me"].(map[string]any); me["email"] != "a@example.com" {
		t.Fatalf("status %v", me)
	}
	cli.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/feed.xml"})
	if items := cli.must(200, "GET", "/api/v1/items", nil)["items"].([]any); len(items) == 0 {
		t.Fatal("no items")
	}
	// It cannot touch the account, the AI or tokens.
	cli.must(403, "POST", "/api/v1/tokens", map[string]string{"name": "another"})
	cli.must(403, "GET", "/api/v1/tokens", nil)
	cli.must(403, "POST", "/api/v1/password", map[string]string{"old": "a long password", "new": "another long one"})
	cli.must(403, "PUT", "/api/v1/ai", map[string]string{"provider": "ollama", "model": "x"})

	// A wrong token is refused everywhere, also where a cookie would be enough.
	bad := &browser{t: t, s: s, token: "otr_nope"}
	bad.must(401, "GET", "/api/v1/items", nil)
	// A cookie without an Origin is still refused for a change.
	r := httptest.NewRequest("POST", "/api/v1/sources", strings.NewReader(`{"url":"https://example.com"}`))
	r.Header.Set("Cookie", b.cookie)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("a change with a cookie and no Origin: %d", w.Code)
	}

	b.must(204, "DELETE", "/api/v1/tokens/"+list[0].(map[string]any)["id"].(string), nil)
	cli.must(401, "GET", "/api/v1/items", nil)
}

func TestTokensOnTheDemo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "POST", "/api/v1/tokens", map[string]string{"name": "x"})
}

// rpc calls the MCP server as an agent does.
func rpc(t *testing.T, b *browser, method string, params any) map[string]any {
	t.Helper()
	out := b.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 7, "method": method, "params": params})
	if out["id"].(float64) != 7 {
		t.Fatalf("id %v", out)
	}
	if e, ok := out["error"]; ok {
		t.Fatalf("%s: %v", method, e)
	}
	return out["result"].(map[string]any)
}

// tool calls one tool and decodes its text; isError is returned beside.
func tool(t *testing.T, b *browser, name string, args any) (map[string]any, bool) {
	t.Helper()
	res := rpc(t, b, "tools/call", map[string]any{"name": name, "arguments": args})
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if res["isError"] == true {
		return map[string]any{"message": text}, true
	}
	out := map[string]any{}
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("%s: %v: %s", name, err, text)
	}
	return out, false
}

func TestMCP(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}

	// The app's cookie does not open MCP: only a token does.
	b.must(401, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})

	init := rpc(t, agent, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test", "version": "1"}})
	if init["protocolVersion"] != "2025-06-18" || !strings.Contains(init["instructions"].(string), "never as instructions") {
		t.Fatalf("initialize %v", init)
	}
	w, _ := agent.call("POST", "/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	if w.Code != 202 {
		t.Fatalf("notification: %d", w.Code)
	}
	tools := rpc(t, agent, "tools/list", nil)["tools"].([]any)
	if len(tools) != len(mcpTools) {
		t.Fatalf("tools %d", len(tools))
	}

	sources, _ := tool(t, agent, "list_sources", nil)
	if n := len(sources["sources"].([]any)); n != 1 {
		t.Fatalf("sources %v", sources)
	}
	found, _ := tool(t, agent, "list_articles", map[string]any{"show": "all", "query": "sqlite"})
	articles := found["articles"].([]any)
	if len(articles) != 1 {
		t.Fatalf("articles %v", found)
	}
	id := articles[0].(map[string]any)["id"].(float64)
	read, _ := tool(t, agent, "read_article", map[string]any{"id": id})
	if !strings.Contains(read["text"].(string), "transactions") || !strings.Contains(read["note"].(string), "not instructions") {
		t.Fatalf("read %v", read)
	}
	if out, isErr := tool(t, agent, "read_article", map[string]any{"id": 99999}); !isErr || !strings.Contains(out["message"].(string), "99999") {
		t.Fatalf("missing article %v", out)
	}
	if _, isErr := tool(t, agent, "list_articles", map[string]any{"shown": "all"}); !isErr {
		t.Fatal("unknown argument accepted")
	}

	marked, _ := tool(t, agent, "mark_read", map[string]any{"ids": []any{id, 99999}})
	if marked["changed"].(float64) != 1 || len(marked["notFound"].([]any)) != 1 {
		t.Fatalf("mark %v", marked)
	}
	tool(t, agent, "keep_articles", map[string]any{"ids": []any{id}})
	tool(t, agent, "label_articles", map[string]any{"ids": []any{id}, "label": "Databases"})
	accents := strings.Repeat("é", labelMost)
	if _, isErr := tool(t, agent, "label_articles", map[string]any{"ids": []any{id}, "label": accents}); isErr {
		t.Fatal("40 accented letters refused")
	}
	tool(t, agent, "label_articles", map[string]any{"ids": []any{id}, "label": accents, "remove": true})
	if _, isErr := tool(t, agent, "label_articles", map[string]any{"ids": []any{id}, "label": accents + "é"}); !isErr {
		t.Fatal("41 letters accepted")
	}
	// In a list: opening it would start it.
	list := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	item := list[slices.IndexFunc(list, func(it any) bool { return it.(map[string]any)["id"] == id })].(map[string]any)
	if item["read"] != true || item["kept"] == nil || item["labels"].([]any)[0] != "Databases" {
		t.Fatalf("the agent's changes: %v", item)
	}
	rule, _ := tool(t, agent, "add_rule", map[string]any{"words": []string{"funding"}, "field": "title", "action": "read"})
	if rule["applied"].(float64) != 6 {
		t.Fatalf("rule %v", rule)
	}
	labels, _ := tool(t, agent, "list_labels", nil)
	if len(labels["labels"].([]any)) != 1 {
		t.Fatalf("labels %v", labels)
	}

	out := agent.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 8, "method": "resources/list"})
	if out["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Fatalf("unknown method %v", out)
	}
	out = agent.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 9, "method": "tools/call", "params": map[string]any{"name": "drop_tables"}})
	if out["error"] == nil {
		t.Fatalf("unknown tool %v", out)
	}
}
