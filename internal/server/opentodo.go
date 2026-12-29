package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/opentodo"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A person's own OpenTodo: what they choose to read becomes tasks there, and done there is read here (and back).
// The person chooses what goes, in which shape, where the link points, where it lands and what comes back.

const (
	otdEvery = 3 * time.Minute // how often the linker looks at OpenTodo
	otdMost  = 50              // articles sent in one pass
)

func (s *Server) opentodoRoutes() {
	s.handle("GET /api/v1/opentodo", signedIn, s.otdGet)
	s.handle("PUT /api/v1/opentodo", signedIn.demoDenied().humansOnly(), s.otdLink)
	s.handle("DELETE /api/v1/opentodo", signedIn.humansOnly(), s.otdUnlink)
	s.handle("POST /api/v1/opentodo/try", signedIn.demoDenied().humansOnly(), s.otdTry)
	s.handle("GET /api/v1/opentodo/projects", signedIn.demoDenied(), s.otdProjects)
	s.handle("GET /api/v1/opentodo/apps", signedIn, s.yourApps)
	s.handle("PUT /api/v1/opentodo/choices", signedIn, s.otdSetChoices)
	s.handle("POST /api/v1/opentodo/sync", signedIn.demoDenied(), s.otdSync)
	s.handle("GET /api/v1/items/{id}/opentodo", signedIn, s.otdItem)
	s.handle("POST /api/v1/items/{id}/opentodo", signedIn.demoDenied(), s.otdSendItem)
}

// otdChoices is what the person chose. The zero value is not used: see defaultChoices.
type otdChoices struct {
	// Moments send an article on their own: "later", "five", "kept". Sending by hand always works.
	Moments []string `json:"moments"`
	// Shape is "each" (a task per article), "day" or "week" (a digest whose note is a checklist of links).
	Shape string `json:"shape"`
	// Link points to the article in Read ("read") or to the original ("original").
	Link        string   `json:"link"`
	Project     string   `json:"project"` // an OpenTodo project id; empty for the Inbox
	ProjectName string   `json:"projectName"`
	Labels      []string `json:"labels"` // OpenTodo label ids
	// Back: done in OpenTodo is read here. Forth: read here completes the task, or ticks it in the digest.
	Back  bool `json:"back"`
	Forth bool `json:"forth"`
	// Lang is the language of the digest's title.
	Lang string `json:"lang"`
}

func defaultChoices() otdChoices {
	return otdChoices{Moments: []string{store.MomentLater}, Shape: "each", Link: "read", Labels: []string{}, Back: true, Forth: true, Lang: "en"}
}

func choicesOf(raw string) otdChoices {
	c := defaultChoices()
	_ = json.Unmarshal([]byte(raw), &c) // a broken value is the default
	if c.Moments == nil {
		c.Moments = []string{}
	}
	if c.Labels == nil {
		c.Labels = []string{}
	}
	return c
}

var errChoices = &failure{http.StatusBadRequest, "opentodo_choices",
	`Moments are "later", "five" and "kept"; shape is "each", "day" or "week"; link is "read" or "original"; at most 20 labels.`}

func (c *otdChoices) check() error {
	for _, m := range c.Moments {
		if m != store.MomentLater && m != store.MomentFive && m != store.MomentKept {
			return errChoices
		}
	}
	slices.Sort(c.Moments)
	c.Moments = slices.Compact(c.Moments)
	if c.Shape == "" {
		c.Shape = "each"
	}
	if c.Link == "" {
		c.Link = "read"
	}
	if (c.Shape != "each" && c.Shape != "day" && c.Shape != "week") || (c.Link != "read" && c.Link != "original") ||
		len(c.Labels) > 20 || len(c.Project) > 64 || len(c.ProjectName) > 200 {
		return errChoices
	}
	for _, l := range c.Labels {
		if l == "" || len(l) > 64 {
			return errChoices
		}
	}
	c.Lang = lang(c.Lang)
	return nil
}

// passage is one step between the two: an article sent, done in OpenTodo, or read here.
type passage struct {
	Item   int64     `json:"item"`
	Title  string    `json:"title"`
	Source string    `json:"source"`
	Kind   string    `json:"kind"` // "sent", "opentodo" (done there), "read" (read here, so done there)
	At     time.Time `json:"at"`
	Task   string    `json:"task,omitempty"` // the task's address in OpenTodo
}

type otdView struct {
	Linked    bool       `json:"linked"`
	URL       string     `json:"url,omitempty"`
	Account   string     `json:"account,omitempty"`
	Choices   otdChoices `json:"choices"`
	CheckedAt *time.Time `json:"checkedAt,omitempty"`
	Problem   string     `json:"problem,omitempty"`
	Sent      int        `json:"sent"`
	Open      int        `json:"open"`
	Passages  []passage  `json:"passages"`
}

func (s *Server) otdViewOf(ctx context.Context) (otdView, error) {
	v := otdView{Choices: defaultChoices(), Passages: []passage{}}
	l, err := s.Store.OTDLink(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return v, nil
	} else if err != nil {
		return v, err
	}
	v.Linked, v.URL, v.Account, v.Choices, v.Problem = true, l.URL, l.Account, choicesOf(l.Choices), l.Problem
	if !l.CheckedAt.IsZero() {
		at := l.CheckedAt.UTC()
		v.CheckedAt = &at
	}
	if v.Sent, v.Open, err = s.Store.OTDCount(ctx); err != nil {
		return v, err
	}
	sent, err := s.Store.OTDSent(ctx, false, 8)
	if err != nil {
		return v, err
	}
	for _, a := range sent {
		p := passage{Item: a.ItemID, Title: a.Title, Source: a.Source, Task: taskAddress(l.URL, a.TaskID)}
		if !a.ClosedAt.IsZero() {
			q := p
			q.Kind, q.At = a.Closed, a.ClosedAt.UTC()
			v.Passages = append(v.Passages, q)
		}
		p.Kind, p.At = "sent", a.SentAt.UTC()
		v.Passages = append(v.Passages, p)
	}
	sort.SliceStable(v.Passages, func(i, j int) bool { return v.Passages[i].At.After(v.Passages[j].At) })
	if len(v.Passages) > 8 {
		v.Passages = v.Passages[:8]
	}
	return v, nil
}

// taskAddress opens a task in OpenTodo's app.
func taskAddress(base, id string) string {
	if id == "" {
		return ""
	}
	return strings.TrimRight(base, "/") + "/task/" + id
}

func (s *Server) otdGet(w http.ResponseWriter, r *http.Request, v *visitor) error {
	view, err := s.otdViewOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

// otdTried is what trying an address and a token found.
type otdTried struct {
	OK       bool             `json:"ok"`
	Account  string           `json:"account,omitempty"`
	Projects []opentodo.Named `json:"projects,omitempty"`
	Labels   []opentodo.Named `json:"labels,omitempty"`
	Problem  string           `json:"problem,omitempty"`
	Why      string           `json:"why,omitempty"` // address, token, readonly, unreachable
	link     *opentodo.Client
}

// otdLinkInput is an address and a token; a token left out keeps the saved one for the same address.
type otdLinkInput struct {
	URL     string      `json:"url"`
	Token   *string     `json:"token"`
	Choices *otdChoices `json:"choices"`
}

func (s *Server) otdTryInput(ctx context.Context, in otdLinkInput) otdTried {
	token := ""
	if in.Token != nil {
		token = *in.Token
	} else if l, err := s.Store.OTDLink(ctx); err == nil && strings.TrimRight(l.URL, "/") == strings.TrimRight(strings.TrimSpace(in.URL), "/") {
		token = l.Token
	}
	t := otdTried{}
	c, err := opentodo.New(s.Client, in.URL, token)
	if err != nil {
		t.failed(err)
		return t
	}
	if token == "" {
		t.failed(opentodo.ErrToken)
		return t
	}
	if t.Account, err = c.Me(ctx); err != nil {
		t.failed(err)
		return t
	}
	if t.Projects, err = c.Projects(ctx); err != nil {
		t.failed(err)
		return t
	}
	if t.Labels, err = c.Labels(ctx); err != nil {
		t.failed(err)
		return t
	}
	t.OK, t.link = true, c
	return t
}

func (t *otdTried) failed(err error) {
	t.OK = false
	switch {
	case errors.Is(err, opentodo.ErrToken):
		t.Why, t.Problem = "token", "OpenTodo refused the token. Make one in OpenTodo, Settings › Integrations › API tokens."
	case errors.Is(err, opentodo.ErrReadOnly):
		t.Why, t.Problem = "readonly", "This token can only read. Make one with full access."
	case errors.Is(err, opentodo.ErrAddress):
		t.Why, t.Problem = "address", "This does not look like an OpenTodo address, such as https://todo.example.com."
	case errors.Is(err, outbound.ErrRefused):
		t.Why, t.Problem = "address", "This server may not reach that address."
	default:
		t.Why, t.Problem = "unreachable", "OpenTodo could not be reached "+shortError(err)+"."
	}
}

func (s *Server) otdTry(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in otdLinkInput
	if err := read(r, &in); err != nil {
		return err
	}
	s.answer(w, http.StatusOK, s.otdTryInput(r.Context(), in))
	return nil
}

func (s *Server) otdLink(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in otdLinkInput
	if err := read(r, &in); err != nil {
		return err
	}
	ch := defaultChoices()
	if old, err := s.Store.OTDLink(r.Context()); err == nil {
		ch = choicesOf(old.Choices)
	}
	if in.Choices != nil {
		ch = *in.Choices
	}
	if err := ch.check(); err != nil {
		return err
	}
	t := s.otdTryInput(r.Context(), in)
	if !t.OK {
		return &failure{http.StatusBadRequest, "opentodo_" + t.Why, t.Problem}
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		return err
	}
	token := ""
	old, err := s.Store.OTDLink(r.Context())
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if in.Token != nil {
		token = strings.TrimSpace(*in.Token)
	} else if old != nil {
		token = old.Token
	}
	if old != nil && (old.URL != t.link.Base() || old.Account != t.Account) {
		s.leaveApps(r.Context()) // Read leaves the list of the one it was linked to
	}
	if err := s.Store.SetOTDLink(r.Context(), store.OTDLink{URL: t.link.Base(), Token: token,
		Account: t.Account, Choices: string(raw), CreatedAt: s.Now()}); err != nil {
		return err
	}
	s.syncApps(r.Context(), true)
	view, err := s.otdViewOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

func (s *Server) otdUnlink(w http.ResponseWriter, r *http.Request, v *visitor) error {
	s.leaveApps(r.Context())
	if err := s.Store.DeleteOTDLink(r.Context()); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var errNotLinked = &failure{http.StatusConflict, "opentodo_not_linked", "Link your OpenTodo first, in Settings › OpenTodo."}

// otdClient is the person's link and a client for it.
func (s *Server) otdClient(ctx context.Context) (*store.OTDLink, *opentodo.Client, error) {
	l, err := s.Store.OTDLink(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil, errNotLinked
	} else if err != nil {
		return nil, nil, err
	}
	c, err := opentodo.New(s.Client, l.URL, l.Token)
	return l, c, err
}

func (s *Server) otdProjects(w http.ResponseWriter, r *http.Request, v *visitor) error {
	_, c, err := s.otdClient(r.Context())
	if err != nil {
		return err
	}
	t := otdTried{OK: true}
	if t.Projects, err = c.Projects(r.Context()); err == nil {
		t.Labels, err = c.Labels(r.Context())
	}
	if err != nil {
		t.failed(err)
	}
	s.answer(w, http.StatusOK, t)
	return nil
}

func (s *Server) otdSetChoices(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var ch otdChoices
	if err := read(r, &ch); err != nil {
		return err
	}
	if err := ch.check(); err != nil {
		return err
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		return err
	}
	if err := s.Store.SetOTDChoices(r.Context(), string(raw)); errors.Is(err, store.ErrNotFound) {
		return errNotLinked
	} else if err != nil {
		return err
	}
	s.wakeLinker()
	s.answer(w, http.StatusOK, ch)
	return nil
}

// otdDone is what a pass did.
type otdDone struct {
	Sent      int    `json:"sent"`
	DoneHere  int    `json:"doneHere"`  // read here because they were done in OpenTodo
	DoneThere int    `json:"doneThere"` // completed there because they were read here
	Problem   string `json:"problem,omitempty"`
}

func (s *Server) otdSync(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	if _, err := s.Store.OTDLink(r.Context()); errors.Is(err, store.ErrNotFound) {
		return errNotLinked
	}
	d, err := s.otdPass(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, d)
	return nil
}

// otdItemView says whether an article is in OpenTodo, and where.
type otdItemView struct {
	Sent    bool   `json:"sent"`
	Task    string `json:"task,omitempty"` // the task's address in OpenTodo
	Digest  string `json:"digest,omitempty"`
	Closed  string `json:"closed,omitempty"`
	Linked  bool   `json:"linked"`
	Project string `json:"project,omitempty"`
}

func (s *Server) otdItemOf(ctx context.Context, id int64) (otdItemView, error) {
	a, err := s.Store.OTDArticle(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return otdItemView{}, errNotFound
	} else if err != nil {
		return otdItemView{}, err
	}
	out := otdItemView{Sent: a.TaskID != "", Digest: a.Digest, Closed: a.Closed}
	if l, err := s.Store.OTDLink(ctx); err == nil {
		out.Linked, out.Task, out.Project = true, taskAddress(l.URL, a.TaskID), choicesOf(l.Choices).ProjectName
	}
	return out, nil
}

func (s *Server) otdItem(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	out, err := s.otdItemOf(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

func (s *Server) otdSendItem(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	if err := s.otdSendOne(r.Context(), id); err != nil {
		return err
	}
	out, err := s.otdItemOf(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// otdSendOne sends one article now, whatever the moments; an article already sent is left as it is.
func (s *Server) otdSendOne(ctx context.Context, id int64) error {
	s.otdMu.Lock()
	defer s.otdMu.Unlock()
	l, c, err := s.otdClient(ctx)
	if err != nil {
		return err
	}
	a, err := s.Store.OTDArticle(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	if a.TaskID != "" {
		return nil
	}
	ch := choicesOf(l.Choices)
	touched := map[string]bool{}
	if err := s.otdSend(ctx, c, ch, *a, touched); err != nil {
		return otdFailure(err)
	}
	return otdFailure(s.otdDigests(ctx, c, ch, touched))
}

// otdFailure says what went wrong with OpenTodo, in words the person can act on.
func otdFailure(err error) error {
	if err == nil {
		return nil
	}
	var t otdTried
	t.failed(err)
	return &failure{http.StatusBadGateway, "opentodo_" + t.Why, t.Problem}
}

// --- The linker: a pass per linked person, every few minutes and at once after a change here. ---

func (s *Server) wakeLinker() {
	select {
	case s.otdWake <- struct{}{}:
	default:
	}
}

func (s *Server) linker(ctx context.Context) {
	tick := time.NewTicker(otdEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobOpenTodo, func(ctx context.Context) error { _, err := s.otdPass(ctx); return err }); err != nil && ctx.Err() == nil {
			s.Log.Warn("passing to OpenTodo", "error", err)
		}
		s.syncApps(ctx, false)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.otdWake:
		}
	}
}

// otdPass brings Read and OpenTodo together: what was done there is read here, what was read here is done
// there, and what waits is sent. What went wrong with OpenTodo is noted on the link, not returned: only the store's
// own errors are.
func (s *Server) otdPass(ctx context.Context) (otdDone, error) {
	s.otdMu.Lock()
	defer s.otdMu.Unlock()
	var d otdDone
	l, c, err := s.otdClient(ctx)
	if err != nil {
		if errors.Is(err, errNotLinked) {
			return d, nil
		}
		var t otdTried
		t.failed(err)
		return d, s.Store.OTDChecked(ctx, s.Now(), t.Problem)
	}
	ch := choicesOf(l.Choices)
	touched := map[string]bool{}
	problem := s.otdBothWays(ctx, c, l, ch, touched, &d)
	if problem == nil {
		waiting, err := s.Store.OTDWaiting(ctx, ch.Moments, l.CreatedAt, otdMost)
		if err != nil {
			return d, err
		}
		for _, a := range waiting {
			if problem = s.otdSend(ctx, c, ch, a, touched); problem != nil {
				break
			}
			d.Sent++
		}
	}
	if err := s.otdDigests(ctx, c, ch, touched); err != nil && problem == nil {
		problem = err
	}
	if problem != nil {
		var t otdTried
		t.failed(problem)
		d.Problem = t.Problem
	}
	return d, s.Store.OTDChecked(ctx, s.Now(), d.Problem)
}

// otdBothWays looks at the open articles: done in OpenTodo becomes read here (back), read here becomes done there
// (forth). Digests it changed are noted in touched.
func (s *Server) otdBothWays(ctx context.Context, c *opentodo.Client, l *store.OTDLink, ch otdChoices, touched map[string]bool, d *otdDone) error {
	open, err := s.Store.OTDSent(ctx, true, 1000)
	if err != nil || len(open) == 0 {
		return err
	}
	now := s.Now()
	if ch.Back {
		since := l.CheckedAt
		if since.IsZero() || since.Before(l.CreatedAt) {
			since = l.CreatedAt
		}
		done, err := c.CompletedSince(ctx, since.Add(-10*time.Minute))
		if err != nil {
			return err
		}
		completed := map[string]bool{}
		for _, t := range done {
			completed[t.ID] = true
		}
		digests := map[string][]int{}
		for i, a := range open {
			if a.Digest != "" {
				digests[a.TaskID] = append(digests[a.TaskID], i)
				continue
			}
			if completed[a.TaskID] {
				if err := s.otdReadHere(ctx, &open[i], now); err != nil {
					return err
				}
				d.DoneHere++
			}
		}
		for task, idx := range digests {
			t, err := c.Get(ctx, task)
			if errors.Is(err, opentodo.ErrGone) {
				continue
			} else if err != nil {
				return err
			}
			ticked := tickedLinks(deref(t.Description))
			for _, i := range idx {
				if t.CompletedAt != nil || ticked[s.otdLinkOf(ctx, ch, open[i])] {
					if err := s.otdReadHere(ctx, &open[i], now); err != nil {
						return err
					}
					d.DoneHere++
				}
			}
		}
	}
	if ch.Forth {
		for i := range open {
			a := &open[i]
			if !a.Read || a.Closed != "" {
				continue
			}
			if a.Digest != "" {
				touched[a.Digest] = true
			} else if err := c.Complete(ctx, a.TaskID, now); err != nil && !errors.Is(err, opentodo.ErrGone) {
				return err
			}
			if err := s.Store.OTDClose(ctx, a.ItemID, "read", now); err != nil {
				return err
			}
			d.DoneThere++
		}
	}
	return nil
}

// otdReadHere marks an article read because it was done in OpenTodo.
func (s *Server) otdReadHere(ctx context.Context, a *store.OTDArticle, now time.Time) error {
	if err := s.Store.SetState(ctx, a.ItemID, store.StateRead, now); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	a.Read, a.Closed = true, "opentodo"
	return s.Store.OTDClose(ctx, a.ItemID, "opentodo", now)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// otdLinkOf is where an article's link points, as the person chose.
func (s *Server) otdLinkOf(ctx context.Context, ch otdChoices, a store.OTDArticle) string {
	if ch.Link == "original" && strings.HasPrefix(a.URL, "http") {
		return a.URL
	}
	return fmt.Sprintf("%s/?item=%d", s.address(ctx), a.ItemID)
}

// otdSend sends one article: a task of its own, or an item of the digest of today or this week.
func (s *Server) otdSend(ctx context.Context, c *opentodo.Client, ch otdChoices, a store.OTDArticle, touched map[string]bool) error {
	now := s.Now()
	owner, err := s.Store.Owner(ctx) // its id keeps the tasks of two servers linked to one OpenTodo apart
	if err != nil {
		return err
	}
	if ch.Shape == "day" || ch.Shape == "week" {
		key := digestKey(ch.Shape, now)
		task, err := s.Store.OTDDigestTask(ctx, key)
		if errors.Is(err, store.ErrNotFound) {
			t := opentodo.Task{Title: digestTitle(ch, key, now), Labels: ch.Labels,
				Origin: &opentodo.Origin{Kind: "url", Provider: opentodo.Provider, URL: s.address(ctx) + "/", Title: "OpenTodo Read"}}
			if ch.Project != "" {
				t.ProjectID = &ch.Project
			}
			if ch.Shape == "day" {
				t.Due = &opentodo.Due{Date: now.In(time.Local).Format(time.DateOnly)}
			}
			made, err := c.Create(ctx, t, "otr-"+owner.ID+"-"+key)
			if err != nil {
				return err
			}
			task = made.ID
		} else if err != nil {
			return err
		}
		touched[key] = true
		return s.Store.OTDSentTo(ctx, a.ItemID, task, key, now)
	}
	link := s.otdLinkOf(ctx, ch, a)
	title := a.Title
	if strings.TrimSpace(title) == "" {
		title = link
	}
	note := a.Source
	if note != "" {
		note += "\n\n"
	}
	note += "[" + escapeMarkdown(title) + "](" + link + ")"
	t := opentodo.Task{Title: title, Description: &note, Labels: ch.Labels,
		Origin: &opentodo.Origin{Kind: "url", Provider: opentodo.Provider, URL: link, Title: clip(title, 500)}}
	if ch.Project != "" {
		t.ProjectID = &ch.Project
	}
	if !a.LaterUntil.IsZero() {
		t.Due = &opentodo.Due{Date: a.LaterUntil.In(time.Local).Format(time.DateOnly)}
	}
	made, err := c.Create(ctx, t, fmt.Sprintf("otr-%s-%d", owner.ID, a.ItemID))
	if err != nil {
		return err
	}
	return s.Store.OTDSentTo(ctx, a.ItemID, made.ID, "", now)
}

// otdDigests writes the note of each digest that changed: a checklist of its articles, ticked when done on either
// side (ticks made in OpenTodo are kept), and completes it once every article is done and the person chose so.
func (s *Server) otdDigests(ctx context.Context, c *opentodo.Client, ch otdChoices, touched map[string]bool) error {
	for key := range touched {
		list, err := s.Store.OTDDigest(ctx, key)
		if err != nil || len(list) == 0 {
			return err
		}
		task := list[0].TaskID
		t, err := c.Get(ctx, task)
		if errors.Is(err, opentodo.ErrGone) {
			continue
		} else if err != nil {
			return err
		}
		ticked := tickedLinks(deref(t.Description))
		var b strings.Builder
		all := true
		for _, a := range list {
			link := s.otdLinkOf(ctx, ch, a)
			mark := " "
			if a.Closed != "" || ticked[link] {
				mark = "x"
			} else {
				all = false
			}
			fmt.Fprintf(&b, "- [%s] [%s](%s)", mark, escapeMarkdown(a.Title), link)
			if a.Source != "" {
				b.WriteString(" · " + a.Source)
			}
			b.WriteString("\n")
		}
		note := b.String()
		change := opentodo.Task{Title: digestTitle(ch, key, s.Now(), len(list))}
		if note != deref(t.Description) {
			change.Description = &note
		}
		if err := c.Change(ctx, task, change); err != nil {
			return err
		}
		if all && ch.Forth && t.CompletedAt == nil {
			if err := c.Complete(ctx, task, s.Now()); err != nil {
				return err
			}
		}
	}
	return nil
}

// digestKey names the day or the ISO week of a digest.
func digestKey(shape string, now time.Time) string {
	now = now.In(time.Local)
	if shape == "week" {
		y, w := now.ISOWeek()
		return fmt.Sprintf("%d-W%02d", y, w)
	}
	return now.Format(time.DateOnly)
}

var months = map[string][12]string{
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"it": {"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"},
	"uk": {"січня", "лютого", "березня", "квітня", "травня", "червня", "липня", "серпня", "вересня", "жовтня", "листопада", "грудня"},
	"ru": {"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"},
}

// digestWords are the words of a digest's title: its head, "week", and one, few and many articles.
var digestWords = map[string][5]string{
	"en": {"To read", "week", "article", "articles", "articles"},
	"it": {"Da leggere", "settimana", "articolo", "articoli", "articoli"},
	"uk": {"Читати", "тиждень", "стаття", "статті", "статей"},
	"ru": {"Прочитать", "неделя", "статья", "статьи", "статей"},
}

// digestTitle is the title of a digest, such as "Da leggere · 21 dicembre · 3 articoli".
func digestTitle(ch otdChoices, key string, now time.Time, count ...int) string {
	language := lang(ch.Lang)
	words := digestWords[language]
	out := words[0] + " · "
	if _, week, ok := strings.Cut(key, "-W"); ok {
		out += words[1] + " " + strings.TrimLeft(week, "0")
	} else if d, err := time.Parse(time.DateOnly, key); err == nil {
		out += fmt.Sprintf("%d %s", d.Day(), months[language][d.Month()-1])
	}
	if len(count) > 0 {
		out += fmt.Sprintf(" · %d %s", count[0], words[2+plural(language, count[0])])
	}
	return out
}

// plural is which form a number takes: 0 for one, 1 for few, 2 for many.
func plural(language string, n int) int {
	if language != "uk" && language != "ru" {
		if n == 1 {
			return 0
		}
		return 2
	}
	switch {
	case n%100 >= 11 && n%100 <= 14:
		return 2
	case n%10 == 1:
		return 0
	case n%10 >= 2 && n%10 <= 4:
		return 1
	}
	return 2
}

var tickedLine = regexp.MustCompile(`(?m)^\s*[-*+]\s+\[[xX]\]\s+\[(?:[^\]\\]|\\.)*\]\(([^)\s]+)\)`)

// tickedLinks lists the links of the ticked items of a digest's note.
func tickedLinks(note string) map[string]bool {
	out := map[string]bool{}
	for _, m := range tickedLine.FindAllStringSubmatch(note, -1) {
		out[m[1]] = true
	}
	return out
}

// escapeMarkdown keeps a title from closing the link it is in.
func escapeMarkdown(s string) string {
	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`, "\n", " ").Replace(s)
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
