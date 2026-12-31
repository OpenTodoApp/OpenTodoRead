package fetch

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func TestPoliteFetching(t *testing.T) {
	var fail atomic.Bool
	var conditional atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		if r.Header.Get("If-None-Match") == `"v1"` {
			conditional.Add(1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><title>A</title><entry><id>1</id><title>Hi</title></entry></feed>`))
	}))
	defer srv.Close()
	st, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	now := time.Unix(1_800_000_000, 0)
	f := &Fetcher{Store: st, Client: outbound.New("test", true), Signer: content.Signer{Key: []byte("k")}, Log: slog.New(slog.DiscardHandler), Now: func() time.Time { return now }}
	src, err := st.Subscribe(t.Context(), srv.URL, "x", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.One(t.Context(), *src); err != nil {
		t.Fatal(err)
	}
	src, _ = st.Source(t.Context(), src.ID)
	if src.Title != "A" || src.ETag != `"v1"` || !src.NextFetch.Equal(now.Add(store.DefaultEvery)) {
		t.Fatalf("%+v", src)
	}
	if err := f.One(t.Context(), *src); err != nil || conditional.Load() != 1 {
		t.Fatalf("conditional: %v %d", err, conditional.Load())
	}
	fail.Store(true)
	src, _ = st.Source(t.Context(), src.ID)
	_ = f.One(t.Context(), *src)
	src, _ = st.Source(t.Context(), src.ID)
	_ = f.One(t.Context(), *src)
	src, _ = st.Source(t.Context(), src.ID)
	if src.Failures != 2 || !src.NextFetch.Equal(now.Add(4*store.DefaultEvery)) || src.LastError == "" {
		t.Fatalf("backoff %+v", src)
	}
	items, err := st.Items(t.Context(), store.Query{})
	if err != nil || len(items) != 1 || items[0].Title != "Hi" {
		t.Fatalf("%v %v", items, err)
	}
}

// fixture is a store following the address the test gives, and a fetcher at a fixed time.
func fixture(t *testing.T, address string) (*Fetcher, *store.Store, *store.Source, time.Time) {
	t.Helper()
	st, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	now := time.Unix(1_800_000_000, 0)
	f := &Fetcher{Store: st, Client: outbound.New("test", true), Signer: content.Signer{Key: []byte("k")}, Log: slog.New(slog.DiscardHandler), Now: func() time.Time { return now }}
	src, err := st.Subscribe(t.Context(), address, "x", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	return f, st, src, now
}

const atom = `<feed xmlns="http://www.w3.org/2005/Atom"><title>A</title><entry><id>1</id><title>Hi</title></entry></feed>`

func TestAFeedThatMovedForGoodIsAskedAtItsNewAddress(t *testing.T) {
	var old atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/old", func(w http.ResponseWriter, r *http.Request) {
		old.Add(1)
		http.Redirect(w, r, "/new", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/for-now", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/new", http.StatusFound) })
	mux.HandleFunc("/new", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(atom)) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	f, st, src, _ := fixture(t, srv.URL+"/old")
	if err := f.One(t.Context(), *src); err != nil {
		t.Fatal(err)
	}
	got, _ := st.Source(t.Context(), src.ID)
	if got.URL != srv.URL+"/new" {
		t.Fatalf("after a 301 the source is at %s", got.URL)
	}
	if err := f.One(t.Context(), *got); err != nil || old.Load() != 1 {
		t.Fatalf("the old address was asked %d times (%v)", old.Load(), err)
	}

	f, st, src, _ = fixture(t, srv.URL+"/for-now")
	if err := f.One(t.Context(), *src); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.Source(t.Context(), src.ID); got.URL != srv.URL+"/for-now" {
		t.Fatalf("a 302 moved the source to %s", got.URL)
	}
}

func TestGoneAndRetryAfter(t *testing.T) {
	status, retry := atomic.Int32{}, atomic.Value{}
	retry.Store("")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if v := retry.Load().(string); v != "" {
			w.Header().Set("Retry-After", v)
		}
		w.WriteHeader(int(status.Load()))
	}))
	defer srv.Close()
	f, st, src, now := fixture(t, srv.URL)
	for _, c := range []struct {
		status int
		retry  string
		wait   time.Duration
	}{
		{http.StatusGone, "", MaxWait},
		{http.StatusTooManyRequests, "7200", 2 * time.Hour},
		{http.StatusServiceUnavailable, now.Add(3 * time.Hour).UTC().Format(http.TimeFormat), 3 * time.Hour},
		{http.StatusTooManyRequests, "999999", MaxWait},
		{http.StatusTooManyRequests, "", store.DefaultEvery << 1},
	} {
		status.Store(int32(c.status))
		retry.Store(c.retry)
		_, _ = st.Source(t.Context(), src.ID)
		fresh := *src // failures from zero each time
		if err := f.One(t.Context(), fresh); err == nil {
			t.Fatalf("%d: no error", c.status)
		}
		got, _ := st.Source(t.Context(), src.ID)
		if wait := got.NextFetch.Sub(now); wait != c.wait {
			t.Errorf("%d Retry-After %q: waits %v, want %v", c.status, c.retry, wait, c.wait)
		}
	}
}

func TestAStoppedFetchIsNotAFailureAndOneSourceIsFetchedOnceAtATime(t *testing.T) {
	release := make(chan struct{})
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		_, _ = w.Write([]byte(atom))
	}))
	defer srv.Close()
	f, st, src, _ := fixture(t, srv.URL)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- f.One(ctx, *src) }()
	for asked.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	// A second fetch of the same source while the first runs does nothing.
	if err := f.One(t.Context(), *src); err != nil || asked.Load() != 1 {
		t.Fatalf("second fetch: %v, asked %d", err, asked.Load())
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("stopped fetch: %v", err)
	}
	got, _ := st.Source(t.Context(), src.ID)
	if got.Failures != 0 || got.LastError != "" || got.LastFetch.Unix() > 0 {
		t.Fatalf("a stopped fetch was recorded: %+v", got)
	}
	close(release)
	if err := f.One(t.Context(), *src); err != nil || asked.Load() != 2 {
		t.Fatalf("after: %v, asked %d", err, asked.Load())
	}
}

func TestRandomSpread(t *testing.T) {
	for range 100 {
		if d := RandomSpread(time.Hour); d < 0 || d >= 6*time.Minute {
			t.Fatalf("spread %v", d)
		}
	}
	if RandomSpread(0) != 0 {
		t.Fatal("spread of nothing")
	}
}

// A slow feed holds one worker; the other sources are fetched meanwhile, and the slow one is not asked twice.
func TestRunDoesNotWaitForTheSlowestFeed(t *testing.T) {
	release := make(chan struct{})
	var slowAsked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			slowAsked.Add(1)
			<-release
		}
		_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><title>A</title><entry><id>1</id><title>Hi</title></entry></feed>`))
	}))
	defer srv.Close()
	defer close(release)
	st, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	now := time.Now()
	f := &Fetcher{Store: st, Client: outbound.New("test", true), Signer: content.Signer{Key: []byte("k")}, Log: slog.New(slog.DiscardHandler),
		Now: time.Now, Every: 20 * time.Millisecond, Parallel: 2}
	var fast []string
	for i := range 9 {
		src, err := st.Subscribe(t.Context(), srv.URL+"/"+string(rune('a'+i)), "x", "", "", now)
		if err != nil {
			t.Fatal(err)
		}
		fast = append(fast, src.ID)
	}
	if _, err := st.Subscribe(t.Context(), srv.URL+"/slow", "slow", "", "", now.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { f.Run(ctx); close(done) }()
	deadline := time.Now().Add(10 * time.Second)
	for _, id := range fast {
		for {
			src, err := st.Source(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			if !src.LastFetch.IsZero() {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s was not fetched while the slow feed held a worker", src.URL)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if n := slowAsked.Load(); n != 1 {
		t.Fatalf("the slow feed was asked %d times", n)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop")
	}
}

// A source Read trips on fails as one that does not answer: the others go on, the store can still be written, and it is
// asked for again later, not at once.
func TestAFaultInOneSource(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><title>A</title><entry><id>1</id><title>Hi</title></entry></feed>`))
	}))
	defer srv.Close()
	f, st, src, now := fixture(t, srv.URL)
	f.Added = func() { panic("a fault") }
	if err := f.One(t.Context(), *src); err == nil {
		t.Fatal("no error")
	}
	src, err := st.Source(t.Context(), src.ID)
	if err != nil || src.Failures != 1 || !src.NextFetch.After(now) || src.LastError == "" {
		t.Fatalf("%+v %v", src, err)
	}
}
