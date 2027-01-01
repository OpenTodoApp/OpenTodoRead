package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/opml"
)

// Many sources at once (OpenSpec: sources, "Many sources at once"): what is in a text or a file is looked at and shown, and
// followed only when the person says so.
func (s *Server) manyRoutes() {
	s.handle("POST /api/v1/sources/look", signedIn.demoDenied(), s.lookAtMany)
	s.handle("POST /api/v1/sources/many", signedIn.demoDenied(), s.addMany)
	s.handle("GET /api/v1/sources/starters", signedIn, s.listStarters)
}

const (
	// mostLooked is how many addresses of one text are looked at, lookAtOnce how many together, and lookLasts how long one
	// may take.
	mostLooked = 50
	lookAtOnce = 4
	lookLasts  = 40 * time.Second
)

var (
	errNoAddresses = &failure{http.StatusBadRequest, "no_addresses", "There is no address in this text. Write some, such as https://go.dev/blog, one on each line."}
	errMany        = &failure{http.StatusBadRequest, "many", "Name from 1 to 5000 sources, each with its url, and folders of up to 60 characters."}
)

// looked is an address of the text and what is there: a source to follow, or Problem, the code of why not.
type looked struct {
	// Address is as it was written.
	Address string `json:"address"`
	wanted
	// PerDay is how many articles it writes a day; Latest is the title of its newest.
	PerDay    float64 `json:"perDay,omitempty"`
	Latest    string  `json:"latest,omitempty"`
	Following bool    `json:"following,omitempty"`
	// Waiting says that its feed does not answer now.
	Waiting bool   `json:"waiting,omitempty"`
	Problem string `json:"problem,omitempty"`
	// Network is the one that gives no feed, with the problem closed_site.
	Network string `json:"network,omitempty"`
}

// wanted is a source to follow among many: its feed, or a page with the list of its articles.
type wanted struct {
	URL     string `json:"url,omitempty"`
	Title   string `json:"title,omitempty"`
	SiteURL string `json:"siteUrl,omitempty"`
	Folder  string `json:"folder,omitempty"`
	List    string `json:"list,omitempty"`
	Watch   string `json:"watch,omitempty"`
	// Proxy reads it through the owner's proxy, as it was found.
	Proxy bool `json:"proxy,omitempty"`
}

// inText is what a text has in it: the feeds of an OPML file or of a network's list, which need no look, or addresses.
type inText struct {
	feeds     []opml.Entry
	addresses []string
}

func readText(text string) inText {
	body := []byte(text)
	if feeds, err := opml.Parse(body); err == nil {
		return inText{feeds: feeds}
	}
	if feeds := listed(body); len(feeds) > 0 {
		return inText{feeds: feeds}
	}
	return inText{addresses: feed.Addresses(body)}
}

// look calls each with everything in text, without the first addresses up to from, looked at before, never two at once: first how many there are, how many were left out and
// whether they are the list of another app, which has its folders; then
// each as it is known.
func (s *Server) look(ctx context.Context, text string, from int, begin func(total, left int, listed bool), each func(looked)) error {
	in := readText(text)
	in.addresses = in.addresses[min(max(0, from), len(in.addresses)):]
	left := max(0, len(in.addresses)-mostLooked)
	in.addresses = in.addresses[:len(in.addresses)-left]
	total := len(in.feeds) + len(in.addresses)
	if total == 0 {
		return errNoAddresses
	}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, sub := range subs {
		known[sub.URL] = true
	}
	begin(total, left, len(in.feeds) > 0)
	for _, e := range in.feeds {
		l := looked{Address: e.URL, wanted: wanted{URL: e.URL, Title: e.Title, SiteURL: e.SiteURL, Folder: content.Shorten(e.Folder, 60), List: e.List, Watch: e.Watch}, Following: known[e.URL]}
		if u, err := url.Parse(e.URL); err != nil || s.Client.Check(u) != nil {
			l.Problem = errAddress.Code
		}
		each(l)
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	given := map[string]bool{}
	next := make(chan string)
	for range lookAtOnce {
		wg.Go(func() {
			for address := range next {
				l := looked{Address: asWritten(address), Problem: errReach.Code}
				_ = observe.Safely(func() error { l = s.lookAt(ctx, address); return nil })
				mu.Lock()
				if l.Problem == "" && given[l.URL] { // two articles of one blog
					l = looked{Address: l.Address, Problem: "twice"}
				}
				given[l.URL] = true
				if ctx.Err() == nil {
					each(l)
				}
				mu.Unlock()
			}
		})
	}
feeding:
	for _, address := range in.addresses {
		select {
		case next <- address:
		case <-ctx.Done():
			break feeding
		}
	}
	close(next)
	wg.Wait()
	return ctx.Err()
}

// asWritten is an address to give back, without a password in it; the name of an account (@name@server) is no password.
func asWritten(address string) string {
	if page, _ := feed.Account(address); page != "" {
		return address
	}
	return withoutLogin(address)
}

func (s *Server) lookAt(ctx context.Context, address string) looked {
	ctx, cancel := context.WithTimeout(ctx, lookLasts)
	defer cancel()
	l := looked{Address: asWritten(address)}
	p, err := s.preview(ctx, previewed{URL: address})
	if err != nil {
		l.Problem = errReach.Code
		var f *failure
		if errors.As(err, &f) {
			l.Problem = f.Code
		}
		var at *failureAt
		if errors.As(err, &at) {
			l.Network = at.network
		}
		return l
	}
	l.wanted = wanted{URL: p.URL, Title: p.Title, SiteURL: p.SiteURL, Folder: p.Folder, List: p.List, Proxy: p.Proxy}
	l.PerDay, l.Following, l.Waiting = p.PerDay, p.Following, p.Waiting
	if len(p.Articles) > 0 {
		l.Latest = p.Articles[0].Title
	}
	return l
}

// lookAtMany answers with everything at once or, to who accepts ndjson, with a line for each as it is known, after one
// with how many there are, and a last one that says it is done.
func (s *Server) lookAtMany(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Text string `json:"text"`
		// From leaves out that many addresses, looked at before.
		From int `json:"from"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	if !strings.Contains(r.Header.Get("Accept"), ndjson) {
		out, err := s.lookedAt(r.Context(), in.Text, in.From)
		if err != nil {
			return err
		}
		s.answer(w, http.StatusOK, out)
		return nil
	}
	lines := json.NewEncoder(w)
	line := func(v any) {
		if lines.Encode(v) == nil { // nobody listening ends the request's context, and the looking with it
			_ = http.NewResponseController(w).Flush() // a test's recorder may have none
		}
	}
	// What can fail fails before the first line, so an error still has a status of its own.
	if err := s.look(r.Context(), in.Text, in.From, func(total, left int, listed bool) {
		w.Header().Set("Content-Type", ndjson)
		w.Header().Set("X-Accel-Buffering", "no") // nginx passes each line on
		line(map[string]any{"total": total, "left": left, "listed": listed})
	}, func(l looked) { line(map[string]any{"source": l}) }); err != nil {
		return err
	}
	line(map[string]bool{"done": true})
	return nil
}

// lookedMany is all there is in a text. Left are the addresses beyond those that are looked at.
type lookedMany struct {
	Sources []looked `json:"sources"`
	Left    int      `json:"left"`
}

func (s *Server) lookedAt(ctx context.Context, text string, from int) (*lookedMany, error) {
	out := &lookedMany{Sources: []looked{}}
	err := s.look(ctx, text, from, func(_, left int, _ bool) { out.Left = left }, func(l looked) { out.Sources = append(out.Sources, l) })
	return out, err
}

// followMany follows sources already looked at, or those of a file. Each is fetched in the background.
func (s *Server) followMany(ctx context.Context, all []wanted) (*joined, error) {
	if len(all) == 0 || len(all) > opml.MaxEntries {
		return nil, errMany
	}
	entries, proxied := make([]opml.Entry, 0, len(all)), map[string]bool{}
	for _, w := range all {
		w.URL, w.Folder = strings.TrimSpace(w.URL), strings.TrimSpace(w.Folder)
		if w.URL == "" || len(w.URL) > 2048 || utf8.RuneCountInString(w.Folder) > 60 {
			return nil, errMany
		}
		proxied[w.URL] = w.Proxy && s.Client.HasProxy()
		entries = append(entries, opml.Entry{URL: w.URL, Title: content.Shorten(strings.TrimSpace(w.Title), 200), SiteURL: w.SiteURL, Folder: w.Folder, List: w.List, Watch: w.Watch})
	}
	return s.followAll(ctx, entries, proxied)
}

func (s *Server) addMany(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Sources []wanted `json:"sources"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	done, err := s.followMany(r.Context(), in.Sources)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, done)
	return nil
}
