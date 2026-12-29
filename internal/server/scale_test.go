package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/backup"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/scale"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// TestScale measures Read on a server as large as it promises to hold (package scale), against targets. It runs only
// when OTR_SCALE names a plan (ci or full); OTR_SCALE_OUT is where its table goes, in Markdown. A target missed
// fails the test, unless the miss is known: then the line names the finding of docs/review that tracks it.
//
//	OTR_SCALE=ci OTR_SCALE_OUT=/tmp/scale.md go test ./internal/server -run TestScale -count=1 -timeout 60m -v
func TestScale(t *testing.T) {
	plan, ok := scale.Plans[os.Getenv("OTR_SCALE")]
	if !ok {
		t.Skip("OTR_SCALE=ci or full measures Read at scale")
	}
	ctx := t.Context()
	dir := t.TempDir()
	rep := &scaleReport{plan: plan}
	rep.plan.Name = "plan " + plan.Name
	defer rep.write(t)

	// The database: a year of fetching, through the store's own code.
	st, err := store.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	made, err := scale.Generate(ctx, st, plan, scale.End, func(s string) { t.Log(s) })
	if err != nil {
		t.Fatal(err)
	}
	stored, _ := scale.Stored(ctx, st, scale.End)
	rep.fact("Articles published in the plan", strconv.Itoa(made.Published))
	rep.fact("Articles stored (500 a source, and what was chosen)", strconv.Itoa(stored))
	rep.fact("Kept in memory, with highlights", fmt.Sprintf("%d, %d", made.Kept, made.Marks))
	rep.fact("Made in", made.Took.Round(time.Second).String())

	// Vectors for every stored article, by the built-in model, as the vectorizer makes them after an upgrade.
	s := scaleServer(t, st)
	began := time.Now()
	vectors := 0
	for {
		n, err := s.vectorPass(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if vectors += n; n == 0 {
			break
		}
	}
	took := time.Since(began)
	rep.fact("Vectors made", strconv.Itoa(vectors))
	rep.add("Vectors made a second (built-in model, one core)", float64(vectors)/took.Seconds(), ">=", 50, "/s", "")
	// The search graph, built once and saved as a running server does, so that the start below reads it and what is
	// measured after it does not share the processor with a build.
	began = time.Now()
	s.vecs.mu.RLock()
	index, model := s.vecs.index, s.vecs.model
	s.vecs.mu.RUnlock()
	if m, ok := index.(*vindex.Memory); ok {
		m.Tidy()
		m.Wait()
	}
	s.saveGraph(index, model)
	rep.add("Search graph built (once, then saved)", ms(time.Since(began))/1000, "<=", 300, "s", "")
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	size := dirSize(t, dir)
	rep.add("Database on disk", mb(size), "<=", 3000, "MB", "")
	rep.add("Bytes on disk an article", float64(size)/float64(stored+made.Kept), "<=", 20000, "B", "")

	// Starting: open the database, and have search ready (vectors read back into memory).
	debug.FreeOSMemory() // what making the database took is not the server's
	resetPeak()
	began = time.Now()
	st, err = store.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s = scaleServer(t, st)
	if _, err := s.vectorPass(ctx); err != nil {
		t.Fatal(err)
	}
	rep.add("Start until search is ready", ms(time.Since(began)), "<=", 5000, "ms", "")
	runtime.GC()
	rep.add("Memory after start (RSS)", mb(rss("VmRSS")), "<=", 400, "MB", "")

	// What a person does, through the API: 20 times each, the slowest of the fastest 19 (p95) counts.
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/signin", map[string]string{"email": made.Email, "password": scale.Password})
	first := b.must(200, "GET", "/api/v1/items?show=unread", nil)
	all := b.must(200, "GET", "/api/v1/items?show=all", nil)
	deep := all["next"]
	for range 20 { // 20 pages down: a person scrolling back a long way
		if next, _ := b.must(200, "GET", "/api/v1/items?show=all&before="+deep.(string), nil)["next"].(string); next != "" {
			deep = next
		}
	}
	_ = first
	kept := b.must(200, "GET", "/api/v1/memory", nil)
	_ = kept
	for _, c := range []struct{ what, target, known string }{
		{"List unread, first page", "/api/v1/items?show=unread", ""},
		{"List everything, page 21", "/api/v1/items?show=all&before=" + deep.(string), ""},
		{"List a folder", "/api/v1/items?show=unread&folder=Folder%203", ""},
		{"Sources with unread counts", "/api/v1/sources", ""},
		{"Search a common word", "/api/v1/items?show=all&q=" + url.QueryEscape("market"), ""},
		{"Search a rare word", "/api/v1/items?show=all&q=" + url.QueryEscape("kaloveto"), ""},
		{"Search but not a word", "/api/v1/items?show=all&q=" + url.QueryEscape("market -climate"), ""},
		{"Search an author", "/api/v1/items?show=all&q=" + url.QueryEscape("author:nobody"), ""},
		{"Search a phrase", "/api/v1/items?show=all&q=" + url.QueryEscape("climate election city"), ""},
		{"Memory, first page", "/api/v1/memory", ""},
		{"Memory search", "/api/v1/memory?q=" + url.QueryEscape("science"), ""},
		{"Memory categories", "/api/v1/memory/categories", ""},
		{"Your five of today", "/api/v1/today", ""},
	} {
		rep.add(c.what+" (p95)", ms(timeIt(func() { b.must(200, "GET", c.target, nil) })), "<=", 150, "ms", c.known)
	}
	rep.add("Peak memory while reading (RSS)", mb(rss("VmHWM")), "<=", 500, "MB", "")

	// Fetching: 200 feeds of 20 full articles each, by the fetcher as it runs (4 at a time), one feed in 20 slow. Then
	// the same again, unchanged: what most fetches are. The sources of the plan wait meanwhile (their addresses are
	// not real).
	for _, id := range made.Sources {
		src, err := st.Source(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		src.NextFetch = scale.End.Add(48 * time.Hour)
		if err := st.Fetched(ctx, src); err != nil {
			t.Fatal(err)
		}
	}
	feeds := scaleFeeds(t, 200)
	var fetched []string
	for i := range 200 {
		src, err := st.Subscribe(ctx, fmt.Sprintf("%s/feed/%d.xml", feeds.URL, i), fmt.Sprintf("Feed %d", i), "", "Fetched", scale.End)
		if err != nil {
			t.Fatal(err)
		}
		fetched = append(fetched, src.ID)
	}
	resetPeak()
	s.Fetcher.Parallel = 4
	for _, pass := range []string{"new", "unchanged"} {
		for _, id := range fetched {
			if err := st.FetchNow(ctx, id, scale.End); err != nil {
				t.Fatal(err)
			}
		}
		run, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		began = time.Now()
		go func() { s.Fetcher.Run(run); close(done) }()
		for _, id := range fetched {
			for {
				src, err := st.Source(ctx, id)
				if err != nil {
					t.Fatal(err)
				}
				if src.NextFetch.After(scale.End) {
					break
				}
				if time.Since(began) > 10*time.Minute {
					t.Fatalf("%s not fetched in 10 minutes", src.URL)
				}
				time.Sleep(20 * time.Millisecond)
			}
		}
		took := time.Since(began)
		stop()
		<-done
		rep.add(fmt.Sprintf("Fetch 200 feeds, %s articles, 10 of them slow (1.5 s)", pass), ms(took), "<=", 20000, "ms", "")
		rep.add(fmt.Sprintf("Feeds fetched a minute (%s)", pass), 200/took.Minutes(), ">=", 200, "/min", "")
	}
	rep.add("Peak memory while fetching (RSS)", mb(rss("VmHWM")), "<=", 500, "MB", "")

	// Backups: the daily copy, and a restore of it into an empty folder.
	resetPeak()
	bk := &backup.Backups{Store: st, DataDir: dir, Keep: 7, Version: "scale"}
	began = time.Now()
	info, err := bk.Make(ctx, scale.End)
	if err != nil {
		t.Fatal(err)
	}
	rep.add("Backup (copy, pack, compress)", ms(time.Since(began)), "<=", 120000, "ms", "")
	rep.add("Backup archive", mb(info.Size), "<=", 2000, "MB", "")
	path, _ := bk.Path(info.Name)
	began = time.Now()
	if _, _, err := backup.Restore(ctx, path, t.TempDir(), scale.End); err != nil {
		t.Fatal(err)
	}
	rep.add("Restore (check, unpack)", ms(time.Since(began)), "<=", 120000, "ms", "")
	rep.add("Peak memory during backup and restore (RSS)", mb(rss("VmHWM")), "<=", 500, "MB", "")
}

// TestScaleUpgrade opens a database that the last release made (OTR_SCALE_DB, a data folder: scripts/scale-upgrade.sh
// makes it with that release's store), as an upgrade does, and checks that everything is there and works.
func TestScaleUpgrade(t *testing.T) {
	dir := os.Getenv("OTR_SCALE_DB")
	if dir == "" {
		t.Skip("OTR_SCALE_DB names a data folder made by the last release")
	}
	ctx := t.Context()
	rep := &scaleReport{plan: scale.Plan{Name: "upgrade from " + os.Getenv("OTR_SCALE_FROM")}}
	defer rep.write(t)
	before := dirSize(t, dir)
	began := time.Now()
	st, err := store.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	rep.add("Open and migrate", ms(time.Since(began)), "<=", 30000, "ms", "")
	rep.fact("Database before", fmt.Sprintf("%.1f MB", mb(before)))
	s := scaleServer(t, st)
	began = time.Now()
	for {
		n, err := s.vectorPass(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
	}
	rep.add("Vectors for everything after the upgrade", ms(time.Since(began))/1000, "<=", 1800, "s", "")
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/signin", map[string]string{"email": "owner@example.com", "password": scale.Password})
	for _, target := range []string{"/api/v1/items?show=all", "/api/v1/memory", "/api/v1/sources"} {
		if out := b.must(200, "GET", target, nil); len(out) == 0 {
			t.Errorf("%s: nothing", target)
		}
	}
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	kept := b.must(200, "GET", "/api/v1/memory", nil)
	if len(items) == 0 || len(fmt.Sprint(kept)) < 100 {
		t.Errorf("after the upgrade: %d articles, memory %v", len(items), kept)
	}
	rep.fact("Articles on the first page after the upgrade", strconv.Itoa(len(items)))
}

func scaleServer(t *testing.T, st *store.Store) *Server {
	u, _ := url.Parse("http://localhost:8080")
	log := slog.New(slog.DiscardHandler)
	client := outbound.New("scale", true) // the test feeds are on this machine
	signer := content.Signer{Key: []byte("scale")}
	now := func() time.Time { return scale.End }
	f := &fetch.Fetcher{Store: st, Client: client, Signer: signer, Log: log, Now: now}
	return New(Config{PublicURL: u, Version: "scale", Store: st, Fetcher: f, Client: client, ModelHTTP: outbound.ForModel("scale"),
		Signer: signer, App: fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}, Log: log, Now: now})
}

// scaleFeeds serves n RSS feeds of 20 full articles each, with an ETag; one in twenty answers after a second and a half.
func scaleFeeds(t *testing.T, n int) *httptest.Server {
	bodies := make([]string, n)
	for i := range bodies {
		var b strings.Builder
		fmt.Fprintf(&b, `<rss version="2.0"><channel><title>Feed %d</title><link>http://feed%d.example/</link>`, i, i)
		for j := range 20 {
			fmt.Fprintf(&b, `<item><title>Article %d of feed %d about the market</title><guid>f%d-%d</guid><link>http://feed%d.example/%d</link><pubDate>%s</pubDate><description>`,
				j, i, i, j, i, j, scale.End.Add(-time.Duration(j)*time.Hour).Format(time.RFC1123Z))
			for k := range 30 {
				fmt.Fprintf(&b, "&lt;p&gt;Paragraph %d of a long article, with enough words in it to look like the text a feed carries in full, as many do. &lt;/p&gt;", k)
			}
			b.WriteString(`</description></item>`)
		}
		b.WriteString(`</channel></rss>`)
		bodies[i] = b.String()
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/feed/"), ".xml"))
		if err != nil || i < 0 || i >= n {
			http.NotFound(w, r)
			return
		}
		if i%20 == 7 {
			time.Sleep(1500 * time.Millisecond)
		}
		etag := fmt.Sprintf(`"%d"`, i)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(bodies[i]))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// timeIt runs f 20 times and gives the 95th percentile.
func timeIt(f func()) time.Duration {
	took := make([]time.Duration, 20)
	for i := range took {
		began := time.Now()
		f()
		took[i] = time.Since(began)
	}
	slices.Sort(took)
	return took[18]
}

// rss reads a line of /proc/self/status (VmRSS now, VmHWM the peak since resetPeak), in bytes; 0 elsewhere than Linux.
func rss(field string) int64 {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for line := range strings.Lines(string(raw)) {
		if v, ok := strings.CutPrefix(line, field+":"); ok {
			kb, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimSpace(v), " kB"), 10, 64)
			return kb * 1024
		}
	}
	return 0
}

// resetPeak starts VmHWM again from the memory in use now.
func resetPeak() { _ = os.WriteFile("/proc/self/clear_refs", []byte("5"), 0) }

func dirSize(t *testing.T, dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

func mb(n int64) float64                   { return float64(n) / (1 << 20) }
func (r *scaleReport) fact(what, v string) { r.facts = append(r.facts, [2]string{what, v}) }

type scaleReport struct {
	plan  scale.Plan
	facts [][2]string
	lines []scaleLine
}

type scaleLine struct {
	what, op, unit, known string
	got, target           float64
}

func (l scaleLine) ok() bool {
	if l.op == ">=" {
		return l.got >= l.target
	}
	return l.got <= l.target
}

// add records a measure against its target; known names the finding that tracks a miss already reported.
func (r *scaleReport) add(what string, got float64, op string, target float64, unit, known string) {
	r.lines = append(r.lines, scaleLine{what: what, got: got, op: op, target: target, unit: unit, known: known})
}

func (r *scaleReport) write(t *testing.T) {
	var b strings.Builder
	fmt.Fprintf(&b, "### Scale: %s", r.plan.Name)
	if r.plan.Sources > 0 {
		fmt.Fprintf(&b, " (%d sources, %d days, %d kept)", r.plan.Sources, r.plan.Days, r.plan.Kept)
	}
	fmt.Fprintf(&b, ", %d CPU\n\n", runtime.NumCPU())
	for _, f := range r.facts {
		fmt.Fprintf(&b, "- %s: %s\n", f[0], f[1])
	}
	b.WriteString("\n| Measure | Got | Target | |\n|---|---:|---:|---|\n")
	for _, l := range r.lines {
		mark := "ok"
		switch {
		case !l.ok() && l.known != "":
			mark = "missed, known (" + l.known + ")"
		case !l.ok():
			mark = "**missed**"
			t.Errorf("%s: %.1f %s, target %s %.0f", l.what, l.got, l.unit, l.op, l.target)
		}
		fmt.Fprintf(&b, "| %s | %.1f %s | %s %.0f %s | %s |\n", l.what, l.got, l.unit, l.op, l.target, l.unit, mark)
	}
	t.Log("\n" + b.String())
	if out := os.Getenv("OTR_SCALE_OUT"); out != "" {
		if err := os.WriteFile(out, []byte(b.String()), 0o600); err != nil {
			t.Error(err)
		}
	}
}
