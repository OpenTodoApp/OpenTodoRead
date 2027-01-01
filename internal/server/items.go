package server

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/document"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

func (s *Server) itemRoutes() {
	s.handle("GET /api/v1/items", signedIn, s.items)
	s.handle("PUT /api/v1/items/order", signedIn, s.setListOrder)
	s.handle("GET /api/v1/items/months", signedIn, s.months)
	s.bulkRoutes()
	s.handle("GET /api/v1/items/{id}", signedIn, s.item)
	s.handle("PATCH /api/v1/items/{id}", signedIn, s.setItem)
	s.handle(audioRoute, signedIn.demoDenied(), s.audio)
	s.handle("GET /api/v1/items/{id}/changes", signedIn, s.itemChanges)
	s.handle("GET /api/v1/items/{id}/similar", signedIn, s.similarItems)
	s.handle("POST /api/v1/items/read", signedIn, s.markRead)
	s.handle("GET /api/v1/image", signedIn, s.image)
	s.handle("PUT /api/v1/items/{id}/labels/{label}", signedIn, s.label(true))
	s.handle("DELETE /api/v1/items/{id}/labels/{label}", signedIn, s.label(false))
	s.handle("GET /api/v1/labels", signedIn, s.labels)
	s.handle("GET /api/v1/entities", signedIn, s.entities)
	s.handle("GET /api/v1/entities/{id}", signedIn, s.entity)
	s.handle("GET /api/v1/rules", signedIn, s.rules)
	s.handle("POST /api/v1/rules", signedIn, s.addRule)
	s.handle("PATCH /api/v1/rules/{id}", signedIn, s.changeRule)
	s.handle("POST /api/v1/rules/preview", signedIn, s.patiently(s.previewRule))
	s.handle("DELETE /api/v1/rules/{id}", signedIn, s.deleteRule)
	s.handle("GET /api/v1/suggestions", signedIn, s.suggestions)
	s.handle("POST /api/v1/suggestions/dismiss", signedIn, s.dismiss)
}

type itemView struct {
	ID         int64  `json:"id"`
	SourceID   string `json:"sourceId"`
	SourceName string `json:"source"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	Author     string `json:"author,omitempty"`
	Summary    string `json:"summary"`
	// Picture is where this server gives the picture that stands for the article, when it has one.
	Picture string `json:"picture,omitempty"`
	// Video is the player of the video the article is the page of, at YouTube: nothing asks for it until the person
	// presses play.
	Video   string `json:"video,omitempty"`
	Content string `json:"content,omitempty"`
	// Page is "read" when the content is from the article's page, "wanted" when its feed cut it and the page is to be
	// read (POST …/page), "demo" when the public demo leaves it cut, as it reads no page; empty when the content is the feed's and nothing is to be done.
	// Of an episode with a transcript, "said" when the content has what is said in it; "wanted" as above.
	Page string `json:"page,omitempty"`
	// Transcript is whether the podcast publishes what is said in the episode.
	Transcript bool `json:"transcript,omitempty"`
	// SaidBy is the model that wrote what is said, when the podcast did not publish it.
	SaidBy string `json:"saidBy,omitempty"`
	// ByService says that the whole text is from the person's own service for the source, not from the article's page.
	ByService bool `json:"byService,omitempty"`
	// Paid says that the article's own site declares it to be for those who pay. Known once its page was read, or looked at
	// for a rule.
	Paid      bool   `json:"paid,omitempty"`
	Published string `json:"published"`
	Read      bool   `json:"read"`
	// Edited is when what the article says was last found changed, after it came out; …/changes says how.
	Edited string `json:"edited,omitempty"`
	// State is where the article is: new, later, started (opened, and not at its end), read, or skipped (marked read and
	// never opened). ReadAt is when it was read or skipped, and Touched when the person last did anything with it.
	State   string `json:"state"`
	ReadAt  string `json:"readAt,omitempty"`
	Touched string `json:"touched,omitempty"`
	// File is the type of the file it came from, such as application/pdf, which GET …/file gives back.
	File          string `json:"file,omitempty"`
	EnclosureURL  string `json:"enclosureUrl,omitempty"`
	EnclosureType string `json:"enclosureType,omitempty"`
	// Duration is how many seconds an episode lasts, when known; Position where the person stopped in it, to go on from;
	// ListenedAt when they last listened.
	Duration   int    `json:"duration,omitempty"`
	Position   int    `json:"position,omitempty"`
	ListenedAt string `json:"listenedAt,omitempty"`
	// Place is where the person stopped reading: a character of the plain text, where a paragraph starts.
	Place   int `json:"place,omitempty"`
	Minutes int `json:"minutes,omitempty"`
	// Left is how many of Minutes there are from Place on, in an article left halfway.
	Left   int      `json:"left,omitempty"`
	Labels []string `json:"labels"`
	// AILabels are the labels the AI put on it; a temporary one the AI made too.
	AILabels []store.AILabel `json:"aiLabels,omitempty"`
	// Versions are the other articles on the same news, the newest first: in a list that shows each piece of news once,
	// where they have no row of their own.
	Versions []versionView `json:"versions,omitempty"`
	// Covered is how many other sources write about the same news; ByRule the collection a rule put it in.
	Covered int    `json:"covered,omitempty"`
	ByRule  string `json:"byRule,omitempty"`
	// Kept is the id of its copy in the person's memory, when kept.
	Kept int64 `json:"kept,omitempty"`
	// KeptIn is the category of that copy, when it is in one.
	KeptIn string `json:"keptIn,omitempty"`
	// Echo is the kept article this one follows up, closest first, when there is one.
	Echo *echoOf `json:"echo,omitempty"`
	// Later is when a put-off article comes back among the unread, or "someday" when the person has time.
	Later string `json:"later,omitempty"`
	// Said is the person's thumb on it, when they gave one: true for more like this, false for less.
	Said *bool `json:"said,omitempty"`
	// Entities are who and what the article is about; only an article read on its own has them.
	Entities []itemName `json:"entities,omitempty"`
	// Chapters is the contents a book gives of itself, when it does: At is the id of an element of content. Only a book
	// read on its own has them.
	Chapters []content.Chapter `json:"chapters,omitempty"`
	// Spoken is the sound made of the article, at /audio; only an article read on its own has it.
	Spoken *spokenView `json:"spoken,omitempty"`
}

// spokenView says who says an article, how long it takes, and the second at which each paragraph starts.
type spokenView struct {
	By      string            `json:"by"`
	Voice   string            `json:"voice"`
	Seconds int               `json:"seconds"`
	Marks   []store.SoundMark `json:"marks"`
}

// versionView is another article on the same news.
type versionView struct {
	ID         int64  `json:"id"`
	SourceID   string `json:"sourceId"`
	SourceName string `json:"source"`
	Title      string `json:"title"`
	Published  string `json:"published"`
	Read       bool   `json:"read"`
}

func versionsOf(it *store.Item) []versionView {
	var out []versionView
	for _, v := range it.Versions {
		out = append(out, versionView{v.ID, v.SourceID, v.SourceName, v.Title, stamp(v.Published), v.Read})
	}
	return out
}

// echoOf names a kept article.
type echoOf struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// placeOf is where the person goes on reading: of an episode whose text has times, where they stopped listening. A list,
// which has no text, says the place only of what is read.
func placeOf(it *store.Item) int {
	if it.HasAudio() && it.Page.Said && transcript.Timed(it.Content) {
		if it.Heard == 0 {
			return 0
		}
		return transcript.PlaceAt(it.Content, it.Heard)
	}
	return it.Place
}

// stamp is a moment as the API writes it; empty for none.
func stamp(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}

func itemOf(it *store.Item) itemView {
	v := itemView{ID: it.ID, SourceID: it.SourceID, SourceName: it.SourceName, URL: it.URL, Title: it.Title, Author: it.Author,
		Summary: it.Summary, Content: it.Content, Published: it.Published.UTC().Format(time.RFC3339), Read: it.Read,
		EnclosureURL: it.EnclosureURL, EnclosureType: it.EnclosureType, Labels: it.Labels, AILabels: it.AILabels, Covered: it.Covered, ByRule: it.ByRule, Kept: it.Kept, KeptIn: it.KeptIn, Said: it.Said,
		Transcript: it.TranscriptURL != "", Place: placeOf(it), Picture: it.Picture, Versions: versionsOf(it)}
	v.Edited = stamp(it.EditedAt)
	v.State, v.ReadAt, v.Touched = it.State(), stamp(it.ReadAt), stamp(it.TouchedAt)
	if f := it.File(); f != "" {
		v.File, v.EnclosureType = f, ""
	}
	if video := content.VideoID(it.URL); video != "" && !it.HasAudio() {
		v.Video = content.VideoPlayer(video)
	}
	if it.HasAudio() {
		v.Duration, v.Position = it.Seconds, it.Heard
		v.ListenedAt = stamp(it.HeardAt)
	}
	v.Paid = it.Paid
	if it.FromPage {
		v.Page = "read"
		if it.Page.Said {
			v.Page, v.SaidBy = "said", it.Page.SaidBy
		}
		v.ByService = it.Page.SaidBy == store.ByService && !it.Page.Said
	}
	if v.Labels == nil {
		v.Labels = []string{}
	}
	if it.Echo != 0 {
		v.Echo = &echoOf{ID: it.Echo, Title: it.EchoTitle}
	}
	if it.Size > 0 {
		// From the length alone, so a list without the text and the article itself say the same.
		v.Minutes = max(1, store.ReadingMinutes(it.Size))
		if it.Place > 0 && !it.Read && !it.HasAudio() {
			v.Left = max(1, v.Minutes-it.Place/6/230) // six characters of plain text for a word, seven of the page's
		}
	}
	switch {
	case it.LaterAt.IsZero():
	case it.LaterUntil.IsZero():
		v.Later = "someday"
	default:
		v.Later = it.LaterUntil.UTC().Format(time.RFC3339)
	}
	return v
}

// errSaved answers those who still save an article or list the saved ones, which up to 0.3 was apart from the memory.
var errSaved = &failure{http.StatusBadRequest, "saved",
	"Saving is keeping in the memory now: POST /api/v1/memory keeps an article, GET /api/v1/memory lists them."}

func query(r *http.Request, v *visitor, now time.Time) (store.Query, error) {
	q := store.Query{Now: now, SourceID: r.URL.Query().Get("source"), Folder: r.URL.Query().Get("folder"),
		Label: r.URL.Query().Get("label"), Search: r.URL.Query().Get("q")}
	if len(q.Search) > 200 {
		return q, errUnclear
	}
	if e := r.URL.Query().Get("entity"); e != "" {
		n, err := strconv.ParseInt(e, 10, 64)
		if err != nil || n <= 0 {
			return q, errUnclear
		}
		q.Entity = n
	}
	switch r.URL.Query().Get("show") {
	case "", "unread":
		q.Unread = true
	case "saved":
		return q, errSaved
	case "later":
		q.Later = true
	case "listening":
		q.Heard = true
	case "episodes":
		q.Unread, q.Episodes = true, true
	case "all":
	default:
		if q.Shelf = r.URL.Query().Get("show"); !slices.Contains(store.Shelves, q.Shelf) {
			return q, errUnclear
		}
	}
	if b := r.URL.Query().Get("before"); b != "" {
		at, id, ok := strings.Cut(b, ".")
		sec, err1 := strconv.ParseInt(at, 10, 64)
		n, err2 := strconv.ParseInt(id, 10, 64)
		if !ok || err1 != nil || err2 != nil {
			return q, errUnclear
		}
		q.Before = &store.Cursor{Key: sec, ID: n}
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

// listed is the list a request asks for.
func (s *Server) listed(r *http.Request, v *visitor) (store.Query, error) {
	q, err := query(r, v, s.Now())
	if err != nil {
		return q, err
	}
	if id := r.URL.Query().Get("watcher"); id != "" { // what a watcher finds, with the other filters
		w, err := s.Store.Watcher(r.Context(), id)
		if errors.Is(err, store.ErrNotFound) {
			return q, errNotFound
		} else if err != nil {
			return q, err
		}
		q.Search, q.Entity = w.Words, w.EntityID
		if r.URL.Query().Get("new") == "1" { // only what is new since the person last looked
			q.After = w.SeenID
		}
	}
	return q, nil
}

func (s *Server) items(w http.ResponseWriter, r *http.Request, v *visitor) error {
	q, err := s.listed(r, v)
	if err != nil {
		return err
	}
	order, err := s.putInOrder(r.Context(), &q, r.URL.Query().Get("order"))
	if err != nil {
		return err
	}
	if err := fromMonth(r, &q); err != nil {
		return err
	}
	upTo, err := s.Store.NewestItem(r.Context()) // before the list, so that nothing newer than it counts as seen
	if err != nil {
		return err
	}
	list, err := s.listOnce(r.Context(), q)
	if err != nil {
		return err
	}
	views := make([]itemView, 0, len(list))
	for i := range list {
		views = append(views, itemOf(&list[i]))
	}
	if q.Before == nil { // the next page of a search is the same search
		s.noteSearch(r.Context(), r.URL.Query().Get("q"), v.via(r))
	}
	body := map[string]any{"items": views, "order": order, "upTo": upTo}
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if len(list) == limit {
		last := list[len(list)-1].Cursor()
		body["next"] = strconv.FormatInt(last.Key, 10) + "." + strconv.FormatInt(last.ID, 10)
	}
	s.answer(w, http.StatusOK, body)
	return nil
}

var errMonth = &failure{http.StatusBadRequest, "month", "A month is written 2026-03, for a list by date: a collection in its own order has none."}

// fromMonth has the list begin with the month asked for, if any; the pages after the first have their cursor.
func fromMonth(r *http.Request, q *store.Query) error {
	month := r.URL.Query().Get("month")
	if month == "" || q.Before != nil {
		return nil
	}
	return startAt(q, month, r.URL.Query().Get("timezone"))
}

// startAt has q begin with a month of the person's calendar.
func startAt(q *store.Query, month, timezone string) error {
	zone, err := zoneOf(timezone)
	if err != nil {
		return err
	}
	if q.ByPlace || q.StartAt(month, zone) != nil {
		return errMonth
	}
	return nil
}

// months answers with the months a list has articles of, which takes the filters of GET /api/v1/items.
func (s *Server) months(w http.ResponseWriter, r *http.Request, v *visitor) error {
	q, err := s.listed(r, v)
	if err != nil {
		return err
	}
	zone, err := zoneOf(r.URL.Query().Get("timezone"))
	if err != nil {
		return err
	}
	months, err := s.Store.Months(r.Context(), q, zone)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"months": months})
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
	it, err := s.Store.Item(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	// The app fetching ahead, to have the article offline, is not the person opening it.
	if r.Header.Get("Purpose") != "prefetch" {
		now := s.Now()
		if err := s.Store.Opened(r.Context(), id, now); err != nil {
			return err
		}
		// One that was skipped, or swept away with others, is started like any other.
		if it.State() == store.StateSkipped {
			if err := s.Store.SetRead(r.Context(), id, false, now); err != nil {
				return err
			}
			it.Read, it.ReadAt = false, time.Time{}
		}
		it.OpenedAt, it.TouchedAt = now, now
	}
	return s.answerItem(w, r, it)
}

// answerItem answers with one article, its text and what it is about.
func (s *Server) answerItem(w http.ResponseWriter, r *http.Request, it *store.Item) (err error) {
	view := itemOf(it)
	if s.wantsPage(it) {
		view.Page = "wanted"
	} else if s.Demo && s.lacksPage(it) {
		view.Page = "demo"
	}
	if view.Entities, err = s.namesOf(r.Context(), it); err != nil {
		return err
	}
	if view.File == document.EPUB {
		if view.Chapters, err = s.Store.Chapters(r.Context(), it.ID); err != nil {
			return err
		}
	}
	if a, err := s.spoken(r.Context(), it); err != nil {
		return err
	} else if a != nil {
		view.Spoken = &spokenView{By: a.Model, Voice: a.Voice, Seconds: int(a.Seconds + .5), Marks: a.Marks}
	}
	s.answer(w, http.StatusOK, map[string]any{"item": view})
	return nil
}

// similarItems lists up to five articles that say much the same as one.
func (s *Server) similarItems(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	if _, err := s.Store.Item(r.Context(), id); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	found, err := s.similar(r.Context(), id, 5)
	if err != nil {
		return err
	}
	views := make([]itemView, len(found))
	for i := range found {
		views[i] = itemOf(&found[i])
		views[i].Content = ""
	}
	s.answer(w, http.StatusOK, map[string]any{"items": views})
	return nil
}

var errLater = &failure{http.StatusBadRequest, "later", "later is a time within a year, \"someday\", or empty."}

// laterOf reads when to bring back an article put off: a time within a year, "someday", or "" for now. It answers
// when it was put off (zero: taken back) and until when (zero: until there is time).
func laterOf(later string, now time.Time) (at, until time.Time, err error) {
	switch later {
	case "":
		return at, until, nil
	case "someday":
		return now, until, nil
	}
	t, perr := time.Parse(time.RFC3339, later)
	if perr != nil || !t.After(now) || t.After(now.AddDate(1, 0, 0)) {
		return at, until, errLater
	}
	return now, t, nil
}

func (s *Server) setItem(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	var in struct {
		Read  *bool `json:"read"`
		Saved *bool `json:"saved"`
		// State is where the person says it is: new (as if never opened), started, read, also elsewhere, or skipped.
		State string `json:"state"`
		// Later is a time to bring it back, "someday" for when there is time, or "" to take it back now.
		Later *string `json:"later"`
		// Position is where the person stopped in an episode, in seconds; Duration how long the player found it to be;
		// Finished says it was heard to the end.
		Position *float64 `json:"position"`
		Duration float64  `json:"duration"`
		Finished bool     `json:"finished"`
		// Place is where the person stopped reading, in characters of the plain text; 0 from the start.
		Place *int `json:"place"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if in.Saved != nil {
		return errSaved
	}
	now := s.Now()
	if in.State != "" {
		if err := s.setState(r.Context(), id, in.State); err != nil {
			return err
		}
	}
	if in.Place != nil {
		if err := s.setPlace(r.Context(), id, *in.Place); err != nil {
			return err
		}
		if in.State == "" && in.Read == nil && in.Later == nil && in.Position == nil && !in.Finished {
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
	}
	if in.Position != nil || in.Finished {
		at := 0.0
		if in.Position != nil {
			at = *in.Position
		}
		done, err := s.setHeard(r.Context(), id, at, in.Duration, in.Finished)
		if err != nil {
			return err
		}
		if in.Read == nil && in.Later == nil { // what a player says every few seconds
			if done {
				s.wakeLinker()
			}
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
	}
	// Putting off makes it unread; read, said together with it, has the last word.
	if in.Later != nil {
		at, until, lerr := laterOf(*in.Later, now)
		if lerr != nil {
			return lerr
		}
		err = s.Store.SetLater(r.Context(), id, at, until)
		s.wakePages() // whole when they come back to it, with or without a network
	}
	if err == nil && in.Read != nil {
		err = s.Store.SetRead(r.Context(), id, *in.Read, now)
	}
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	s.wakeLinker()
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var errState = &failure{http.StatusBadRequest, "state", "A state is new, started, read or skipped; to put an article off, say later."}

// setState puts an article where the person says it is.
func (s *Server) setState(ctx context.Context, id int64, state string) error {
	switch err := s.Store.SetState(ctx, id, state, s.Now()); {
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	case errors.Is(err, store.ErrState):
		return errState
	default:
		return err
	}
}

var errPlace = &failure{http.StatusBadRequest, "place", "A place is a number of characters from the start of the article's text."}

func (s *Server) setPlace(ctx context.Context, id int64, place int) error {
	if place < 0 || place > content.MaxText {
		return errPlace
	}
	it, err := s.Store.Item(ctx, id)
	if err == nil && it.Page.Said && it.HasAudio() && transcript.Timed(it.Content) {
		// What is said has its times: where one reads is where one listens.
		second, over := transcript.SecondAt(it.Content, place)
		_, err = s.setHeard(ctx, id, float64(second), 0, over)
		return err
	}
	if err == nil {
		err = s.Store.SetPlace(ctx, id, place, s.Now())
	}
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	return err
}

// markMost is how many articles can be marked by their ids at once.
const markMost = 5000

var errMark = &failure{http.StatusBadRequest, "ids", "Give up to 5000 ids, with read, or a source or a folder and upTo."}

func (s *Server) markRead(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Source string `json:"source"`
		Folder string `json:"folder"`
		UpTo   int64  `json:"upTo"`
		// Episodes marks the episodes heard in place of the articles: of a folder, or of every podcast.
		Episodes bool `json:"episodes"`
		// IDs are the articles to mark instead, read unless Read is false.
		IDs  []int64 `json:"ids"`
		Read *bool   `json:"read"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if len(in.IDs) > 0 {
		if in.Source != "" || in.Folder != "" || in.Episodes || in.UpTo != 0 || len(in.IDs) > markMost {
			return errMark
		}
		on, ids := in.Read == nil || *in.Read, in.IDs
		once, err := s.newsOnce(r.Context())
		if err != nil {
			return err
		}
		if once && on { // the rows of a list go with their versions, which would take their places
			if ids, err = s.Store.SameNews(r.Context(), ids); err != nil {
				return err
			}
		}
		n, err := s.Store.MarkItems(r.Context(), ids, on, s.Now())
		if err != nil {
			return err
		}
		s.wakeLinker()
		s.answer(w, http.StatusOK, map[string]int64{"marked": n})
		return nil
	}
	if in.Read != nil {
		return errMark
	}
	n, err := s.Store.MarkAllRead(r.Context(), store.Query{SourceID: in.Source, Folder: in.Folder, Episodes: in.Episodes}, in.UpTo, s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]int64{"marked": n})
	return nil
}

var errImage = &failure{http.StatusNotFound, "no_image", "This image could not be loaded."}

// mostImage is the largest picture passed on, in bytes: a photograph as an agency or a museum publishes it.
const mostImage = 25 << 20

// image fetches an image of an article for the reader, so that the source does not learn who reads it. Only addresses
// this server signed while cleaning an article are fetched.
func (s *Server) image(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	u, sig := r.URL.Query().Get("u"), r.URL.Query().Get("s")
	source := r.URL.Query().Get("f") // whose image it is, when that source is read with a name and a password
	if u == "" || !s.Signer.Of(source).Valid(u, sig) {
		return errNotFound
	}
	small := r.URL.Query().Get("w") == strconv.Itoa(coverSide) // a small copy, for a page with many covers
	if small {
		if ct, body, ok := s.images.get(smallName(u)); ok {
			return serveImage(w, ct, body)
		}
	}
	if ct, body, ok := s.images.get(u); ok {
		if small {
			return s.smallImage(w, u, ct, body)
		}
		return serveImage(w, ct, body)
	}
	if content.InFile.MatchString(u) {
		body, err := s.fileImage(r.Context(), u)
		if err != nil {
			return err
		}
		return s.keepImage(w, u, imageType("", body), body)
	}
	login, err := s.Store.SourceLogin(source)
	if err != nil {
		return err
	}
	ask := outbound.Request{URL: u, Login: login, Accept: "image/avif,image/webp,image/png,image/svg+xml,image/*;q=0.8", Limit: mostImage}
	a, err := s.Client.Get(r.Context(), ask)
	if s.Client.HasProxy() && (err != nil && !errors.Is(err, outbound.ErrRefused) || err == nil && a.Status != 200) {
		// Its address does not say whose image it is: one that does not load directly is asked through the proxy.
		ask.Proxy = true
		a, err = s.Client.Get(r.Context(), ask)
	}
	if err != nil || a.Status != 200 {
		return errImage
	}
	if ct := imageType(a.ContentType, a.Body); small && ct != "" {
		return s.smallImage(w, u, ct, a.Body)
	}
	return s.keepImage(w, u, imageType(a.ContentType, a.Body), a.Body)
}

// imageType is the type of an image, as said or else as it begins; empty when it is none.
func imageType(said string, body []byte) string {
	ct := strings.ToLower(strings.TrimSpace(strings.Split(said, ";")[0]))
	if !strings.HasPrefix(ct, "image/") {
		ct = http.DetectContentType(body)
	}
	if start := body[:min(len(body), 1024)]; !strings.HasPrefix(ct, "image/") && bytes.Contains(start, []byte("<svg")) {
		return "image/svg+xml"
	}
	if !strings.HasPrefix(ct, "image/") {
		return ""
	}
	return ct
}

func (s *Server) keepImage(w http.ResponseWriter, u, ct string, body []byte) error {
	if ct == "" {
		return errImage
	}
	if err := s.images.put(u, ct, body); err != nil {
		s.Log.Warn("keeping an image", "error", err)
	}
	return serveImage(w, ct, body)
}

func serveImage(w http.ResponseWriter, ct string, body []byte) error {
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Cache-Control", "private, max-age=604800, immutable")
	// An SVG could carry a script: shown as an image it cannot run, opened alone it could.
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	h.Set("Content-Disposition", "inline")
	_, err := w.Write(body) // #nosec G705 -- an image only (type checked above), sandboxed by the CSP set here

	return err
}

var errLabel = &failure{http.StatusBadRequest, "label", "A label has 1 to 200 characters."}

func (s *Server) label(on bool) handler {
	return func(w http.ResponseWriter, r *http.Request, v *visitor) error {
		id, err := itemID(r)
		if err != nil {
			return err
		}
		label := strings.TrimSpace(r.PathValue("label"))
		if label == "" || utf8.RuneCountInString(label) > labelMost {
			return errLabel
		}
		if err := s.Store.SetLabel(r.Context(), id, label, on, s.Now()); errors.Is(err, store.ErrNotFound) {
			return errNotFound
		} else if err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
}

func (s *Server) labels(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Labels(r.Context())
	if err != nil {
		return err
	}
	if list == nil {
		list = []store.LabelCount{}
	}
	if r.URL.Query().Get("covers") == "true" {
		for i := range list {
			c, err := s.Store.Cover(r.Context(), list[i].Label)
			if err != nil {
				return err
			}
			list[i].Cover = &c
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"labels": list})
	return nil
}

func (s *Server) rules(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Rules(r.Context())
	if err != nil {
		return err
	}
	if list == nil {
		list = []store.Rule{}
	}
	_, ready, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"rules": list, "ai": ready})
	return nil
}

var (
	errRule = &failure{http.StatusBadRequest, "rule", "A rule needs a word, or another condition that says what it takes, and what to do; " +
		"a label needs a name, and what is marked read cannot also be put off."}
	errShortRule = &failure{http.StatusConflict, "short_rule", "This rule has more conditions or actions than words, field and action can say: send when and then."}
)

// ruleChange is a change of a rule: without paused, that stays as it is.
type ruleChange struct {
	store.Rule
	Paused *bool `json:"paused"`
}

// addedRule keeps a new rule, and has the AI read, or Read look at pages, for it soon when it needs that.
func (s *Server) addedRule(ctx context.Context, r *store.Rule) (int, error) {
	if err := s.canAsk(ctx, r); err != nil {
		return 0, err
	}
	n, err := s.Store.AddRule(ctx, r, s.Now())
	if err != nil {
		return 0, ruleErr(err)
	}
	return s.readFor(ctx, r, n)
}

func (s *Server) changedRule(ctx context.Context, r *store.Rule, paused *bool) (int, error) {
	if err := s.canAsk(ctx, r); err != nil {
		return 0, err
	}
	n, err := s.Store.ChangeRule(ctx, r, paused, s.Now())
	if err != nil {
		return 0, ruleErr(err)
	}
	return s.readFor(ctx, r, n)
}

func (s *Server) addRule(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in store.Rule
	if err := read(r, &in); err != nil {
		return err
	}
	n, err := s.addedRule(r.Context(), &in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"rule": in, "applied": n})
	return nil
}

func (s *Server) changeRule(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in ruleChange
	if err := read(r, &in); err != nil {
		return err
	}
	in.ID = r.PathValue("id")
	n, err := s.changedRule(r.Context(), &in.Rule, in.Paused)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"rule": in.Rule, "applied": n})
	return nil
}

// previewDays is how far back a rule's preview looks.
const previewDays = 30

// previewRule says what a rule would match, before it is kept.
func (s *Server) previewRule(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		store.Rule
		Ask bool `json:"ask"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	seen, err := s.seeRule(r.Context(), v, &in.Rule, in.Ask)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, seen)
	return nil
}

func (s *Server) deleteRule(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.DeleteRule(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) suggestions(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Suggestions(r.Context(), s.Now())
	if err != nil {
		return err
	}
	if list == nil {
		list = []store.Suggestion{}
	}
	s.answer(w, http.StatusOK, map[string]any{"suggestions": list})
	return nil
}

func (s *Server) dismiss(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Key string `json:"key"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if in.Key == "" || len(in.Key) > 200 {
		return errUnclear
	}
	if err := s.Store.Dismiss(r.Context(), in.Key); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// entities lists what the articles of the last days are about, most talked about first.
func (s *Server) entities(w http.ResponseWriter, r *http.Request, v *visitor) error {
	days, kind := 7, r.URL.Query().Get("kind")
	if d := r.URL.Query().Get("days"); d != "" {
		n, err := strconv.Atoi(d)
		if err != nil || n < 1 || n > 90 {
			return errUnclear
		}
		days = n
	}
	switch kind {
	case "", store.Person, store.Org, store.Place, store.Topic:
	default:
		return errUnclear
	}
	list, err := s.Store.TopEntities(r.Context(), s.Now().AddDate(0, 0, -days), kind, 30)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"entities": list})
	return nil
}

func (s *Server) entity(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return errNotFound
	}
	e, err := s.Store.EntityByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"entity": e})
	return nil
}

// ruleErr says a store error about a rule as the API says it.
func ruleErr(err error) error {
	switch {
	case errors.Is(err, store.ErrRule):
		return errRule
	case errors.Is(err, store.ErrShortRule):
		return errShortRule
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	}
	return err
}
