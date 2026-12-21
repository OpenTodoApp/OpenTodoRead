package observe

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Tracer sends spans to an OpenTelemetry collector the owner named, as OTLP over HTTP in JSON
// (https://opentelemetry.io/docs/specs/otlp/). It never slows the server down: spans wait in a bounded queue, and when the
// collector does not answer they are dropped. A nil Tracer does nothing.
type Tracer struct {
	// URL is the collector's address, such as http://collector:4318: /v1/traces is added to it.
	URL string
	// Header is sent with every batch, such as an Authorization the collector wants.
	Header  http.Header
	Client  *http.Client
	Version string
	Log     *slog.Logger
	Now     func() time.Time

	mu      sync.Mutex
	waiting []spanOut
	dropped int
	failing bool
}

const (
	spansMost  = 4096 // waiting spans; more are dropped
	spansBatch = 512
	spansEvery = 5 * time.Second
)

// Kind is what a span is, with OTLP's numbers.
type Kind int

// The kinds Read uses.
const (
	Internal Kind = 1
	Server   Kind = 2
	Client   Kind = 3
)

// Span is one timed piece of work. A nil Span does nothing.
type Span struct {
	t     *Tracer
	mu    sync.Mutex
	ended bool
	out   spanOut
}

type spanOut struct {
	TraceID string  `json:"traceId"`
	SpanID  string  `json:"spanId"`
	Parent  string  `json:"parentSpanId,omitempty"`
	Name    string  `json:"name"`
	Kind    Kind    `json:"kind"`
	Start   string  `json:"startTimeUnixNano"`
	End     string  `json:"endTimeUnixNano"`
	Attrs   []attr  `json:"attributes,omitempty"`
	Status  *status `json:"status,omitempty"`
}

type status struct {
	Code    int    `json:"code"` // 2 is an error
	Message string `json:"message,omitempty"`
}

type attr struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func attribute(key string, value any) attr {
	switch v := value.(type) {
	case int:
		return attr{key, map[string]string{"intValue": strconv.Itoa(v)}}
	case int64:
		return attr{key, map[string]string{"intValue": strconv.FormatInt(v, 10)}}
	default:
		return attr{key, map[string]string{"stringValue": fmt.Sprint(v)}}
	}
}

type spanKey struct{}

func id(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Start begins a span, inside the one ctx carries if any.
func (t *Tracer) Start(ctx context.Context, name string, kind Kind) (context.Context, *Span) {
	if t == nil {
		return ctx, nil
	}
	s := &Span{t: t, out: spanOut{SpanID: id(8), Name: name, Kind: kind, Start: nanos(t.Now())}}
	if up, ok := ctx.Value(spanKey{}).(*Span); ok && up != nil {
		s.out.TraceID, s.out.Parent = up.out.TraceID, up.out.SpanID
	} else {
		s.out.TraceID = id(16)
	}
	return context.WithValue(ctx, spanKey{}, s), s
}

// Continue makes the span part of the trace a proxy in front of the server started (the W3C traceparent header).
// Call it before anything starts inside the span.
func (s *Span) Continue(traceparent string) {
	if s == nil {
		return
	}
	p := strings.Split(traceparent, "-")
	if len(p) != 4 || p[0] != "00" || !hexID(p[1], 32) || !hexID(p[2], 16) {
		return
	}
	s.out.TraceID, s.out.Parent = p[1], p[2]
}

func hexID(s string, n int) bool {
	return len(s) == n && strings.Trim(s, "0123456789abcdef") == "" && strings.Trim(s, "0") != ""
}

func nanos(t time.Time) string { return strconv.FormatInt(t.UnixNano(), 10) }

// Set adds an attribute, by its OpenTelemetry name.
func (s *Span) Set(key string, value any) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.out.Attrs = append(s.out.Attrs, attribute(key, value))
}

// Name renames the span, when what it is becomes known only later.
func (s *Span) Name(name string) {
	if s != nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.out.Name = name
	}
}

// Trace is the id of the span's trace, to write beside a log line; empty without one.
func (s *Span) Trace() string {
	if s == nil {
		return ""
	}
	return s.out.TraceID
}

// End ends the span; err, if any, marks it as failed. The error's text stays out of it, as it may name an address:
// the log has it.
func (s *Span) End(err error) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return
	}
	s.ended = true
	s.out.End = nanos(s.t.Now())
	if err != nil {
		s.out.Status = &status{Code: 2}
	}
	s.t.keep(s.out)
}

func (t *Tracer) keep(s spanOut) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.waiting) >= spansMost {
		t.dropped++
		return
	}
	t.waiting = append(t.waiting, s)
}

// Run sends what waits every few seconds until ctx ends, and then once more.
func (t *Tracer) Run(ctx context.Context) {
	if t == nil {
		return
	}
	tick := time.NewTicker(spansEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			t.flush(last)
			return
		case <-tick.C:
			t.flush(ctx)
		}
	}
}

func (t *Tracer) flush(ctx context.Context) {
	for {
		t.mu.Lock()
		n := min(len(t.waiting), spansBatch)
		batch := append([]spanOut(nil), t.waiting[:n]...)
		t.waiting = t.waiting[n:]
		dropped := t.dropped
		t.dropped = 0
		t.mu.Unlock()
		if n == 0 {
			return
		}
		err := t.send(ctx, batch)
		// Said once when it starts failing and once when it works again, not every five seconds.
		if err != nil && !t.failing {
			t.Log.Warn("traces are not reaching the collector (OTR_OTLP_URL)", "error", err, "lost", n+dropped)
		} else if err == nil && t.failing {
			t.Log.Info("traces reach the collector again")
		}
		t.failing = err != nil
		if err != nil {
			return
		}
	}
}

func (t *Tracer) send(ctx context.Context, spans []spanOut) error {
	body, err := json.Marshal(map[string]any{"resourceSpans": []any{map[string]any{
		"resource":   map[string]any{"attributes": []attr{attribute("service.name", "opentodo-read"), attribute("service.version", t.Version)}},
		"scopeSpans": []any{map[string]any{"scope": map[string]string{"name": "opentodoread"}, "spans": spans}},
	}}})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(t.URL, "/")+"/v1/traces", bytes.NewReader(body))
	if err != nil {
		return err
	}
	for k, v := range t.Header {
		r.Header[k] = v
	}
	r.Header.Set("Content-Type", "application/json")
	resp, err := t.Client.Do(r)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 != 2 {
		return errors.New("the collector answered " + resp.Status)
	}
	return nil
}
