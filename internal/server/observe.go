package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// How the server is doing (OpenSpec: server, "Observability"): a line per request in the log, /metrics for Prometheus,
// /readyz for a proxy, and the same as one answer for a person or an agent at GET /api/v1/health. None of them names an
// article, a search or a person; only the owner's own view names the sources that fail.

// The background jobs, by the name metrics and the health view give them. The fetcher is fetch.Job.
const (
	jobTag       = "tag"
	jobNames     = "names"
	jobCollect   = "collect"
	jobRules     = "rules"
	jobVectors   = "vectors"
	jobMemory    = "memory"
	jobGalaxy    = "galaxy"
	jobWatchers  = "watchers"
	jobWeb       = "web"
	jobOpenTodo  = "opentodo"
	jobServices  = "services"
	jobMail      = "mail"
	jobPages     = "pages"
	jobImported  = "imported"
	jobBackup    = "backup"
	jobSweep     = "sweep"
	jobOriginals = "originals"
	jobStorage   = "storage"

	sweepEvery = 10 * time.Minute
	// slowRequest is when an answer is worth a line in the log whatever its level.
	slowRequest = 2 * time.Second
	// troubledMost is how many failing sources the health view names.
	troubledMost = 10
)

func (s *Server) observeRoutes() {
	s.handle("GET /readyz", public("a proxy or an uptime check asks whether to send people here: yes or no, and which part is not"), s.ready)
	s.handle("GET /metrics", signedIn.demoDenied().orSecret(s.MetricsToken), s.metrics)
	s.handle("GET /api/v1/health", signedIn.demoDenied(), s.serverHealth)
}

// observeSelf adds the server's own measures to the metrics, and names the jobs it runs before their first run, so that
// one that never runs is seen as late. A visitor's sandbox on the demo does neither: its requests count with the rest.
func (s *Server) observeSelf() {
	s.Observe.Gauges(s.gauges)
	for name, every := range map[string]time.Duration{jobTag: tagEvery, jobNames: namesEvery, jobCollect: tagEvery, jobRules: tagEvery, jobVectors: vecEvery, jobMemory: vecEvery,
		jobWatchers: tellPass, jobOpenTodo: otdEvery, jobServices: servicesEvery, jobMail: mailEvery, jobSweep: sweepEvery} {
		s.Observe.Expect(name, every)
	}
	if !s.Demo {
		s.Observe.Expect(jobPages, pagesEvery)
		s.Observe.Expect(jobWeb, webTick)
		s.Observe.Expect(jobImported, waitingEvery)
		s.Observe.Expect(jobOriginals, originalsEvery)
		if s.Storage {
			s.Observe.Expect(jobStorage, sendEvery)
		}
	}
	if s.Backups != nil && !s.Demo {
		s.Observe.Expect(jobBackup, backupLook)
	}
}

// sentToken says whether the request carries this bearer token.
func sentToken(r *http.Request, want string) bool {
	got, ok := bearerToken(r)
	a, b := sha256.Sum256([]byte(got)), sha256.Sum256([]byte(want))
	return ok && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

// watched remembers what was answered.
type watched struct {
	http.ResponseWriter
	status int
	bytes  int64
	now    func() time.Time
	began  time.Time // when the answer started
}

func (w *watched) WriteHeader(status int) {
	if w.status == 0 {
		w.status, w.began = status, w.now()
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *watched) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status, w.began = http.StatusOK, w.now()
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

// Unwrap lets http.ResponseController reach the connection.
func (w *watched) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// watch times a request. done, called once it is answered, counts it, ends its span and writes its line in the log:
// at debug, or whatever the level when it was slow or failed. The line has the route it matched, never its address or
// its query, which may say what a person reads or searches.
func (s *Server) watch(w http.ResponseWriter, r *http.Request) (_ http.ResponseWriter, _ *http.Request, done func()) {
	start := s.Now()
	out := &watched{ResponseWriter: w, now: s.Now}
	var span *observe.Span
	switch r.URL.Path {
	case "/healthz", "/readyz", "/metrics": // asked every few seconds by a machine: not worth a trace
	default:
		var ctx context.Context
		if ctx, span = s.Observe.Trace(r.Context(), r.Method, observe.Server); span != nil {
			span.Continue(r.Header.Get("Traceparent"))
			r = r.WithContext(ctx)
		}
	}
	return out, r, func() {
		took := s.Now().Sub(start)
		route := r.Pattern
		if route == "" {
			route = "none" // refused before it reached a route
		}
		if out.status == 0 { // the reader left before an answer
			out.status = 499
		}
		if route == audioRoute && !out.began.IsZero() { // sound is answered for as long as it is listened to
			took = out.began.Sub(start)
		}
		s.Observe.Request(route, strconv.Itoa(out.status), took)
		span.Name(route)
		span.Set("http.request.method", r.Method)
		span.Set("http.route", route)
		span.Set("http.response.status_code", out.status)
		var failed error
		if out.status >= 500 {
			failed = errInternal
		}
		span.End(failed)
		level := slog.LevelDebug
		if took >= slowRequest && out.status != http.StatusAccepted { // 202 waited on purpose (patient.go)
			level = slog.LevelWarn
		}
		if out.status >= 500 {
			level = slog.LevelError
		}
		attrs := []slog.Attr{slog.String("route", route), slog.Int("status", out.status),
			slog.Float64("ms", float64(took.Microseconds())/1000), slog.Int64("bytes", out.bytes)}
		if t := span.Trace(); t != "" {
			attrs = append(attrs, slog.String("trace", t))
		}
		s.Log.LogAttrs(r.Context(), level, "request", attrs...)
	}
}

// checks says which parts the server cannot do without are working: "ok", or in a word what is wrong.
func (s *Server) checks(ctx context.Context) (map[string]string, bool) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	c := map[string]string{"database": "ok", "fetcher": "ok"}
	ok := true
	if err := s.Store.Ping(ctx); err != nil {
		s.Log.Error("not ready", "error", err)
		c["database"], ok = "down", false
	}
	if s.Observe.Late(fetch.Job) {
		c["fetcher"], ok = "late", false
	}
	return c, ok
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	c, ok := s.checks(r.Context())
	status := http.StatusOK
	if !ok {
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Cache-Control", "no-store")
	s.answer(w, status, map[string]any{"ok": ok, "checks": c})
	return nil
}

func (s *Server) metrics(w http.ResponseWriter, _ *http.Request, _ *visitor) error {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	return s.Observe.Write(w)
}

// gauges writes what is measured at each reading of /metrics.
func (s *Server) gauges(p *observe.Page) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	now := s.Now()
	p.Gauge("otr_info", "The version that runs.", 1, "version", s.Version)
	p.Gauge("process_start_time_seconds", "When the server started, in seconds since 1970.", float64(s.Observe.Started.Unix()))
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	if rss := residentMemory(); rss > 0 {
		p.Gauge("process_resident_memory_bytes", "Memory the server uses.", float64(rss))
	}
	p.Gauge("go_memstats_heap_alloc_bytes", "Memory in use by live objects.", float64(mem.HeapAlloc))
	p.Gauge("go_goroutines", "Goroutines running.", float64(runtime.NumGoroutine()))

	m, err := s.Store.Measure(ctx, now)
	up := 1.0
	if err != nil {
		up = 0
		s.Log.Error("measuring the database", "error", err)
	}
	p.Gauge("otr_database_up", "1 when the database answers.", up)
	if err == nil {
		const size = "The database's files: the database, its write-ahead log, and the part of the database that is free to use again."
		p.Gauge("otr_database_bytes", size, float64(m.Bytes), "part", "database")
		p.Gauge("otr_database_bytes", size, float64(m.WALBytes), "part", "wal")
		p.Gauge("otr_database_bytes", size, float64(m.FreeBytes), "part", "free")
		p.Gauge("otr_articles", "Articles in the database.", float64(m.Articles))
		p.Gauge("otr_kept", "Articles kept for good in the memory.", float64(m.Kept))
		const waits = "Times something waited for a database connection, by pool."
		p.Total("otr_database_waits_total", waits, float64(m.Writer.Count), "pool", "writer")
		p.Total("otr_database_waits_total", waits, float64(m.Reader.Count), "pool", "reader")
		const waited = "Time spent waiting for a database connection, by pool."
		p.Total("otr_database_wait_seconds_total", waited, m.Writer.Took.Seconds(), "pool", "writer")
		p.Total("otr_database_wait_seconds_total", waited, m.Reader.Took.Seconds(), "pool", "reader")
		const sources = "Sources followed, by whether their last fetch worked."
		p.Gauge("otr_sources", sources, float64(m.Sources-m.Failing), "state", "ok")
		p.Gauge("otr_sources", sources, float64(m.Failing), "state", "failing")
		p.Gauge("otr_sources_due", "Sources whose time to be fetched has come: the fetcher's queue.", float64(m.Due))
		p.Gauge("otr_fetch_lag_seconds", "How long the source that waits most has been due.", m.Lag.Seconds())
	}
	if free, ok := diskFree(s.Store.Dir()); ok {
		p.Gauge("otr_disk_free_bytes", "Space left where the data folder is.", float64(free))
	}
	for _, v := range s.vectorStats() {
		p.Gauge("otr_vectors", "Vectors held in memory to search by meaning, by index.", float64(v.Vectors), "index", v.Index)
	}
	for _, v := range s.vectorStats() {
		p.Gauge("otr_vector_index_bytes", "Memory those vectors take, by index.", float64(v.Bytes), "index", v.Index)
	}
	jobs := s.Observe.Jobs()
	for _, j := range jobs {
		if j.LastRun != nil {
			p.Gauge("otr_job_last_run_seconds", "When a background job last ran, in seconds since 1970.", float64(j.LastRun.Unix()), "job", j.Name)
		}
	}
	for _, j := range jobs {
		p.Gauge("otr_job_failures", "How many runs in a row of a background job failed, up to now.", float64(j.Failures), "job", j.Name)
	}
}

// indexStats is one of the indexes in memory that search by meaning.
type indexStats struct {
	Index string `json:"index"`
	Model string `json:"model"`
	// Items are the articles, or the kept things, in it; Vectors are those and their passages.
	Items   int   `json:"items"`
	Vectors int   `json:"vectors"`
	Bytes   int64 `json:"bytes"`
}

func (s *Server) vectorStats() []indexStats {
	of := func(name, model string, index vindex.Index) indexStats {
		st := indexStats{Index: name, Model: model}
		if m, ok := index.(*vindex.Memory); ok {
			got := m.Stats()
			st.Items, st.Vectors, st.Bytes = got.IDs, got.Vectors, got.Bytes
		} else if index != nil {
			st.Items = index.Len()
		}
		return st
	}
	s.vecs.mu.RLock()
	articles := of("articles", s.vecs.model, s.vecs.index)
	s.vecs.mu.RUnlock()
	s.kept.mu.RLock()
	kept := of("memory", s.kept.model, s.kept.index)
	s.kept.mu.RUnlock()
	return []indexStats{articles, kept}
}

// residentMemory is the memory the process uses, where the system says it (Linux); 0 elsewhere.
func residentMemory() int64 {
	raw, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(raw))
	if len(f) < 2 {
		return 0
	}
	pages, _ := strconv.ParseInt(f[1], 10, 64)
	return pages * int64(os.Getpagesize())
}

// healthView is how the server is doing, for its owner.
type healthView struct {
	Version       string            `json:"version"`
	StartedAt     time.Time         `json:"startedAt"`
	UptimeSeconds int64             `json:"uptimeSeconds"`
	Ready         bool              `json:"ready"`
	Checks        map[string]string `json:"checks"`
	// Requests are those answered since the start.
	Requests struct {
		Count    uint64  `json:"count"`
		Failed   uint64  `json:"failed"`
		MedianMS float64 `json:"medianMs"`
		P95MS    float64 `json:"p95Ms"`
	} `json:"requests"`
	Database struct {
		Bytes     int64 `json:"bytes"`
		WALBytes  int64 `json:"walBytes"`
		FreeBytes int64 `json:"freeBytes"`
		Schema    int   `json:"schema"`
		Articles  int   `json:"articles"`
		Kept      int   `json:"kept"`
		// WaitMS is how long requests and jobs waited for a connection since the start.
		WaitMS float64 `json:"waitMs"`
	} `json:"database"`
	DiskFreeBytes *uint64 `json:"diskFreeBytes"`
	Sources       struct {
		All     int `json:"all"`
		Failing int `json:"failing"`
		Due     int `json:"due"`
		// LagSeconds is how long the source that waits most has been due.
		LagSeconds int64 `json:"lagSeconds"`
		// Fetches and Failed are since the start.
		Fetches uint64 `json:"fetches"`
		Failed  uint64 `json:"failed"`
		// Troubled are the sources that have been failing longest, at most 10.
		Troubled []store.Troubled `json:"troubled"`
	} `json:"sources"`
	Search      []indexStats  `json:"search"`
	Jobs        []observe.Job `json:"jobs"`
	MemoryBytes int64         `json:"memoryBytes"`
	// Tracing says that traces go to a collector.
	Tracing bool `json:"tracing"`
}

func (s *Server) healthOf(ctx context.Context) (*healthView, error) {
	now := s.Now()
	m, err := s.Store.Measure(ctx, now)
	if err != nil {
		return nil, err
	}
	h := &healthView{Version: s.Version, StartedAt: s.Observe.Started, UptimeSeconds: int64(now.Sub(s.Observe.Started) / time.Second),
		Search: s.vectorStats(), Jobs: s.Observe.Jobs(), MemoryBytes: residentMemory(), Tracing: s.Observe.Tracer != nil}
	h.Checks, h.Ready = s.checks(ctx)
	var half, most time.Duration
	h.Requests.Count, h.Requests.Failed, half, most = s.Observe.RequestTotals()
	h.Requests.MedianMS, h.Requests.P95MS = ms(half), ms(most)
	h.Database.Bytes, h.Database.WALBytes, h.Database.FreeBytes = m.Bytes, m.WALBytes, m.FreeBytes
	h.Database.Schema, h.Database.Articles, h.Database.Kept = store.SchemaVersion(), m.Articles, m.Kept
	h.Database.WaitMS = ms(m.Writer.Took + m.Reader.Took)
	if free, ok := diskFree(s.Store.Dir()); ok {
		h.DiskFreeBytes = &free
	}
	h.Sources.All, h.Sources.Failing, h.Sources.Due, h.Sources.LagSeconds = m.Sources, m.Failing, m.Due, int64(m.Lag/time.Second)
	h.Sources.Fetches, h.Sources.Failed = s.Observe.FetchTotals()
	h.Sources.Troubled, err = s.Store.TroubledSources(ctx, troubledMost)
	return h, err
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func (s *Server) serverHealth(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	h, err := s.healthOf(r.Context())
	if errors.Is(err, context.DeadlineExceeded) {
		return errDown
	}
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, h)
	return nil
}
