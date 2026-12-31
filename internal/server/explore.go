package server

import (
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/fnv"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What there is beyond the five, to look around in rather than to empty (OpenSpec change five-places), and what the
// person pinned to have at hand.
func (s *Server) exploreRoutes() {
	s.handle("GET /api/v1/explore", signedIn, s.explore)
	s.handle("GET /api/v1/pins", signedIn, s.getPins)
	s.handle("PUT /api/v1/pins", signedIn, s.setPins)
}

const (
	// unusualDays is how old an article out of the ordinary may be, tasteDays over how long a source is seldom opened.
	unusualDays = 14
	tasteDays   = 60
	// seldomOpened is the share of a source's articles somebody opens at most, when they seldom open it.
	seldomOpened = 1.0 / 3
	// fewestSources is how many sources somebody follows before one of them can be out of the ordinary.
	fewestSources = 4
	// shelfItems is how many articles a shelf shows, from as many sources when it can; shelfLook among how many.
	shelfItems = 2
	shelfLook  = 12
	mostPins   = 30
	// firstPins is how many places stand in for the pins of who has not chosen any.
	firstPins = 8
)

type shelf struct {
	// Folder is empty for the sources in none.
	Folder string     `json:"folder"`
	Items  []itemView `json:"items"`
}

type exploreView struct {
	// Unusual is one unread article from a source the person seldom opens; absent when there is none.
	Unusual *itemView `json:"unusual,omitempty"`
	Shelves []shelf   `json:"shelves"`
}

func (s *Server) exploreOf(ctx context.Context) (exploreView, error) {
	out := exploreView{Shelves: []shelf{}}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return out, err
	}
	// What the watchers found on the web is not from the person's sources: it is under its watcher.
	web := ""
	subs = slices.DeleteFunc(subs, func(sub store.Subscription) bool {
		if sub.URL != store.WebSourceURL {
			return false
		}
		web = sub.ID
		return true
	})
	picks, err := s.Store.Picks(ctx)
	if err != nil {
		return out, err
	}
	shown := map[int64]bool{}
	for _, p := range picks {
		shown[p.ItemID] = true
	}
	odd, err := s.unusual(ctx, subs, shown)
	if err != nil {
		return out, err
	}
	if odd != nil {
		v := itemOf(odd)
		out.Unusual, shown[odd.ID] = &v, true
	}
	folders := []string{}
	loose := map[string]bool{}
	for _, sub := range subs {
		if sub.Folder == "" {
			loose[sub.ID] = true
		} else if !slices.Contains(folders, sub.Folder) {
			folders = append(folders, sub.Folder)
		}
	}
	slices.Sort(folders)
	if len(loose) > 0 {
		folders = append(folders, "")
	}
	for _, folder := range folders {
		q := store.Query{Folder: folder, Unread: true, Unopened: true, Now: s.Now(), Limit: shelfLook}
		if folder == "" {
			q.Limit = 200
		}
		list, err := s.listOnce(ctx, q)
		if err != nil {
			return out, err
		}
		list = slices.DeleteFunc(list, func(it store.Item) bool {
			return onNewsOf(&it, shown) || it.SourceID == web || folder == "" && !loose[it.SourceID]
		})
		if len(list) > 0 {
			items := fromDifferent(list, shelfItems)
			for _, it := range items { // news on one shelf is on no other
				shown[it.ID] = true
			}
			out.Shelves = append(out.Shelves, shelf{Folder: folder, Items: items})
		}
	}
	return out, nil
}

// fromDifferent are the first n of a list, each from another source as long as there are others.
func fromDifferent(list []store.Item, n int) []itemView {
	from := map[string]bool{}
	var first, rest []store.Item
	for _, it := range list {
		if from[it.SourceID] {
			rest = append(rest, it)
			continue
		}
		from[it.SourceID] = true
		first = append(first, it)
	}
	out := []itemView{}
	for _, it := range append(first, rest...)[:min(n, len(list))] {
		out = append(out, itemOf(&it))
	}
	return out
}

// unusual is the newest unread article of a source the person seldom opens: drawn among those, the same source all day and
// another tomorrow.
func (s *Server) unusual(ctx context.Context, subs []store.Subscription, shown map[int64]bool) (*store.Item, error) {
	if len(subs) < fewestSources {
		return nil, nil
	}
	now := s.Now()
	taste, err := s.Store.Taste(ctx, now.AddDate(0, 0, -tasteDays))
	if err != nil {
		return nil, err
	}
	look := store.Query{Unread: true, Unopened: true, Now: now, Since: now.Add(-unusualDays * 24 * time.Hour), Limit: 5}
	with, err := s.Store.SourcesOf(ctx, look) // asked at once: one by one, a few hundred sources take half a second
	if err != nil {
		return nil, err
	}
	seldom := slices.DeleteFunc(slices.Clone(subs), func(sub store.Subscription) bool {
		return sub.Podcast || taste[sub.ID] > seldomOpened || !with[sub.ID]
	})
	draw := drawOf(now)
	slices.SortFunc(seldom, func(a, b store.Subscription) int { return cmp.Compare(draw(a.ID), draw(b.ID)) })
	for _, sub := range seldom {
		look.SourceID = sub.ID
		list, err := s.listOnce(ctx, look)
		if err != nil {
			return nil, err
		}
		for i := range list {
			if it := &list[i]; !onNewsOf(it, shown) && !it.HasAudio() {
				return it, nil
			}
		}
	}
	return nil, nil
}

// drawOf gives each name a number that is another every day: an order by it is a draw that lasts until tomorrow.
func drawOf(now time.Time) func(name string) uint64 {
	day := now.UTC().Format(time.DateOnly)
	return func(name string) uint64 {
		h := fnv.New64a()
		_, _ = h.Write([]byte(day + " " + name))
		// The last bytes alone barely move the hash: once more over it, so that near names part.
		sum := h.Sum(nil)
		h.Reset()
		_, _ = h.Write(sum)
		return binary.BigEndian.Uint64(h.Sum(nil))
	}
}

func (s *Server) explore(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.exploreOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// A pin is a place the person keeps at hand: a source, a folder, a collection (label) or a watcher. Ref is the id of a
// source or a watcher, and the name of the others.
type pin struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
	// Name is what it is called now; it is not kept.
	Name string `json:"name,omitempty"`
}

type pinsView struct {
	Pins []pin `json:"pins"`
	// Chosen is false until the person pins something: the places are then their watchers and folders.
	Chosen bool `json:"chosen"`
}

const pinsSetting = "pins"

var errPin = &failure{http.StatusBadRequest, "pin", "A pin has a kind (source, folder, label or watcher) and a ref that is there: the id of a source or a watcher, the name of a folder or a label. At most " + strconv.Itoa(mostPins) + "."}

// places are all that can be pinned, by kind and ref, in the order of the first pins.
func (s *Server) places(ctx context.Context) ([]pin, error) {
	var all []pin
	watchers, err := s.Store.WatcherNames(ctx)
	if err != nil {
		return nil, err
	}
	for _, w := range watchers {
		all = append(all, pin{"watcher", w.ID, w.Name})
	}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	var folders, sources []pin
	for _, sub := range subs {
		if p := (pin{"folder", sub.Folder, sub.Folder}); sub.Folder != "" && !slices.Contains(folders, p) {
			folders = append(folders, p)
		}
		sources = append(sources, pin{"source", sub.ID, sub.Name})
	}
	slices.SortFunc(folders, func(a, b pin) int { return cmp.Compare(a.Ref, b.Ref) })
	all = append(append(all, folders...), sources...)
	labels, err := s.Store.Labels(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range labels {
		all = append(all, pin{"label", l.Label, l.Label})
	}
	return all, nil
}

// pinsNow are the person's pins that are still there. Until they choose, their watchers and folders stand in.
func (s *Server) pinsNow(ctx context.Context) (pinsView, error) {
	out := pinsView{Pins: []pin{}}
	all, err := s.places(ctx)
	if err != nil {
		return out, err
	}
	kept, err := s.Store.Setting(ctx, pinsSetting)
	if errors.Is(err, store.ErrNotFound) {
		for _, p := range all {
			if (p.Kind == "watcher" || p.Kind == "folder") && len(out.Pins) < firstPins {
				out.Pins = append(out.Pins, p)
			}
		}
		return out, nil
	}
	if err != nil {
		return out, err
	}
	var chosen []pin
	if err := json.Unmarshal(kept, &chosen); err != nil {
		return out, err
	}
	out.Chosen = true
	for _, c := range chosen {
		if i := slices.IndexFunc(all, c.same); i >= 0 {
			out.Pins = append(out.Pins, all[i])
		}
	}
	return out, nil
}

func (p pin) same(other pin) bool { return p.Kind == other.Kind && p.Ref == other.Ref }

// keepPins makes these the person's pins, in this order.
func (s *Server) keepPins(ctx context.Context, want []pin) error {
	if len(want) > mostPins {
		return errPin
	}
	all, err := s.places(ctx)
	if err != nil {
		return err
	}
	kept := []pin{}
	for _, p := range want {
		if !slices.ContainsFunc(all, p.same) {
			return errPin
		}
		if !slices.ContainsFunc(kept, p.same) {
			kept = append(kept, pin{Kind: p.Kind, Ref: p.Ref})
		}
	}
	value, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, pinsSetting, value)
}

// movePin follows a folder to its new name.
func (s *Server) movePin(ctx context.Context, kind, from, to string) error {
	now, err := s.Store.Setting(ctx, pinsSetting)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	var pins []pin
	if err := errors.Join(err, json.Unmarshal(now, &pins)); err != nil {
		return err
	}
	for i, p := range pins {
		if p.same(pin{Kind: kind, Ref: from}) {
			pins[i].Ref = to
		}
	}
	value, err := json.Marshal(pins)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, pinsSetting, value)
}

func (s *Server) getPins(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.pinsNow(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

func (s *Server) setPins(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Pins []pin `json:"pins"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.keepPins(r.Context(), in.Pins); err != nil {
		return err
	}
	return s.getPins(w, r, v)
}
