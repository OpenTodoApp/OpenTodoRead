package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func (s *Server) itemRoutes() {
	s.handle("GET /api/v1/items", signedIn, s.items)
	s.handle("GET /api/v1/items/{id}", signedIn, s.item)
	s.handle("PATCH /api/v1/items/{id}", signedIn, s.setItem)
	s.handle("POST /api/v1/items/read", signedIn, s.markRead)
	s.handle("GET /api/v1/image", signedIn, s.image)
}

type itemView struct {
	ID            int64  `json:"id"`
	SourceID      string `json:"sourceId"`
	SourceName    string `json:"source"`
	URL           string `json:"url"`
	Title         string `json:"title"`
	Author        string `json:"author,omitempty"`
	Summary       string `json:"summary"`
	Content       string `json:"content,omitempty"`
	Published     string `json:"published"`
	Read          bool   `json:"read"`
	Saved         bool   `json:"saved"`
	EnclosureURL  string `json:"enclosureUrl,omitempty"`
	EnclosureType string `json:"enclosureType,omitempty"`
	Minutes       int    `json:"minutes,omitempty"`
}

func itemOf(it *store.Item) itemView {
	v := itemView{ID: it.ID, SourceID: it.SourceID, SourceName: it.SourceName, URL: it.URL, Title: it.Title, Author: it.Author,
		Summary: it.Summary, Content: it.Content, Published: it.Published.UTC().Format(time.RFC3339), Read: it.Read, Saved: it.Saved,
		EnclosureURL: it.EnclosureURL, EnclosureType: it.EnclosureType}
	if it.Content != "" {
		// Reading time at 230 words a minute, counted roughly from the HTML.
		v.Minutes = max(1, len(strings.Fields(it.Content))/230)
	}
	return v
}

func query(r *http.Request, v *visitor) (store.Query, error) {
	q := store.Query{UserID: v.user.ID, SourceID: r.URL.Query().Get("source"), Folder: r.URL.Query().Get("folder")}
	switch r.URL.Query().Get("show") {
	case "", "unread":
		q.Unread = true
	case "saved":
		q.Saved = true
	case "all":
	default:
		return q, errUnclear
	}
	if b := r.URL.Query().Get("before"); b != "" {
		at, id, ok := strings.Cut(b, ".")
		sec, err1 := strconv.ParseInt(at, 10, 64)
		n, err2 := strconv.ParseInt(id, 10, 64)
		if !ok || err1 != nil || err2 != nil {
			return q, errUnclear
		}
		q.BeforeTime, q.BeforeID = time.Unix(sec, 0), n
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil {
			return q, errUnclear
		}
		q.Limit = n
	}
	return q, nil
}

func (s *Server) items(w http.ResponseWriter, r *http.Request, v *visitor) error {
	q, err := query(r, v)
	if err != nil {
		return err
	}
	list, err := s.Store.Items(r.Context(), q)
	if err != nil {
		return err
	}
	views := make([]itemView, 0, len(list))
	for i := range list {
		views = append(views, itemOf(&list[i]))
	}
	body := map[string]any{"items": views}
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if len(list) == limit {
		last := list[len(list)-1]
		body["next"] = strconv.FormatInt(last.Published.Unix(), 10) + "." + strconv.FormatInt(last.ID, 10)
	}
	s.answer(w, http.StatusOK, body)
	return nil
}

func itemID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	return id, nil
}

func (s *Server) item(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	it, err := s.Store.Item(r.Context(), v.user.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"item": itemOf(it)})
	return nil
}

func (s *Server) setItem(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	var in struct {
		Read  *bool `json:"read"`
		Saved *bool `json:"saved"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.SetState(r.Context(), v.user.ID, id, in.Read, in.Saved, s.Now()); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) markRead(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Source string `json:"source"`
		Folder string `json:"folder"`
		UpTo   int64  `json:"upTo"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	n, err := s.Store.MarkAllRead(r.Context(), store.Query{UserID: v.user.ID, SourceID: in.Source, Folder: in.Folder}, in.UpTo, s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]int64{"marked": n})
	return nil
}

var errImage = &failure{http.StatusNotFound, "no_image", "This image could not be loaded."}

// image fetches an image of an article for the reader, so that the source does not learn who reads it. Only addresses
// this server signed while cleaning an article are fetched.
func (s *Server) image(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	u, sig := r.URL.Query().Get("u"), r.URL.Query().Get("s")
	if u == "" || !s.Signer.Valid(u, sig) {
		return errNotFound
	}
	a, err := s.Client.Get(r.Context(), outbound.Request{URL: u, Accept: "image/avif,image/webp,image/png,image/svg+xml,image/*;q=0.8", Limit: 10 << 20})
	if err != nil || a.Status != 200 {
		return errImage
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(a.ContentType, ";")[0]))
	if !strings.HasPrefix(ct, "image/") {
		ct = http.DetectContentType(a.Body)
		if !strings.HasPrefix(ct, "image/") {
			return errImage
		}
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Cache-Control", "private, max-age=604800, immutable")
	// An SVG could carry a script: shown as an image it cannot run, opened alone it could.
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	h.Set("Content-Disposition", "inline")
	_, err = w.Write(a.Body)
	return err
}
