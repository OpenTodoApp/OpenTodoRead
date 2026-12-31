package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// The memory: what a person keeps for good, with highlights and notes, in categories (OpenSpec change memory).
func (s *Server) memoryRoutes() {
	s.handle("GET /api/v1/memory", signedIn, s.memory)
	s.handle("POST /api/v1/memory", signedIn, s.keep)
	s.handle("GET /api/v1/memory/categories", signedIn, s.categories)
	s.handle("GET /api/v1/memory/{id}", signedIn, s.keptOne)
	s.handle("PATCH /api/v1/memory/{id}", signedIn, s.changeKept)
	s.handle("DELETE /api/v1/memory/{id}", signedIn, s.forget)
	s.handle("POST /api/v1/memory/{id}/marks", signedIn, s.addMark)
	s.handle("PATCH /api/v1/marks/{id}", signedIn, s.changeMark)
	s.handle("DELETE /api/v1/marks/{id}", signedIn, s.removeMark)
}

var errMemory = &failure{http.StatusBadRequest, "memory",
	"A category has at most 4 levels and 120 characters; a highlight must be words of the text; notes are at most 4000 characters."}

// memoryErr says a store error as the API says it.
func memoryErr(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	case errors.Is(err, store.ErrMemory):
		return errMemory
	}
	return err
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

// keepItem copies an article the person may see into their memory, with its plain text.
func (s *Server) keepItem(ctx context.Context, itemID int64, category string) (*store.Kept, error) {
	it, err := s.Store.Item(ctx, itemID)
	if err != nil {
		return nil, memoryErr(err)
	}
	k, err := s.Store.Keep(ctx, it, category, "", s.Now())
	if err == nil {
		s.wakeVectors() // what is kept gets its vector, a place and its echoes soon
		s.wakePages()   // the rest of its text, when its feed cut it
		s.wakeLinker()  // and goes to OpenTodo, when the person chose so
	}
	return k, memoryErr(err)
}

func (s *Server) keep(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		ItemID   int64  `json:"itemId"`
		URL      string `json:"url"`
		Title    string `json:"title"`
		Category string `json:"category"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	var k *store.Kept
	var err error
	if in.URL != "" {
		// The person may go on to something else meanwhile: the page is kept all the same.
		k, err = s.keepPage(context.WithoutCancel(r.Context()), in.URL, in.Title, in.Category)
	} else {
		k, err = s.keepItem(r.Context(), in.ItemID, in.Category)
	}
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"kept": k})
	return nil
}

func (s *Server) memory(w http.ResponseWriter, r *http.Request, v *visitor) error {
	q := store.MemoryQuery{Now: s.Now(), Search: r.URL.Query().Get("q"), Category: r.URL.Query().Get("category"),
		Pages: r.URL.Query().Get("pages") == "true"}
	if len(q.Search) > 200 || len(q.Category) > 120 {
		return errUnclear
	}
	if b := r.URL.Query().Get("before"); b != "" {
		var err error
		if q.Before, err = strconv.ParseInt(b, 10, 64); err != nil {
			return errUnclear
		}
	}
	q.Limit = 50
	list, err := s.searchMemory(r.Context(), q)
	if err != nil {
		return err
	}
	if q.Before == 0 {
		s.noteSearch(r.Context(), q.Search, v.via(r))
	}
	out := map[string]any{"kept": list}
	if len(list) == q.Limit && q.Search == "" {
		out["next"] = strconv.FormatInt(list[len(list)-1].ID, 10)
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// searchMemory lists what a person kept: newest first, or, with words to search, what speaks of them best first, by
// its words and by its meaning (findKept), in one page. Exact words, fields and words to leave out (words.Parse) must
// hold; meaning stands in only for the plain words.
func (s *Server) searchMemory(ctx context.Context, q store.MemoryQuery) ([]store.Kept, error) {
	if strings.TrimSpace(q.Search) == "" || q.Before > 0 {
		return s.Store.Memory(ctx, q)
	}
	ids, err := s.searchKept(ctx, q.Search, q.Limit)
	if err != nil {
		return nil, err
	}
	q.Search, q.IDs = "", append([]int64{}, ids...) // never nil: nil would list everything
	list, err := s.Store.Memory(ctx, q)
	if err != nil {
		return nil, err
	}
	at := map[int64]int{}
	for i, id := range ids {
		at[id] = i
	}
	sort.Slice(list, func(i, j int) bool { return at[list[i].ID] < at[list[j].ID] })
	return list, nil
}

func (s *Server) searchKept(ctx context.Context, typed string, limit int) ([]int64, error) {
	terms := words.Parse(typed)
	plain, exact := terms.Split()
	if len(exact) == 0 {
		return s.findKept(ctx, typed, limit)
	}
	list, err := s.Store.Memory(ctx, store.MemoryQuery{Now: s.Now(), Terms: terms, Limit: limit})
	if err != nil {
		return nil, err
	}
	byWords := keptIDs(list)
	if plain == "" {
		return byWords, nil
	}
	near, err := s.findKept(ctx, plain, limit)
	if err != nil {
		return nil, err
	}
	if list, err = s.Store.Memory(ctx, store.MemoryQuery{Now: s.Now(), Terms: exact, IDs: append([]int64{}, near...), Limit: limit}); err != nil {
		return nil, err
	}
	hold := keptIDs(list)
	near = slices.DeleteFunc(near, func(id int64) bool { return !slices.Contains(hold, id) })
	return fuseIDs(limit, near, byWords), nil
}

func keptIDs(list []store.Kept) []int64 {
	ids := make([]int64, len(list))
	for i, k := range list {
		ids[i] = k.ID
	}
	return ids
}

func (s *Server) categories(w http.ResponseWriter, r *http.Request, v *visitor) error {
	all, unplaced, err := s.Store.Categories(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"categories": all, "unplaced": unplaced})
	return nil
}

// keptPage is something kept as its own page shows it.
type keptPage struct {
	*store.Kept
	// Video is the address of the player of the video it is the page of, and Picture its still picture, through this server.
	Video   string `json:"video,omitempty"`
	Picture string `json:"picture,omitempty"`
}

func (s *Server) keptOne(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	k, err := s.Store.KeptOne(r.Context(), id)
	if err != nil {
		return memoryErr(err)
	}
	page, err := s.pageOf(r.Context(), id)
	if err != nil {
		return err
	}
	one := keptPage{Kept: k}
	if video := content.VideoID(k.URL); video != "" {
		one.Video, one.Picture = content.VideoPlayer(video), s.Signer.ImagePath(content.VideoPicture(video))
	}
	s.answer(w, http.StatusOK, map[string]any{"kept": one, "page": page})
	return nil
}

func (s *Server) changeKept(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		Category *string `json:"category"`
		Note     *string `json:"note"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.ChangeKept(r.Context(), id, in.Category, "", in.Note); err != nil {
		return memoryErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) forget(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.Forget(r.Context(), id); err != nil {
		return memoryErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) addMark(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		Quote string `json:"quote"`
		At    int    `json:"at"`
		Note  string `json:"note"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	m, err := s.Store.AddMark(r.Context(), id, in.Quote, in.At, in.Note, s.Now())
	if err != nil {
		return memoryErr(err)
	}
	s.answer(w, http.StatusCreated, map[string]any{"mark": m})
	return nil
}

func (s *Server) changeMark(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in store.MarkChange
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.ChangeMark(r.Context(), id, in, s.Now()); err != nil {
		return memoryErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeMark(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.RemoveMark(r.Context(), id); err != nil {
		return memoryErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
