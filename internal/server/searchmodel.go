package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What makes the vectors of an instance (OpenSpec change semantic-search): the model built into Read, which needs
// nothing; an embedding model the owner runs or pays for (Ollama, or any server that speaks the OpenAI protocol); or
// the words alone. Each instance chooses for itself. When the choice changes, every vector is made again by the new
// model, in the background, and searchView says how far it got.
func (s *Server) searchModelRoutes() {
	s.handle("GET /api/v1/search", signedIn, s.searchModel)
	// An agent may switch between the built-in model and words, which send nothing anywhere; an address to send
	// articles to is chosen by a person in the app.
	s.handle("PUT /api/v1/search", signedIn.demoDenied(), s.setSearchModel)
	s.handle("POST /api/v1/search/try", signedIn.demoDenied().humansOnly(), s.trySearchModel)
}

// The choices.
const (
	useBuiltin  = "builtin"
	useExternal = "external"
	useWords    = "words"
)

const searchSetting = "search"

// searchConfig is the owner's choice. The external model's key is in the AI's secrets file (store.AIEmbedKey).
type searchConfig struct {
	Use   string `json:"use"`
	URL   string `json:"url,omitempty"`
	Model string `json:"model,omitempty"`
	Key   string `json:"-"`
}

// loadSearch reads the choice. Before it could be made, an embedding model was part of the AI's settings: that one is
// still used until the owner chooses.
func (s *Server) loadSearch(ctx context.Context) (searchConfig, error) {
	var c searchConfig
	raw, err := s.Store.Setting(ctx, searchSetting)
	switch {
	case errors.Is(err, store.ErrNotFound):
		old, ok, err := s.loadAI(ctx)
		if err != nil || !ok || old.EmbedModel == "" || s.Demo {
			return searchConfig{Use: useBuiltin}, err
		}
		e := old.EmbedConfig()
		return searchConfig{Use: useExternal, URL: e.URL, Model: e.Model, Key: e.Key}, nil
	case err != nil:
		return c, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, err
	}
	if c.Use == useExternal {
		if _, c.Key, err = s.Store.AIKeys(); err != nil {
			return c, err
		}
	}
	return c, nil
}

// embedder makes the vectors as the owner chose; the built-in model when the choice cannot be read.
func (s *Server) embedder(ctx context.Context) embed.Embedder {
	c, err := s.loadSearch(ctx)
	if err != nil {
		s.Log.Warn("reading the search model", "error", err)
		return embed.Builtin{}
	}
	switch c.Use {
	case useWords:
		return embed.Words{}
	case useExternal:
		e, err := embed.NewRemote(embed.Config{URL: c.URL, Model: c.Model, Key: c.Key}, s.ModelHTTP)
		if err != nil {
			return embed.Builtin{}
		}
		return e
	}
	return embed.Builtin{}
}

// progress says how many of the articles searched, and of the things kept, have vectors of the model.
type progress struct {
	Done int `json:"done"`
	All  int `json:"all"`
}

type searchView struct {
	Use   string `json:"use"`
	Model string `json:"model,omitempty"`
	// URL and HasKey are for the app's settings: an agent and the demo are not told.
	URL    string `json:"url,omitempty"`
	HasKey bool   `json:"hasKey,omitempty"`
	// Name names the vectors: they are redone when it changes.
	Name     string   `json:"name"`
	Articles progress `json:"articles"`
	Kept     progress `json:"kept"`
	// Days is how far back articles are searched by meaning; what is kept and saved is, always.
	Days int `json:"days"`
}

func (s *Server) searchStatus(ctx context.Context, address bool) (searchView, error) {
	c, err := s.loadSearch(ctx)
	if err != nil {
		return searchView{}, err
	}
	e := s.embedder(ctx)
	v := searchView{Use: c.Use, Name: e.Name(), Days: vecDays}
	if c.Use == useExternal {
		v.Model = c.Model
		if address {
			v.URL, v.HasKey = c.URL, c.Key != ""
		}
	}
	if v.Articles.Done, v.Articles.All, err = s.Store.VectorCounts(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return v, err
	}
	v.Kept.Done, v.Kept.All, err = s.Store.KeptCounts(ctx, e.Name())
	return v, err
}

func (s *Server) searchModel(w http.ResponseWriter, r *http.Request, v *visitor) error {
	view, err := s.searchStatus(r.Context(), !s.Demo)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

var (
	errSearchModel = &failure{http.StatusBadRequest, "search_model",
		"Choose builtin, words, or external with the address (http or https) and the name of an embedding model."}
	errSearchAgent = &failure{http.StatusForbidden, "humans_only",
		"An agent can choose the built-in model or words; an external model, which articles are sent to, is chosen in the app."}
)

// searchInput is what the owner sends. A key left out keeps the one saved for the same address; "" removes it.
type searchInput struct {
	Use   string  `json:"use"`
	URL   string  `json:"url"`
	Model string  `json:"model"`
	Key   *string `json:"key"`
}

func (in searchInput) config(old searchConfig) (searchConfig, error) {
	c := searchConfig{Use: strings.TrimSpace(in.Use)}
	switch c.Use {
	case useBuiltin, useWords:
		return c, nil
	case useExternal:
	default:
		return c, errSearchModel
	}
	c.URL, c.Model = strings.TrimRight(strings.TrimSpace(in.URL), "/"), strings.TrimSpace(in.Model)
	switch {
	case in.Key != nil:
		c.Key = strings.TrimSpace(*in.Key)
	case old.Use == useExternal && old.URL == c.URL:
		c.Key = old.Key
	}
	if _, err := embed.NewRemote(embed.Config{URL: c.URL, Model: c.Model, Key: c.Key}, nil); err != nil {
		return c, errSearchModel
	}
	return c, nil
}

func (s *Server) setSearchModel(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in searchInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, err := s.loadSearch(r.Context())
	if err != nil {
		return err
	}
	c, err := in.config(old)
	if err != nil {
		return err
	}
	if v.token && c.Use == useExternal && (old.Use != useExternal || c.URL != old.URL || c.Model != old.Model || in.Key != nil) {
		return errSearchAgent
	}
	if err := s.saveSearch(r.Context(), c); err != nil {
		return err
	}
	s.wakeVectors() // the vectors of the new model are made from now
	view, err := s.searchStatus(r.Context(), true)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

func (s *Server) saveSearch(ctx context.Context, c searchConfig) error {
	key := ""
	if c.Use == useExternal {
		key = c.Key
	}
	if err := s.Store.SetEmbedKey(key); err != nil {
		return err
	}
	c.Key = ""
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, searchSetting, raw)
}

// keepSearch saves the search model in use as the owner's choice when they never made one: an embedding model set up
// with the AI, as before the choice had a setting of its own, stays when the AI's settings change.
func (s *Server) keepSearch(ctx context.Context) error {
	if _, err := s.Store.Setting(ctx, searchSetting); !errors.Is(err, store.ErrNotFound) {
		return err
	}
	c, err := s.loadSearch(ctx)
	if err != nil {
		return err
	}
	return s.saveSearch(ctx, c)
}

// trySearchModel makes one vector with the model sent, saved or not, and says what came back.
func (s *Server) trySearchModel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in searchInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, err := s.loadSearch(r.Context())
	if err != nil {
		return err
	}
	c, err := in.config(old)
	if err != nil {
		return err
	}
	var e embed.Embedder = embed.Builtin{}
	out := tried{Model: c.Use}
	switch c.Use {
	case useWords:
		e = embed.Words{}
	case useExternal:
		out.Model = c.Model
		if e, err = embed.NewRemote(embed.Config{URL: c.URL, Model: c.Model, Key: c.Key}, s.ModelHTTP); err != nil {
			out.failed(err)
			s.answer(w, http.StatusOK, out)
			return nil
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	if got, err := e.Embed(ctx, []string{"OpenTodo Read"}); err != nil {
		out.failed(err)
	} else {
		out.OK, out.Dims = true, len(got[0])
	}
	s.answer(w, http.StatusOK, out)
	return nil
}
