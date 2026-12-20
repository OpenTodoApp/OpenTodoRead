package server

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// An edition is what arrived unread since the person last finished one: stories first, the news most sources cover, then
// the rest, up to editionMost. It ends: finishing it marks what it showed read, and the next one starts from there.
const (
	editionMost  = 15
	editionDays  = 3  // an edition never reaches further back
	editionFirst = 24 // hours of the first edition, before any was finished
)

type storyView struct {
	Story   int64      `json:"story,omitempty"`
	Lead    itemView   `json:"lead"`
	Also    []itemView `json:"also"`
	Sources int        `json:"sources"`
}

type editionView struct {
	Since   string      `json:"since"`
	Stories []storyView `json:"stories"`
	// More is how many unread articles of those days the edition leaves out.
	More int `json:"more"`
}

func (s *Server) editionRoutes() {
	s.handle("GET /api/v1/edition", signedIn, s.getEdition)
	s.handle("POST /api/v1/edition/done", signedIn, s.finishEdition)
	s.handle("GET /api/v1/stories/{id}", signedIn, s.story)
}

// edition makes a person's edition now.
func (s *Server) edition(ctx context.Context, userID string) (editionView, error) {
	now := s.Now()
	since, err := s.Store.EditionAt(ctx, userID)
	if err != nil {
		return editionView{}, err
	}
	if since.IsZero() {
		since = now.Add(-editionFirst * time.Hour)
	}
	if floor := now.Add(-editionDays * 24 * time.Hour); since.Before(floor) {
		since = floor
	}
	items, err := s.Store.Items(ctx, store.Query{UserID: userID, Unread: true, Now: now, Fetched: since, Limit: 200})
	if err != nil {
		return editionView{}, err
	}
	ids := make([]int64, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	stories, err := s.Store.Stories(ctx, ids)
	if err != nil {
		return editionView{}, err
	}
	// Items come newest first, so the first of a story is its newest: its lead.
	var groups []*storyView
	byStory := map[int64]*storyView{}
	sources := map[*storyView]map[string]bool{}
	for i := range items {
		it := &items[i]
		view := itemOf(it)
		view.Content = "" // the edition lists; an article's text comes when it is opened
		story := stories[it.ID]
		if g := byStory[story]; story != 0 && g != nil {
			g.Also = append(g.Also, view)
			sources[g][it.SourceID] = true
			continue
		}
		g := &storyView{Story: story, Lead: view, Also: []itemView{}}
		groups = append(groups, g)
		sources[g] = map[string]bool{it.SourceID: true}
		if story != 0 {
			byStory[story] = g
		}
	}
	for _, g := range groups {
		g.Sources = len(sources[g])
	}
	// The news most sources cover first; among equals, the newest. A sort that keeps the order of equals keeps that.
	sort.SliceStable(groups, func(i, j int) bool { return groups[i].Sources > groups[j].Sources })
	out := editionView{Since: since.UTC().Format(time.RFC3339), Stories: []storyView{}}
	for i, g := range groups {
		if i < editionMost {
			out.Stories = append(out.Stories, *g)
		} else {
			out.More += 1 + len(g.Also)
		}
	}
	return out, nil
}

func (s *Server) getEdition(w http.ResponseWriter, r *http.Request, v *visitor) error {
	e, err := s.edition(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, e)
	return nil
}

var errEditionIDs = &failure{http.StatusBadRequest, "ids", "Give the ids of the edition's articles, at most 500."}

func (s *Server) finishEdition(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if len(in.IDs) > 500 {
		return errEditionIDs
	}
	if err := s.Store.FinishEdition(r.Context(), v.user.ID, in.IDs, s.Now()); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) story(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	items, err := s.Store.StoryItems(r.Context(), v.user.ID, id)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return errNotFound
	}
	views := make([]itemView, len(items))
	for i := range items {
		views[i] = itemOf(&items[i])
		views[i].Content = ""
	}
	s.answer(w, http.StatusOK, map[string]any{"items": views})
	return nil
}
