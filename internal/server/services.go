package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/services"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The other services what a person keeps goes to by itself (OpenSpec: services). Each has its place in the memory's own
// count of changes, and a pass sends what changed after it, one thing at a time and in order: a stop loses nothing.

const (
	servicesEvery = 2 * time.Minute // long enough that a few highlights in a row are one write
	// servicesTurn is how long a pass goes on before it lets others in: the next service, or a person who disconnects it.
	servicesTurn = 10 * time.Second
	// servicesText is the most bytes of an article that go.
	servicesText = 1 << 20
)

func (s *Server) serviceRoutes() {
	s.handle("GET /api/v1/services", signedIn, s.services)
	s.handle("POST /api/v1/services/{name}/try", signedIn.demoDenied().humansOnly(), s.tryService)
	s.handle("PUT /api/v1/services/{name}", signedIn.demoDenied().humansOnly(), s.connectService)
	s.handle("DELETE /api/v1/services/{name}", signedIn.demoDenied().humansOnly(), s.disconnectService)
	s.handle("PUT /api/v1/services/{name}/choices", signedIn.demoDenied(), s.chooseService)
	s.handle("POST /api/v1/services/{name}/send", signedIn.demoDenied(), s.sendToService)
}

// serviceChoices is what the person chose for a service.
type serviceChoices struct {
	// What is "all" that is kept, or only what is "marked": with a highlight or a note.
	What string `json:"what"`
	// Text sends the text of the article too.
	Text bool `json:"text"`
	// Lang is the language of the words Read writes there.
	Lang string `json:"lang"`
}

var errServiceChoices = &failure{http.StatusBadRequest, "service_choices", `what is "all" or "marked".`}

func (c *serviceChoices) check() error {
	if c.What != "all" && c.What != "marked" {
		return errServiceChoices
	}
	c.Lang = lang(c.Lang)
	return nil
}

func serviceChoicesOf(raw string) serviceChoices {
	c := serviceChoices{What: "all", Text: true, Lang: "en"}
	_ = json.Unmarshal([]byte(raw), &c) // a broken value is the default
	return c
}

// otherView is a service as a person or an agent sees it: never its token, its password or a hook's whole address.
type otherView struct {
	Name      string               `json:"name"`
	Connected bool                 `json:"connected"`
	Account   string               `json:"account,omitempty"` // the workspace, or the name to sign in with
	Address   string               `json:"address,omitempty"` // where things go, to open; of a hook, only its site
	Choices   *serviceChoices      `json:"choices,omitempty"`
	Sent      int                  `json:"sent"`
	Waiting   int                  `json:"waiting"`
	Refused   []store.RefusedThing `json:"refused"`
	CheckedAt *time.Time           `json:"checkedAt,omitempty"`
	Why       string               `json:"why,omitempty"` // of what stopped the last pass: a word the app knows
	Problem   string               `json:"problem,omitempty"`
}

func (s *Server) serviceViewOf(ctx context.Context, name string) (otherView, error) {
	v := otherView{Name: name, Refused: []store.RefusedThing{}}
	c, err := s.Store.Service(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return v, nil
	} else if err != nil {
		return v, err
	}
	ch := serviceChoicesOf(c.Choices)
	v.Connected, v.Account, v.Choices, v.Why, v.Problem = true, c.Account, &ch, c.Problem, serviceProblems[c.Problem]
	switch name {
	case services.NotionName:
		var db services.Database
		_ = json.Unmarshal([]byte(c.Place), &db)
		if u, err := url.Parse(db.URL); err == nil && u.Scheme == "https" {
			v.Address = u.String()
		}
	case services.FolderName:
		v.Address = c.Address
	case services.HookName:
		if u, err := url.Parse(c.Address); err == nil { // the rest of it is often the only secret of the receiver
			v.Address = u.Scheme + "://" + u.Host
		}
	}
	if !c.CheckedAt.IsZero() {
		at := c.CheckedAt.UTC()
		v.CheckedAt = &at
	}
	if v.Sent, err = s.Store.ServiceSent(ctx, name); err != nil {
		return v, err
	}
	if v.Waiting, err = s.Store.ChangedCount(ctx, c.Cursor, ch.What == "marked"); err != nil {
		return v, err
	}
	v.Refused, err = s.Store.ServiceRefused(ctx, name, 5)
	return v, err
}

func (s *Server) servicesOf(ctx context.Context) (map[string]any, error) {
	list := []otherView{}
	for _, name := range services.Names {
		v, err := s.serviceViewOf(ctx, name)
		if err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return map[string]any{"services": list}, nil
}

func (s *Server) services(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.servicesOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// serviceProblems says what went wrong with a service, by the word the app knows it by.
var serviceProblems = map[string]string{
	"token":       "It refused the token or the password: make a new one there and connect it again in Settings › Other services.",
	"rights":      "Its token or its user may not write there.",
	"address":     "This does not look like the address of such a service.",
	"private":     "This server does not reach addresses on a private network. Its owner can allow it with OTR_ALLOW_PRIVATE.",
	"place":       "The place where things went is no longer there. Disconnect it and connect it again.",
	"busy":        "It asked to wait. Read goes on by itself.",
	"unreachable": "It could not be reached. Read tries again by itself.",
}

func serviceWhy(err error) string {
	switch {
	case errors.Is(err, services.ErrToken):
		return "token"
	case errors.Is(err, services.ErrRights):
		return "rights"
	case errors.Is(err, services.ErrAddress):
		return "address"
	case errors.Is(err, outbound.ErrRefused):
		return "private"
	case errors.Is(err, services.ErrPlace):
		return "place"
	case errors.Is(err, services.ErrBusy):
		return "busy"
	}
	return "unreachable"
}

// otherInput connects a service. A secret left out keeps the one saved, for the same place.
type otherInput struct {
	Address string          `json:"address"` // of the folder or the hook
	User    string          `json:"user"`    // of the folder
	Secret  *string         `json:"secret"`  // Notion's token, or the folder's password
	Page    string          `json:"page"`    // of Notion, where the database goes: an id, or "workspace"
	Before  bool            `json:"before"`  // what was kept until now goes too
	Choices *serviceChoices `json:"choices"`
}

// serviceTried is what trying a service found.
type serviceTried struct {
	OK      bool            `json:"ok"`
	Account string          `json:"account,omitempty"`
	Pages   []services.Page `json:"pages,omitempty"` // of Notion, where the database can go
	Why     string          `json:"why,omitempty"`
	Problem string          `json:"problem,omitempty"`
}

var errNoService = &failure{http.StatusNotFound, "not_found", "The services are notion, folder and hook."}
var errNotConnected = &failure{http.StatusConflict, "service_not_connected", "Connect it first, in Settings › Other services."}

func (s *Server) serviceNamed(r *http.Request) (string, error) {
	name := r.PathValue("name")
	if !slices.Contains(services.Names, name) {
		return "", errNoService
	}
	return name, nil
}

// serviceTry tries what a person wrote, and completes c with it. Nothing is made in the service.
func (s *Server) serviceTry(ctx context.Context, c *store.Service, in otherInput) (t serviceTried, err error) {
	switch c.Name {
	case services.NotionName:
		n := s.notion(c)
		t.Account, t.Pages, err = n.Account(ctx)
		c.Account = t.Account
	case services.FolderName:
		var f *services.Folder
		if f, err = services.NewFolder(s.Client, in.Address, in.User, c.Secret); err == nil {
			c.Address, c.Account, t.Account = f.Address(), in.User, in.User
			if err = f.Ready(ctx); errors.Is(err, services.ErrPlace) {
				err = nil // it is made on connecting
			}
		}
	case services.HookName:
		if c.Address, err = services.CheckHook(s.Client, in.Address); err == nil {
			var h *services.Hook
			if h, err = s.hook(ctx, c); err == nil {
				err = h.Try(ctx)
			}
		}
	}
	return t, err
}

// serviceAsked is the service a request is about, as it would be saved: with the secret it has when none was given.
func (s *Server) serviceAsked(ctx context.Context, name string, in otherInput) (c, old *store.Service, err error) {
	old, err = s.Store.Service(ctx, name)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, nil, err
	}
	c = &store.Service{Name: name}
	if in.Secret != nil {
		c.Secret = strings.TrimSpace(*in.Secret)
	} else if old != nil && sameFolder(name, old, in) {
		c.Secret = old.Secret
	}
	return c, old, nil
}

// sameFolder keeps a saved password from going to another address.
func sameFolder(name string, old *store.Service, in otherInput) bool {
	return name != services.FolderName || strings.TrimRight(strings.TrimSpace(in.Address), "/") == strings.TrimRight(old.Address, "/")
}

func (s *Server) tryService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	name, err := s.serviceNamed(r)
	if err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	var in otherInput
	if err := read(r, &in); err != nil {
		return err
	}
	c, _, err := s.serviceAsked(r.Context(), name, in)
	if err != nil {
		return err
	}
	t, err := s.serviceTry(r.Context(), c, in)
	if err != nil {
		why := serviceWhy(err)
		t = serviceTried{Why: why, Problem: serviceProblems[why]}
	}
	t.OK = err == nil
	s.answer(w, http.StatusOK, t)
	return nil
}

func (s *Server) connectService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	name, err := s.serviceNamed(r)
	if err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	var in otherInput
	if err := read(r, &in); err != nil {
		return err
	}
	if in.Choices != nil {
		if err := in.Choices.check(); err != nil {
			return err
		}
	}
	s.servicesMu.Lock()
	defer s.servicesMu.Unlock()
	ctx := r.Context()
	c, old, err := s.serviceAsked(ctx, name, in)
	if err != nil {
		return err
	}
	if _, err := s.serviceTry(ctx, c, in); err != nil {
		return serviceFailure(err)
	}
	fresh := old == nil || old.Address != c.Address
	ch := serviceChoicesOf("")
	if in.Choices != nil {
		ch = *in.Choices
	} else if old != nil {
		ch = serviceChoicesOf(old.Choices)
	}
	switch name {
	case services.NotionName:
		n := s.notion(c)
		if old != nil && in.Page == "" { // a new token for the same database
			c.Place, fresh = old.Place, false
			_ = json.Unmarshal([]byte(c.Place), &n.DB)
			err = n.Ready(ctx)
		} else {
			fresh = true
			n.Words = services.WordsIn(ch.Lang)
			if in.Page == "" {
				return errNoPage
			}
			if n.DB, err = n.Make(ctx, in.Page); err == nil {
				var raw []byte
				raw, err = json.Marshal(n.DB)
				c.Place = string(raw)
			}
		}
	case services.FolderName:
		var f *services.Folder
		if f, err = services.NewFolder(s.Client, c.Address, c.Account, c.Secret); err == nil {
			err = f.Open(ctx)
		}
	}
	if err != nil {
		return serviceFailure(err)
	}
	if !in.Before {
		if c.Start, err = s.Store.MemoryCursor(ctx); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		return err
	}
	c.Choices = string(raw)
	if err := s.Store.ConnectService(ctx, *c, fresh); err != nil {
		return err
	}
	s.wakeServices()
	v, err := s.serviceViewOf(ctx, name)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

var errNoPage = &failure{http.StatusBadRequest, "service_page", "Say in which page of Notion the database goes."}

func serviceFailure(err error) error {
	why := serviceWhy(err)
	return &failure{http.StatusBadRequest, "service_" + why, serviceProblems[why]}
}

func (s *Server) disconnectService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	name, err := s.serviceNamed(r)
	if err != nil {
		return err
	}
	s.servicesMu.Lock()
	defer s.servicesMu.Unlock()
	if err := s.Store.DisconnectService(r.Context(), name); err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) chooseService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	name, err := s.serviceNamed(r)
	if err != nil {
		return err
	}
	var in struct {
		What *string `json:"what"`
		Text *bool   `json:"text"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	v, err := s.setServiceChoices(r.Context(), name, in.What, in.Text)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// setServiceChoices changes what is named; the rest stays as it is.
func (s *Server) setServiceChoices(ctx context.Context, name string, what *string, text *bool) (v otherView, err error) {
	if !slices.Contains(services.Names, name) {
		return v, errNoService
	}
	s.servicesMu.Lock()
	defer s.servicesMu.Unlock()
	c, err := s.Store.Service(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return v, errNotConnected
	} else if err != nil {
		return v, err
	}
	ch := serviceChoicesOf(c.Choices)
	if what != nil {
		ch.What = *what
	}
	if text != nil {
		ch.Text = *text
	}
	if err := ch.check(); err != nil {
		return v, err
	}
	raw, err := json.Marshal(ch)
	if err != nil {
		return v, err
	}
	if err := s.Store.ChooseService(ctx, name, string(raw)); err != nil {
		return v, err
	}
	s.wakeServices()
	return s.serviceViewOf(ctx, name)
}

func (s *Server) sendToService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	name, err := s.serviceNamed(r)
	if err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	v, err := s.sendNow(r.Context(), name)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// sendNow does one turn of a pass, and leaves the rest to the background.
func (s *Server) sendNow(ctx context.Context, name string) (v otherView, err error) {
	if !slices.Contains(services.Names, name) {
		return v, errNoService
	}
	if _, err := s.Store.Service(ctx, name); errors.Is(err, store.ErrNotFound) {
		return v, errNotConnected
	}
	if more, err := s.servicePass(ctx, name); err != nil {
		return v, err
	} else if more {
		s.wakeServices()
	}
	return s.serviceViewOf(ctx, name)
}

// --- The work in the background. ---

func (s *Server) wakeServices() {
	select {
	case s.servicesWake <- struct{}{}:
	default:
	}
}

// sender sends what changed to each connected service, every servicesEvery and at once when something was chosen.
func (s *Server) sender(ctx context.Context) {
	tick := time.NewTicker(servicesEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobServices, s.sendToAll); err != nil && ctx.Err() == nil {
			s.Log.Warn("sending to other services", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.servicesWake:
		}
	}
}

// sendToAll goes round the services, a turn each, until none has more to send.
func (s *Server) sendToAll(ctx context.Context) error {
	left := services.Names
	for len(left) > 0 && ctx.Err() == nil {
		var next []string
		for _, name := range left {
			more, err := s.servicePass(ctx, name)
			if err != nil {
				return err
			}
			if more {
				next = append(next, name)
			}
		}
		left = next
	}
	return nil
}

func (s *Server) notion(c *store.Service) *services.Notion {
	n := &services.Notion{Out: s.Client, Base: services.NotionAPI, Token: c.Secret, Words: services.WordsIn(serviceChoicesOf(c.Choices).Lang)}
	if s.notionAPI != "" { // a test's
		n.Base, n.Pace = s.notionAPI, time.Millisecond
	}
	_ = json.Unmarshal([]byte(c.Place), &n.DB) // empty before it is connected
	return n
}

func (s *Server) hook(ctx context.Context, c *store.Service) (*services.Hook, error) {
	key, err := s.Store.Key(ctx, hookKeyName)
	if err != nil {
		return nil, err
	}
	return &services.Hook{Out: s.Client, URL: c.Address, Now: s.Now,
		Sign: func(id string, at time.Time, body []byte) string { return signHook(key, id, at, body) }}, nil
}

// serviceOf reaches a connected service.
func (s *Server) serviceOf(ctx context.Context, c *store.Service) (services.Service, error) {
	switch c.Name {
	case services.NotionName:
		return s.notion(c), nil
	case services.FolderName:
		return services.NewFolder(s.Client, c.Address, c.Account, c.Secret)
	}
	return s.hook(ctx, c)
}

// servicePass sends what changed to one service for at most servicesTurn, and says whether there is more. What went
// wrong with the service is noted on it, not returned: only the store's own errors are.
func (s *Server) servicePass(ctx context.Context, name string) (more bool, err error) {
	s.servicesMu.Lock()
	defer s.servicesMu.Unlock()
	c, err := s.Store.Service(ctx, name)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	ch := serviceChoicesOf(c.Choices)
	waiting, err := s.Store.ChangedCount(ctx, c.Cursor, ch.What == "marked")
	if err != nil {
		return false, err
	}
	gone, err := s.Store.ServiceForgotten(ctx, name, 100)
	if err != nil {
		return false, err
	}
	if waiting+len(gone) == 0 && c.Problem == "" {
		return false, s.Store.ServiceChecked(ctx, name, s.Now(), "")
	}

	to, err := s.serviceOf(ctx, c)
	if err == nil {
		err = to.Ready(ctx)
	}
	if err != nil {
		return false, s.serviceStopped(ctx, name, err)
	}
	for _, id := range gone {
		if err := to.Forgotten(ctx, id); err != nil {
			return false, s.serviceStopped(ctx, name, err)
		}
		if err := s.Store.ForgetServiceThing(ctx, name, id); err != nil {
			return false, err
		}
	}
	until := time.Now().Add(servicesTurn)
	// held is a thing the service failed on. Nothing goes past it until another does: then it is that thing, not the service,
	// and it waits no longer.
	var held *services.Thing
	var heldBy error
	for cursor := c.Cursor; ; {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if time.Now().After(until) {
			return true, s.Store.ServiceChecked(ctx, name, s.Now(), "")
		}
		e, at, err := s.Store.ChangedKept(ctx, cursor, ch.What == "marked")
		if errors.Is(err, store.ErrNotFound) {
			if held != nil {
				return false, s.serviceStopped(ctx, name, heldBy)
			}
			return false, s.Store.ServiceChecked(ctx, name, s.Now(), "")
		} else if err != nil {
			return false, err
		}
		t := s.serviceThing(ctx, e, ch)
		asked, stop, err := s.sendThing(ctx, to, name, t, false)
		if err != nil {
			return false, err
		}
		var failed *services.Failed
		if held == nil && errors.As(stop, &failed) {
			held, heldBy, cursor = &t, stop, at
			continue
		}
		if stop == nil && asked && held != nil {
			_, stop, err = s.sendThing(ctx, to, name, *held, true)
			if err != nil {
				return false, err
			}
			held = nil
		}
		if stop != nil {
			return false, s.serviceStopped(ctx, name, stop)
		}
		if held != nil { // what was there already says nothing of the service
			cursor = at
			continue
		}
		if err := s.Store.ServiceSeen(ctx, name, at); err != nil {
			return false, err
		}
		cursor = at
	}
}

func (s *Server) serviceStopped(ctx context.Context, name string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	why := serviceWhy(err)
	if why == "unreachable" {
		s.Log.Info("a service could not be reached", "service", name, "error", shortError(err))
	}
	return s.Store.ServiceChecked(ctx, name, s.Now(), why)
}

// sendThing sends one thing and notes where it went. stop is what is wrong with the whole service, so that the thing
// waits; what is wrong with the thing alone is noted on it, and with last also an error of the service's own. asked says
// whether the service was asked at all.
func (s *Server) sendThing(ctx context.Context, to services.Service, name string, t services.Thing, last bool) (asked bool, stop, err error) {
	sum := t.Sum()
	known, err := s.Store.ServiceThing(ctx, name, t.ID)
	var was *services.Sent
	switch {
	case errors.Is(err, store.ErrNotFound):
		// Noted before it is sent: if the answer is lost, the next pass looks for it there instead of sending it twice.
		if err := s.Store.SetServiceThing(ctx, name, t.ID, store.ServiceThing{}, s.Now()); err != nil {
			return false, nil, err
		}
	case err != nil:
		return false, nil, err
	case known.Removed, known.Sum == sum:
		return false, nil, nil
	default:
		was = &services.Sent{Ref: known.Ref, Stamp: known.Stamp, Marks: known.Marks}
	}
	sent, err := to.Put(ctx, t, was)
	var no *services.Refused
	var failed *services.Failed
	next := store.ServiceThing{Ref: sent.Ref, Stamp: sent.Stamp, Marks: sent.Marks, Sum: sum}
	switch {
	case err == nil:
	case errors.Is(err, services.ErrRemoved):
		next.Removed = true
	case errors.As(err, &no):
		next = known
		next.Sum, next.Refused = sum, no.Why
		if next.Refused == "" {
			next.Refused = "refused"
		}
	case last && errors.As(err, &failed):
		next = known
		next.Sum, next.Refused = sum, failed.Error()
	default:
		return true, err, nil
	}
	return true, nil, s.Store.SetServiceThing(ctx, name, t.ID, next, s.Now())
}

// serviceThing is a kept thing as it goes, with its text when the person chose so.
func (s *Server) serviceThing(ctx context.Context, e store.Exported, ch serviceChoices) services.Thing {
	t := thingOf(e, s.address(ctx))
	switch {
	case !ch.Text, e.OnlyHighlights: // a book's text is its highlights
	case e.Content != "":
		t.Text = content.Markdown(e.Content, servicesText)
	default:
		t.Text = content.MarkdownLines(content.Shorten(e.Text, servicesText/4))
	}
	return t
}

func thingOf(e store.Exported, address string) services.Thing {
	t := services.Thing{ID: e.ID, Title: e.Title, URL: e.URL, Read: address + "/memory?kept=" + strconv.FormatInt(e.ID, 10), Author: e.Author, Source: e.Source,
		Category: e.Category, Published: e.Published, KeptAt: e.KeptAt, Note: e.Note, Highlights: []services.Highlight{}}
	for _, m := range e.Marks {
		t.Highlights = append(t.Highlights, services.Highlight{ID: m.ID, Quote: m.Quote, Note: m.Note})
	}
	return t
}
