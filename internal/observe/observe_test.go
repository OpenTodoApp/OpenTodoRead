package observe

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func TestTheTextPrometheusReads(t *testing.T) {
	c := &clock{time.Unix(1_800_000_000, 0)}
	o := New(c.now, nil)
	o.Request("GET /api/v1/items/{id}", "200", 30*time.Millisecond)
	o.Request("GET /api/v1/items/{id}", "200", 70*time.Second)
	o.Model("ask", 1200, 80, time.Second, nil)
	o.Tool(`we"ird`+"\n", errors.New("no"))
	o.Gauges(func(p *Page) {
		p.Gauge("otr_sources", "Sources.", 3, "state", "ok")
		p.Gauge("otr_sources", "Sources.", 1, "state", "failing")
	})
	var b strings.Builder
	if err := o.Write(&b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# TYPE otr_http_request_duration_seconds histogram\n",
		`otr_http_request_duration_seconds_bucket{route="GET /api/v1/items/{id}",status="200",le="0.025"} 0` + "\n",
		`otr_http_request_duration_seconds_bucket{route="GET /api/v1/items/{id}",status="200",le="0.05"} 1` + "\n",
		`otr_http_request_duration_seconds_bucket{route="GET /api/v1/items/{id}",status="200",le="60"} 1` + "\n",
		`otr_http_request_duration_seconds_bucket{route="GET /api/v1/items/{id}",status="200",le="+Inf"} 2` + "\n",
		`otr_http_request_duration_seconds_count{route="GET /api/v1/items/{id}",status="200"} 2` + "\n",
		`otr_ai_tokens_total{task="ask",direction="in"} 1200` + "\n",
		`otr_mcp_calls_total{tool="we\"ird\n",result="error"} 1` + "\n",
		`otr_sources{state="ok"} 3` + "\n" + `otr_sources{state="failing"} 1` + "\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in\n%s", want, b.String())
		}
	}
	if n := strings.Count(b.String(), "# TYPE otr_sources "); n != 1 {
		t.Errorf("the type of otr_sources is said %d times", n)
	}
}

func TestQuantiles(t *testing.T) {
	var r Registry
	v := r.Seconds("x_seconds", "x")
	if v.Quantile(0.5, nil) != 0 {
		t.Error("a quantile of nothing")
	}
	for range 95 {
		v.Observe(8 * time.Millisecond)
	}
	for range 5 {
		v.Observe(3 * time.Second)
	}
	if q := v.Quantile(0.5, nil); q < 5*time.Millisecond || q > 10*time.Millisecond {
		t.Errorf("half: %v", q)
	}
	if q := v.Quantile(0.99, nil); q < 2500*time.Millisecond || q > 5*time.Second {
		t.Errorf("99%%: %v", q)
	}
}

func TestJobs(t *testing.T) {
	c := &clock{time.Unix(1_800_000_000, 0)}
	o := New(c.now, nil)
	o.Expect("fetch", 30*time.Second)
	fail := errors.New("no route")
	for _, err := range []error{nil, fail, fail} {
		if got := o.Run(t.Context(), "fetch", func(context.Context) error { c.at = c.at.Add(2 * time.Second); return err }); !errors.Is(got, err) {
			t.Fatalf("got %v", got)
		}
	}
	j := o.Jobs()[0]
	if j.Runs != 3 || j.Failures != 2 || j.LastError != "no route" || j.LastTook != 2 || j.Every != 30 || j.Running {
		t.Fatalf("%+v", j)
	}
	// Stopped is not failed.
	ctx, stop := context.WithCancel(t.Context())
	_ = o.Run(ctx, "fetch", func(context.Context) error { stop(); return context.Canceled })
	if j := o.Jobs()[0]; j.Runs != 3 || j.Failures != 2 {
		t.Fatalf("after a stop: %+v", j)
	}
	if o.Late("fetch") {
		t.Error("late just after a run")
	}
	c.at = c.at.Add(12 * time.Minute)
	if !o.Late("fetch") {
		t.Error("not late after 12 minutes")
	}
}

func TestNobodyListens(t *testing.T) {
	var o *Observer
	o.Request("a", "200", 1)
	o.Fetch("ok", 1)
	o.Added(1)
	o.Tool("a", nil)
	o.Model("ask", 1, 1, 1, nil)
	o.Expect("a", 1)
	ran := false
	if err := o.Run(t.Context(), "a", func(context.Context) error { ran = true; return nil }); err != nil || !ran {
		t.Fatal("the job did not run")
	}
	var tr *Tracer
	ctx, span := tr.Start(t.Context(), "x", Internal)
	span.Set("a", 1)
	span.Name("y")
	span.Continue("")
	span.End(nil)
	tr.Run(ctx)
}

func TestSpansReachTheCollector(t *testing.T) {
	type got struct {
		path, auth string
		body       struct {
			ResourceSpans []struct {
				ScopeSpans []struct{ Spans []spanOut }
			}
		}
	}
	calls := make(chan got, 1)
	collector := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		g := got{path: r.URL.Path, auth: r.Header.Get("Authorization")}
		if err := json.NewDecoder(r.Body).Decode(&g.body); err != nil {
			t.Error(err)
		}
		calls <- g
	}))
	defer collector.Close()
	tr := &Tracer{URL: collector.URL + "/", Header: http.Header{"Authorization": {"Basic x"}}, Client: collector.Client(),
		Log: slog.New(slog.DiscardHandler), Now: time.Now}
	ctx, request := tr.Start(t.Context(), "GET /x", Server)
	request.Continue("00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	_, inside := tr.Start(ctx, "fetch", Client)
	inside.End(errors.New("https://secret.example/feed failed"))
	request.Set("http.response.status_code", 200)
	request.End(nil)
	request.End(nil)
	tr.flush(t.Context())
	g := <-calls
	if g.path != "/v1/traces" || g.auth != "Basic x" {
		t.Fatalf("%+v", g)
	}
	spans := g.body.ResourceSpans[0].ScopeSpans[0].Spans
	if len(spans) != 2 {
		t.Fatalf("%d spans", len(spans))
	}
	in, req := spans[0], spans[1]
	if req.TraceID != "0af7651916cd43dd8448eb211c80319c" || req.Parent != "b7ad6b7169203331" || in.TraceID != req.TraceID || in.Parent != req.SpanID {
		t.Errorf("not one trace: %+v %+v", in, req)
	}
	if in.Status == nil || in.Status.Code != 2 || in.Status.Message != "" || req.Status != nil {
		t.Errorf("status: %+v %+v", in.Status, req.Status)
	}
}

func TestACollectorThatIsDownIsSaidOnce(t *testing.T) {
	var log strings.Builder
	tr := &Tracer{URL: "http://127.0.0.1:1", Client: http.DefaultClient, Log: slog.New(slog.NewTextHandler(&log, nil)), Now: time.Now}
	for range 3 {
		_, s := tr.Start(t.Context(), "x", Internal)
		s.End(nil)
		tr.flush(t.Context())
	}
	if n := strings.Count(log.String(), "not reaching"); n != 1 {
		t.Errorf("said %d times:\n%s", n, log.String())
	}
	for range spansMost + 10 {
		_, s := tr.Start(t.Context(), "x", Internal)
		s.End(nil)
	}
	if len(tr.waiting) != spansMost || tr.dropped != 10 {
		t.Errorf("%d waiting, %d dropped", len(tr.waiting), tr.dropped)
	}
}
