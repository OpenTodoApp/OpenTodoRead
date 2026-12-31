package observe

import (
	"context"
	"sort"
	"sync"
	"time"
)

// Observer is what the parts of the server tell of their work. A nil Observer listens to nothing, so that a part can
// be used without one.
type Observer struct {
	Registry
	// Tracer sends spans to the owner's collector; nil when there is none.
	Tracer *Tracer
	// Started is when the server started.
	Started time.Time

	requests, fetches, jobs, models *Vec
	added, tokens, tools            *Vec

	now   func() time.Time
	mu    sync.Mutex
	known map[string]*Job
}

// Job is what a background job did last.
type Job struct {
	Name string `json:"name"`
	// Every is how often it runs by itself, in seconds.
	Every int `json:"everySeconds"`
	Runs  int `json:"runs"`
	// Failures are the runs in a row that failed, up to now.
	Failures int        `json:"failures"`
	LastRun  *time.Time `json:"lastRun,omitempty"`
	LastTook float64    `json:"lastSeconds"`
	// LastError is why the last run failed; empty when it did not.
	LastError string `json:"lastError,omitempty"`
	Running   bool   `json:"running,omitempty"`
}

// New makes an observer; t may be nil.
func New(now func() time.Time, t *Tracer) *Observer {
	o := &Observer{Tracer: t, Started: now(), now: now, known: map[string]*Job{}}
	o.requests = o.Seconds("otr_http_request_duration_seconds", "Requests answered, by route and status.", "route", "status")
	o.tools = o.Counter("otr_mcp_calls_total", "Tools called by agents over MCP, by tool and result.", "tool", "result")
	o.fetches = o.Seconds("otr_fetch_duration_seconds", "Sources asked for what is new, by result: ok, not_modified or error.", "result")
	o.added = o.Counter("otr_articles_added_total", "New articles kept from sources.")
	o.jobs = o.Seconds("otr_job_duration_seconds", "Runs of the background jobs, by job and result: ok or error.", "job", "result")
	o.models = o.Seconds("otr_ai_request_duration_seconds", "Requests to the AI model the owner configured, by task and result: ok or error.", "task", "result")
	o.tokens = o.Counter("otr_ai_tokens_total", "Tokens the AI model counted, by task and direction: in or out.", "task", "direction")
	return o
}

// Trace begins a span when the owner collects traces; without a collector it does nothing.
func (o *Observer) Trace(ctx context.Context, name string, kind Kind) (context.Context, *Span) {
	if o == nil {
		return ctx, nil
	}
	return o.Tracer.Start(ctx, name, kind)
}

func result(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

// Request records an answered request. route is the pattern it matched, never its address, which may name what a
// person reads.
func (o *Observer) Request(route, status string, took time.Duration) {
	if o != nil {
		o.requests.Observe(took, route, status)
	}
}

// Tool records a call of an MCP tool.
func (o *Observer) Tool(name string, err error) {
	if o != nil {
		o.tools.Add(1, name, result(err))
	}
}

// Fetch records one source asked, with its result (ok, not_modified, error).
func (o *Observer) Fetch(result string, took time.Duration) {
	if o != nil {
		o.fetches.Observe(took, result)
	}
}

// Added records new articles.
func (o *Observer) Added(n int) {
	if o != nil {
		o.added.Add(float64(n))
	}
}

// Model records a request to the AI model.
func (o *Observer) Model(task string, in, out int64, took time.Duration, err error) {
	if o == nil {
		return
	}
	o.models.Observe(took, task, result(err))
	o.tokens.Add(float64(in), task, "in")
	o.tokens.Add(float64(out), task, "out")
}

// Expect names a job before its first run, so that one that never runs is seen.
func (o *Observer) Expect(name string, every time.Duration) {
	if o == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.job(name).Every = int(every / time.Second)
}

func (o *Observer) job(name string) *Job {
	j := o.known[name]
	if j == nil {
		j = &Job{Name: name}
		o.known[name] = j
	}
	return j
}

// Run does one run of a background job and records how it went. A run ended by ctx did not fail.
func (o *Observer) Run(ctx context.Context, name string, do func(context.Context) error) error {
	if o == nil {
		return Safely(func() error { return do(ctx) })
	}
	start := o.now()
	o.mu.Lock()
	o.job(name).Running = true
	o.mu.Unlock()
	spanned, span := o.Tracer.Start(ctx, "job "+name, Internal)
	err := Safely(func() error { return do(spanned) })
	took := o.now().Sub(start)
	stopped := err != nil && ctx.Err() != nil
	if !stopped {
		o.jobs.Observe(took, name, result(err))
		span.End(err)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	j := o.job(name)
	j.Running = false
	if stopped {
		return err
	}
	j.Runs++
	j.LastRun, j.LastTook, j.LastError = &start, took.Seconds(), ""
	if err != nil {
		j.Failures++
		j.LastError = err.Error()
	} else {
		j.Failures = 0
	}
	return err
}

// Jobs are the background jobs, by name.
func (o *Observer) Jobs() []Job {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	all := make([]Job, 0, len(o.known))
	for _, j := range o.known {
		all = append(all, *j)
	}
	sort.Slice(all, func(i, k int) bool { return all[i].Name < all[k].Name })
	return all
}

// Late says whether a job has not run for far longer than it should: three times its pace and ten minutes more, for
// a long run. A server that just started is given the same time.
func (o *Observer) Late(name string) bool {
	if o == nil {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	j := o.known[name]
	if j == nil {
		return false
	}
	last := o.Started
	if j.LastRun != nil {
		last = *j.LastRun
	}
	return o.now().Sub(last) > 3*time.Duration(j.Every)*time.Second+10*time.Minute
}

// RequestTotals are the requests answered since the start: how many, how many with a server error, and the time under
// which half and 95% of them were answered.
func (o *Observer) RequestTotals() (count, failed uint64, half, most time.Duration) {
	if o == nil {
		return 0, 0, 0, 0
	}
	count, _ = o.requests.Totals(nil)
	failed, _ = o.requests.Totals(func(v []string) bool { return v[1] >= "500" })
	return count, failed, o.requests.Quantile(0.5, nil), o.requests.Quantile(0.95, nil)
}

// FetchTotals are the fetches since the start, and those that failed.
func (o *Observer) FetchTotals() (count, failed uint64) {
	if o == nil {
		return 0, 0
	}
	count, _ = o.fetches.Totals(nil)
	failed, _ = o.fetches.Totals(func(v []string) bool { return v[0] == "error" })
	return count, failed
}
