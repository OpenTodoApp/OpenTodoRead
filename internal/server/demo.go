package server

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The public demo (OpenSpec: accounts, "The demo gives each visitor a sandbox"). Read has one person, so a visitor does
// not get an account beside the others': they get a whole Read of their own, a Server on a copy of the demo's
// database, for a day. The demo's own server fetches the sources and does the background work; nobody signs in to it.
const (
	// demoLasts is how long a visitor's sandbox lives, demoMost how many there are at once, and demoIdle how long one
	// must go unused before it can make room for a new visitor.
	demoLasts = 24 * time.Hour
	demoMost  = 40
	demoIdle  = 20 * time.Minute
	// demoFolder holds the copies, in the data folder; it is emptied when the server starts.
	demoFolder = "demo"
)

var errDemoFull = &failure{http.StatusServiceUnavailable, "demo_full", "Many people are trying the demo right now. Try again in a few minutes."}

// sandbox is one visitor's Read.
type sandbox struct {
	*Server
	dir   string
	until time.Time
	used  time.Time // guarded by sandboxes.mu
	stop  func()    // ends its background work and waits for it
	// open is held for reading by each request, and for writing to close it.
	open   sync.RWMutex
	closed bool
}

// sandboxes are the visitors' Reads, by the secret of the visitor's cookie.
type sandboxes struct {
	mu  sync.Mutex
	all map[string]*sandbox
	// making lets one be made at a time: each copies the database.
	making sync.Mutex
}

// PrepareDemo makes the demo's own Read, which visitors get a copy of: an account nobody can sign in to, following the
// demo's sources. It must be called before the demo serves.
func (s *Server) PrepareDemo(ctx context.Context) error {
	if err := os.RemoveAll(filepath.Join(s.Store.Dir(), demoFolder)); err != nil {
		return err
	}
	if _, err := s.Store.SetOwner(ctx, "visitor@demo.invalid", "Visitor", "", s.Now()); err != nil && !errors.Is(err, store.ErrTaken) {
		return err
	}
	for _, src := range DemoSources {
		if _, err := s.Store.Subscribe(ctx, src.URL, src.Title, src.SiteURL, src.Folder, s.Now()); err != nil {
			return err
		}
	}
	// A source taken off the list leaves the demo's database too, which outlives an update.
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return err
	}
	for _, sub := range subs {
		if !demoAllows(sub.URL) {
			if err := s.Store.Unsubscribe(ctx, sub.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// demo gives a visitor of the public demo a sandbox and signs them in to it.
func (s *Server) demo(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if !s.Demo {
		return errNotFound
	}
	if err := s.slow(r); err != nil {
		return err
	}
	b, err := s.newSandbox(r.Context())
	if err != nil {
		return err
	}
	owner, err := b.Store.Owner(r.Context())
	if err != nil {
		return errors.Join(err, b.close())
	}
	secret, err := b.Store.StartSession(r.Context(), device(r), s.Now())
	if err != nil {
		return errors.Join(err, b.close())
	}
	s.boxes.mu.Lock()
	if s.boxes.all == nil {
		s.boxes.all = map[string]*sandbox{}
	}
	s.boxes.all[secret] = b
	s.boxes.mu.Unlock()
	s.setCookie(w, r, secret, demoLasts)
	me, err := b.personOf(r.Context(), owner)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"me": me})
	return nil
}

func (s *Server) newSandbox(ctx context.Context) (*sandbox, error) {
	s.boxes.making.Lock()
	defer s.boxes.making.Unlock()
	if !s.roomForSandbox() {
		return nil, errDemoFull
	}
	dir := filepath.Join(s.Store.Dir(), demoFolder, store.NewID())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := s.Store.Snapshot(ctx, filepath.Join(dir, store.File)); err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	st, err := store.Open(ctx, dir)
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	if err := sampleReading(ctx, st, s.Now()); err != nil {
		return nil, errors.Join(err, st.Close(), os.RemoveAll(dir))
	}
	c := s.Config
	c.Store = st
	// A visitor can refresh one of the demo's sources by hand; nothing is fetched for them in the background.
	c.Fetcher = &fetch.Fetcher{Store: st, Client: s.Client, Signer: s.Signer, Log: s.Log, Now: s.Now}
	now := s.Now()
	b := &sandbox{Server: New(c), dir: dir, until: now.Add(demoLasts), used: now}
	c.Fetcher.Added = b.Added
	// What a visitor keeps is placed and linked as on any server; the articles come with their vectors.
	work, cancel := context.WithCancel(context.WithoutCancel(ctx))
	var workers sync.WaitGroup
	workers.Go(func() { b.vectorizer(work) })
	workers.Go(func() { b.mapper(work) })
	b.stop = func() { cancel(); workers.Wait() }
	return b, nil
}

// sampleReading gives a visitor two months of made-up reading, so that the statistics have something to show; the page
// says that it is an example. What arrived is real from the day the demo began to fetch.
func sampleReading(ctx context.Context, st *store.Store, now time.Time) error {
	const days = 60
	subs, err := st.Subscriptions(ctx, now)
	if err != nil || len(subs) == 0 {
		return err
	}
	real, err := st.ActivityByHour(ctx, now.AddDate(0, 0, -days), now.Add(time.Hour))
	if err != nil {
		return err
	}
	began := now
	for _, h := range real {
		if h.Kind == store.ActArrived && h.At().Before(began) {
			began = h.At()
		}
	}
	var all []store.Happened
	add := func(t time.Time, kind, key string, n, amount int64) {
		if !t.After(now) {
			all = append(all, store.Happened{Hour: t.Unix() / 3600, Kind: kind, Key: key, N: n, Amount: amount})
		}
	}
	r := rand.New(rand.NewPCG(7, 20261221)) // #nosec G404 -- a made-up example, the same for every visitor
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	for d := range days {
		day := today.AddDate(0, 0, d-days+1)
		weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
		for i, sub := range subs {
			for _, h := range []int{6, 11, 17} {
				if t := day.Add(time.Duration(h) * time.Hour); t.Before(began) {
					if n := r.IntN(max(2, 12-i)); n > 0 {
						add(t, store.ActArrived, sub.ID, int64(n), 0)
					}
				}
			}
			if r.IntN(len(subs)) < i { // the first sources are read most, the last never
				continue
			}
			h := []int{7, 7, 8, 8, 13, 21, 22}[r.IntN(7)]
			if weekend {
				h = []int{9, 10, 10, 11, 22}[r.IntN(5)]
			}
			n := int64(1 + r.IntN(2) + d/40)
			add(day.Add(time.Duration(h)*time.Hour), store.ActOpened, sub.ID, n, n*int64(2+r.IntN(6)))
		}
		add(day.Add(6*time.Hour), store.ActChosen, "rules", 5, 0)
		add(day.Add(8*time.Hour), store.ActChosenOpened, subs[0].ID, int64(2+r.IntN(3)), 0)
		add(day.Add(9*time.Hour), store.ActSearch, []string{"app", "app", "cli", "mcp"}[r.IntN(4)], int64(1+r.IntN(4)), 0)
		if d%3 == 0 {
			add(day.Add(10*time.Hour), store.ActKnow, "app", 1, 0)
			add(day.Add(10*time.Hour), store.ActTool, []string{"get_today", "search_memory", "read_article"}[r.IntN(3)], int64(1+r.IntN(5)), 0)
		}
	}
	return st.NoteAll(ctx, all)
}

// roomForSandbox says whether one more fits, closing the one unused for longest when they are too many.
func (s *Server) roomForSandbox() bool {
	s.boxes.mu.Lock()
	var oldest string
	for secret, b := range s.boxes.all {
		if oldest == "" || b.used.Before(s.boxes.all[oldest].used) {
			oldest = secret
		}
	}
	if len(s.boxes.all) < demoMost {
		s.boxes.mu.Unlock()
		return true
	}
	b := s.boxes.all[oldest]
	if s.Now().Sub(b.used) < demoIdle {
		s.boxes.mu.Unlock()
		return false
	}
	delete(s.boxes.all, oldest)
	s.boxes.mu.Unlock()
	s.closeSandbox(b)
	return true
}

// visitorServes answers a request of a demo visitor from their own sandbox, and says whether it did. Asking for a new
// sandbox is always the demo's own to answer.
func (s *Server) visitorServes(w http.ResponseWriter, r *http.Request) bool {
	if !s.Demo || r.URL.Path == "/api/v1/demo" {
		return false
	}
	c, err := r.Cookie(s.cookieName(r))
	if err != nil {
		return false
	}
	now := s.Now()
	s.boxes.mu.Lock()
	b := s.boxes.all[c.Value]
	if b != nil && now.Before(b.until) {
		b.used = now
	} else {
		b = nil
	}
	s.boxes.mu.Unlock()
	if b == nil {
		return false
	}
	b.open.RLock()
	defer b.open.RUnlock()
	if b.closed {
		return false
	}
	b.ServeHTTP(w, r)
	return true
}

// expireSandboxes closes those whose day is over.
func (s *Server) expireSandboxes() {
	now := s.Now()
	s.closeWhere(func(b *sandbox) bool { return !now.Before(b.until) })
}

func (s *Server) closeSandboxes() { s.closeWhere(func(*sandbox) bool { return true }) }

func (s *Server) closeWhere(over func(*sandbox) bool) {
	var gone []*sandbox
	s.boxes.mu.Lock()
	for secret, b := range s.boxes.all {
		if over(b) {
			gone = append(gone, b)
			delete(s.boxes.all, secret)
		}
	}
	s.boxes.mu.Unlock()
	for _, b := range gone {
		s.closeSandbox(b)
	}
}

func (s *Server) closeSandbox(b *sandbox) {
	if err := b.close(); err != nil {
		s.Log.Error("closing a demo sandbox", "error", err)
	}
}

// close ends a sandbox once its requests are answered, and removes what was in it.
func (b *sandbox) close() error {
	b.stop()
	b.open.Lock()
	defer b.open.Unlock()
	b.closed = true
	return errors.Join(b.Store.Close(), os.RemoveAll(b.dir))
}

// DemoSource is a source of the demo. Only these can be added on the demo, so that the demo server
// fetches no address a visitor chose.
type DemoSource struct{ URL, Title, SiteURL, Folder string }

// DemoSources are public feeds whose publishers expect readers to fetch them.
var DemoSources = []DemoSource{
	{"https://go.dev/blog/feed.atom", "The Go Blog", "https://go.dev/blog/", "Tech"},
	{"https://blog.rust-lang.org/feed.xml", "Rust Blog", "https://blog.rust-lang.org/", "Tech"},
	{"https://hnrss.org/frontpage", "Hacker News", "https://news.ycombinator.com/", "Tech"},
	{"https://www.nasa.gov/feed/", "NASA", "https://www.nasa.gov/", "Science"},
	{"https://www.quantamagazine.org/feed/", "Quanta Magazine", "https://www.quantamagazine.org/", "Science"},
	{"https://xkcd.com/atom.xml", "xkcd", "https://xkcd.com/", "Fun"},
	// Their feeds give every article whole, under a Creative Commons licence.
	{"https://www.eff.org/rss/updates.xml", "EFF Deeplinks", "https://www.eff.org/deeplinks", "Society"},
	{"https://theconversation.com/global/articles.atom", "The Conversation", "https://theconversation.com/global", "Society"},
	{"https://github.com/OpenTodoApp/OpenTodo/releases.atom", "OpenTodo releases", "https://github.com/OpenTodoApp/OpenTodo", "OpenTodo"},
}

func demoAllows(url string) bool {
	for _, d := range DemoSources {
		if d.URL == url {
			return true
		}
	}
	return false
}
