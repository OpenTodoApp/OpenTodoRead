package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/themes"
)

// How the app looks (OpenSpec capability themes): the mode, a theme for light and one for dark, the accent, and the
// person's own themes. The themes are OpenTodo's documents; the app turns them into colours, the server only checks them.
func (s *Server) appearanceRoutes() {
	s.handle("GET /api/v1/appearance", signedIn, s.appearance)
	s.handle("PATCH /api/v1/appearance", signedIn, s.setAppearance)
	s.handle("POST /api/v1/appearance/themes", signedIn, s.addTheme)
	s.handle("DELETE /api/v1/appearance/themes/{id}", signedIn, s.removeTheme)
}

// The switches kept beside the look, and what each is until the person says otherwise.
const (
	sidebarFoldersSetting = "sidebar_folders" // off
	fiveAtATimeSetting    = "five_at_a_time"  // on
	suggestionsSetting    = "suggestions"     // on
	readAtEndSetting      = "read_at_end"     // on
	fiveFirstSetting      = "five_first"      // on
	newsOnceSetting       = "news_once"       // on
	advanceSetting        = "advance"         // on
	readOnNextSetting     = "read_on_next"    // off
)

// shows reads one of those switches.
func (s *Server) shows(ctx context.Context, setting string, first bool) (bool, error) {
	v, err := s.Store.Setting(ctx, setting)
	if errors.Is(err, store.ErrNotFound) {
		return first, nil
	}
	return string(v) == "true", err
}

// newsOnce says whether the lists show each piece of news once.
func (s *Server) newsOnce(ctx context.Context) (bool, error) {
	return s.shows(ctx, newsOnceSetting, true)
}

// listOnce lists what q asks for, each piece of news once unless the person wants every article.
func (s *Server) listOnce(ctx context.Context, q store.Query) (list []store.Item, err error) {
	if q.Once, err = s.newsOnce(ctx); err != nil {
		return nil, err
	}
	return s.Store.Items(ctx, q)
}

// followed is what the person follows, with how many unread articles the lists show of each.
func (s *Server) followed(ctx context.Context) ([]store.Subscription, error) {
	once, err := s.newsOnce(ctx)
	if err != nil {
		return nil, err
	}
	if once {
		return s.Store.SubscriptionsOnce(ctx, s.Now())
	}
	return s.Store.Subscriptions(ctx, s.Now())
}

type themeView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Author string `json:"author"`
	Kind   string `json:"kind"`
	// Theme is the document of a theme of the person's own; the app has the others.
	Theme json.RawMessage `json:"theme,omitempty"`
}

type appearanceView struct {
	Mode  string `json:"mode"`
	Light string `json:"light"`
	Dark  string `json:"dark"`
	// Accent is the person's own, #rrggbb; empty is each theme's.
	Accent string `json:"accent"`
	// SidebarFolders is whether the sidebar lists the folders and sources with their unread counts.
	SidebarFolders bool `json:"sidebarFolders"`
	// FiveAtATime is whether the lists to read stop every five articles.
	FiveAtATime bool `json:"fiveAtATime"`
	// Suggestions is whether the app proposes rules, and more or fewer of a source, above a list.
	Suggestions bool `json:"suggestions"`
	// ReadAtEnd is whether an article is marked read when its end is reached; else only the person says so.
	ReadAtEnd bool `json:"readAtEnd"`
	// FiveFirst is whether the app opens on Today, with its five; else on every unread article, by date.
	FiveFirst bool `json:"fiveFirst"`
	// NewsOnce is whether a list has one row for each piece of news, with what other sources say of it as its versions.
	NewsOnce bool `json:"newsOnce"`
	// WelcomeBack is whether, after days away, the five are chosen from all of them.
	WelcomeBack bool `json:"welcomeBack"`
	// Advance is whether saying Read, Later or Skip in an article opens the next one; else the app goes back to the list.
	Advance bool `json:"advance"`
	// ReadOnNext is whether going on to the next article marks read the one that was open.
	ReadOnNext bool `json:"readOnNext"`
	// Keys are the keyboard shortcuts the person changed, by what they do, each with the keys that do it: none turns it
	// off. The app has the others.
	Keys   ownKeys     `json:"keys"`
	Themes []themeView `json:"themes"`
}

func (s *Server) appearanceOf(ctx context.Context) (appearanceView, error) {
	a, own, err := s.Store.Appearance(ctx)
	if err != nil {
		return appearanceView{}, err
	}
	out := appearanceView{Mode: a.Mode, Light: cmp.Or(a.Light, "builtin:opentodo-light"), Dark: cmp.Or(a.Dark, "builtin:opentodo-dark"), Accent: a.Accent}
	if out.SidebarFolders, err = s.shows(ctx, sidebarFoldersSetting, false); err != nil {
		return appearanceView{}, err
	}
	if out.FiveAtATime, err = s.shows(ctx, fiveAtATimeSetting, true); err != nil {
		return appearanceView{}, err
	}
	if out.Suggestions, err = s.shows(ctx, suggestionsSetting, true); err != nil {
		return appearanceView{}, err
	}
	if out.ReadAtEnd, err = s.shows(ctx, readAtEndSetting, true); err != nil {
		return appearanceView{}, err
	}
	if out.FiveFirst, err = s.shows(ctx, fiveFirstSetting, true); err != nil {
		return appearanceView{}, err
	}
	if out.NewsOnce, err = s.newsOnce(ctx); err != nil {
		return appearanceView{}, err
	}
	if out.WelcomeBack, err = s.shows(ctx, welcomeBackSetting, true); err != nil {
		return appearanceView{}, err
	}
	if out.Advance, err = s.shows(ctx, advanceSetting, true); err != nil {
		return appearanceView{}, err
	}
	if out.ReadOnNext, err = s.shows(ctx, readOnNextSetting, false); err != nil {
		return appearanceView{}, err
	}
	if out.Keys, err = s.ownKeys(ctx); err != nil {
		return appearanceView{}, err
	}
	for _, t := range themes.Builtin {
		out.Themes = append(out.Themes, themeView{"builtin:" + t.ID, t.Name, t.Author, t.Kind, nil})
	}
	for _, t := range own {
		out.Themes = append(out.Themes, themeView{"user:" + t.ID, t.Name, t.Author, t.Kind, t.Doc})
	}
	return out, nil
}

func (s *Server) appearance(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	out, err := s.appearanceOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

var (
	errThemeChoice = &failure{http.StatusBadRequest, "theme", "The mode is system, light or dark; light and dark are each the id of a theme of that side."}
	errAccent      = &failure{http.StatusBadRequest, "accent", "The accent is a colour as #rrggbb, or empty for the theme's own."}
	errThemes      = &failure{http.StatusConflict, "themes", fmt.Sprintf("You have %d themes. Remove one to add another.", store.MaxThemes)}
)

// look changes what is given and leaves the rest.
type look struct {
	Mode   *string `json:"mode"`
	Light  *string `json:"light"`
	Dark   *string `json:"dark"`
	Accent *string `json:"accent"`

	SidebarFolders *bool `json:"sidebarFolders"`
	FiveAtATime    *bool `json:"fiveAtATime"`
	Suggestions    *bool `json:"suggestions"`
	ReadAtEnd      *bool `json:"readAtEnd"`
	FiveFirst      *bool `json:"fiveFirst"`
	NewsOnce       *bool `json:"newsOnce"`
	WelcomeBack    *bool `json:"welcomeBack"`
	Advance        *bool `json:"advance"`
	ReadOnNext     *bool `json:"readOnNext"`
	// Keys replaces the shortcuts the person changed; empty goes back to the app's own.
	Keys *ownKeys `json:"keys"`
}

func (s *Server) change(ctx context.Context, in look) (appearanceView, error) {
	a, _, err := s.Store.Appearance(ctx)
	if err != nil {
		return appearanceView{}, err
	}
	if in.Keys != nil && !in.Keys.valid() {
		return appearanceView{}, errKeys
	}
	for to, v := range map[*string]*string{&a.Mode: in.Mode, &a.Light: in.Light, &a.Dark: in.Dark, &a.Accent: in.Accent} {
		if v != nil {
			*to = *v
		}
	}
	if err := s.Store.SetAppearance(ctx, a); errors.Is(err, store.ErrTheme) {
		return appearanceView{}, errThemeChoice
	} else if errors.Is(err, store.ErrAccent) {
		return appearanceView{}, errAccent
	} else if err != nil {
		return appearanceView{}, err
	}
	for setting, on := range map[string]*bool{sidebarFoldersSetting: in.SidebarFolders, fiveAtATimeSetting: in.FiveAtATime, suggestionsSetting: in.Suggestions, readAtEndSetting: in.ReadAtEnd, fiveFirstSetting: in.FiveFirst, newsOnceSetting: in.NewsOnce, welcomeBackSetting: in.WelcomeBack, advanceSetting: in.Advance, readOnNextSetting: in.ReadOnNext} {
		if on == nil {
			continue
		}
		if err := s.Store.SetSetting(ctx, setting, strconv.AppendBool(nil, *on)); err != nil {
			return appearanceView{}, err
		}
	}
	if in.Keys != nil {
		raw, err := json.Marshal(*in.Keys)
		if err != nil {
			return appearanceView{}, err
		}
		if err := s.Store.SetSetting(ctx, keysSetting, raw); err != nil {
			return appearanceView{}, err
		}
	}
	return s.appearanceOf(ctx)
}

func (s *Server) setAppearance(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in look
	if err := read(r, &in); err != nil {
		return err
	}
	out, err := s.change(r.Context(), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

type added struct {
	ID string `json:"id"`
	appearanceView
}

// add keeps a theme and, when use says so, chooses it for its side.
func (s *Server) add(ctx context.Context, doc json.RawMessage, use bool) (added, error) {
	id, err := s.Store.AddTheme(ctx, doc, s.Now())
	if bad, ok := errors.AsType[*themes.Error](err); ok {
		return added{}, notATheme(bad)
	}
	if errors.Is(err, store.ErrThemes) {
		return added{}, errThemes
	}
	if err != nil {
		return added{}, err
	}
	id = "user:" + id
	out, err := s.appearanceOf(ctx)
	if err != nil || !use {
		return added{id, out}, err
	}
	in := look{Light: &id}
	for _, t := range out.Themes {
		if t.ID == id && t.Kind == "dark" {
			in = look{Dark: &id}
		}
	}
	out, err = s.change(ctx, in)
	return added{id, out}, err
}

func notATheme(e *themes.Error) error {
	switch e.Code {
	case "size":
		return &failure{http.StatusBadRequest, "not_a_theme", "A theme is at most 16 KB."}
	case themes.ErrNewer:
		return &failure{http.StatusBadRequest, "not_a_theme", "This theme is from a newer OpenTodo than this server knows."}
	case "json", "version":
		return &failure{http.StatusBadRequest, "not_a_theme", "This is not an OpenTodo theme."}
	}
	return &failure{http.StatusBadRequest, "not_a_theme", fmt.Sprintf("This is not an OpenTodo theme: look at %q.", e.Path)}
}

func (s *Server) addTheme(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Theme json.RawMessage `json:"theme"`
		Use   bool            `json:"use"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	out, err := s.add(r.Context(), in.Theme, in.Use)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, out)
	return nil
}

// dropTheme removes a theme of the person's own.
func (s *Server) dropTheme(ctx context.Context, id string) (appearanceView, error) {
	if err := s.Store.RemoveTheme(ctx, strings.TrimPrefix(id, "user:")); errors.Is(err, store.ErrNotFound) {
		return appearanceView{}, errNotFound
	} else if err != nil {
		return appearanceView{}, err
	}
	return s.appearanceOf(ctx)
}

func (s *Server) removeTheme(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	out, err := s.dropTheme(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}
