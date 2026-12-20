package fetch

import (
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
	u, err := st.CreateUser(t.Context(), "a@example.com", "A", "a long password", "owner", now, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Subscribe(t.Context(), u.ID, srv.URL, "x", "", "", now)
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
	items, err := st.Items(t.Context(), store.Query{UserID: u.ID})
	if err != nil || len(items) != 1 || items[0].Title != "Hi" {
		t.Fatalf("%v %v", items, err)
	}
}
