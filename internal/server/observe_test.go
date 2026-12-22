package server

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
)

const metricsToken = "0123456789abcdef0123"

func TestMetrics(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.MetricsToken = metricsToken
	s = New(s.Config)
	s.observeSelf()
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/metrics", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(200, "GET", "/api/v1/items?show=all&q=secretword", nil)
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "cli"})["secret"].(string)
	tool(t, &browser{t: t, s: s, token: secret}, "list_sources", nil)

	get := func(token string) (int, string) {
		w, _ := (&browser{t: t, s: s, token: token}).call("GET", "/metrics", nil)
		return w.Code, w.Body.String()
	}
	if code, _ := get("0123456789abcdef0124"); code != 401 {
		t.Errorf("a wrong token: %d", code)
	}
	if code, _ := get(secret); code != 200 {
		t.Errorf("the owner's token: %d", code)
	}
	code, page := get(metricsToken)
	if code != 200 {
		t.Fatalf("the metrics token: %d", code)
	}
	for _, want := range []string{
		`otr_http_request_duration_seconds_count{route="GET /api/v1/items",status="200"} 1`,
		`otr_mcp_calls_total{tool="list_sources",result="ok"} 1`,
		"otr_database_up 1", `otr_sources{state="failing"} 0`, `otr_info{version="test"} 1`, `otr_vector_index_bytes{index="articles"} 0`,
	} {
		if !strings.Contains(page, want+"\n") {
			t.Errorf("no %s in\n%s", want, page)
		}
	}
	for _, private := range []string{"secretword", "a@example.com", secret, metricsToken} {
		if strings.Contains(page, private) {
			t.Errorf("%q is in the metrics", private)
		}
	}
	// The metrics token opens nothing else.
	(&browser{t: t, s: s, token: metricsToken}).must(401, "GET", "/api/v1/health", nil)
	(&browser{t: t, s: s, token: metricsToken}).must(401, "GET", "/api/v1/sources", nil)
}

func TestReadyAndHealth(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Now()
	s.Now = func() time.Time { return now }
	s.Observe = observe.New(s.Now, nil)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/health", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	if r := b.must(200, "GET", "/readyz", nil); r["ok"] != true {
		t.Fatalf("ready: %v", r)
	}
	s.observeSelf()
	s.Observe.Expect("fetch", 30*time.Second)
	h := b.must(200, "GET", "/api/v1/health", nil)
	if h["ready"] != true || len(h["jobs"].([]any)) != 10 || h["database"].(map[string]any)["bytes"].(float64) <= 0 || h["requests"].(map[string]any)["count"].(float64) < 2 {
		t.Fatalf("health: %v", h)
	}
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "cli"})["secret"].(string)
	if out, isErr := tool(t, &browser{t: t, s: s, token: secret}, "server_health", nil); isErr || out["ready"] != true {
		t.Fatalf("server_health: %v", out)
	}
	// A fetcher that stopped: a proxy is told, while the health check, which would restart the container, still passes.
	now = now.Add(time.Hour)
	if r := b.must(503, "GET", "/readyz", nil); r["checks"].(map[string]any)["fetcher"] != "late" {
		t.Fatalf("late: %v", r)
	}
	b.must(200, "GET", "/healthz", nil)
	if h := b.must(200, "GET", "/api/v1/health", nil); h["ready"] != false {
		t.Fatalf("health when late: %v", h)
	}
}

func TestTheRequestLog(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	var out strings.Builder
	s.Log = slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug}))
	s.Observe.Tracer = &observe.Tracer{Now: time.Now, Client: http.DefaultClient, Log: s.Log}
	if w := do(s, "GET", "/api/v1/sources?q=secretword", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
	line := out.String()
	if !strings.Contains(line, `level=DEBUG msg=request route="GET /api/v1/sources" status=401`) || !strings.Contains(line, " trace=") || strings.Contains(line, "secretword") {
		t.Fatalf("log: %s", line)
	}
	// A failure is in the log whatever the level.
	out.Reset()
	s.Log = slog.New(slog.NewTextHandler(&out, nil))
	do(s, "GET", "/api/v1/sources", "")
	if out.Len() != 0 {
		t.Errorf("an ordinary request at info: %s", out.String())
	}
	_ = s.Store.Close()
	do(s, "GET", "/healthz", "")
	if !strings.Contains(out.String(), `level=ERROR msg=request route="GET /healthz" status=503`) {
		t.Errorf("a failure: %s", out.String())
	}
}
