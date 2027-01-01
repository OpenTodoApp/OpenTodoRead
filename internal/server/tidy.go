package server

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// Tidying many sources (OpenSpec: sources, "The fix of a care group" and "Folders proposed for loose sources"): a broken one
// is tried again and looked for on its site, and those without a folder are proposed one.
func (s *Server) tidyRoutes() {
	s.handle("POST /api/v1/sources/{id}/mend", signedIn.demoDenied(), s.mendSource)
	s.handle("GET /api/v1/sources/folders", signedIn, s.looseSources)
}

// What became of a source to mend: it works, it works at a new address, or still not.
const (
	mendWorks = "works"
	mendMoved = "moved"
	mendStill = "still"
)

type mended struct {
	Outcome string `json:"outcome"`
	// URL is where its feed is read from now.
	URL string `json:"url"`
}

func (s *Server) mend(ctx context.Context, id string) (*mended, error) {
	if ok, err := s.Store.Follows(ctx, id); err != nil {
		return nil, err
	} else if !ok {
		return nil, errNotFound
	}
	src, err := s.Store.Source(ctx, id)
	if err != nil {
		return nil, err
	}
	// What the store says then is what is true: a fetch already under way answers nothing here.
	_ = s.Fetcher.One(ctx, *src)
	if src, err = s.Store.Source(ctx, id); err != nil {
		return nil, err
	}
	if src.Failures == 0 {
		return &mended{mendWorks, src.URL}, nil
	}
	still := &mended{mendStill, src.URL}
	site, perr := url.Parse(cmp.Or(src.SiteURL, src.URL))
	// A page is its address, and a closed feed wants its password: neither is looked for elsewhere.
	if login, lerr := s.Store.SourceLogin(id); lerr != nil || login != nil || ctx.Err() != nil || perr != nil || src.List != "" || src.Watch != "" || site.Hostname() == "" {
		return still, nil
	}
	found, err := s.Fetcher.Find(ctx, site.String(), "", nil)
	if err != nil || found.Feed == nil || found.List != "" || found.URL == src.URL || !sameSite(found.URL, site.String()) && !sameSite(found.URL, src.URL) {
		return still, nil
	}
	if _, err := s.Store.SourceByURL(ctx, found.URL); err == nil {
		return still, nil // followed already, as another source
	}
	src.URL, src.ETag, src.LastModified = found.URL, "", ""
	src.Proxy = found.Proxy
	if found.Proxy {
		if err := s.Store.ChooseProxy(ctx, id, true, s.Now()); err != nil {
			return nil, err
		}
	}
	_ = s.Fetcher.One(ctx, *src)
	if src, err = s.Store.Source(ctx, id); err != nil {
		return nil, err
	}
	if src.Failures > 0 {
		return &mended{mendStill, src.URL}, nil
	}
	return &mended{mendMoved, src.URL}, nil
}

// sameSite says whether two addresses are on one site: the same host, or one below the other.
func sameSite(a, b string) bool {
	x, y := hostOf(a), hostOf(b)
	return x != "" && y != "" && (x == y || strings.HasSuffix(x, "."+y) || strings.HasSuffix(y, "."+x))
}

func (s *Server) mendSource(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	done, err := s.mend(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, done)
	return nil
}

// proposedFolder is a folder of the person, and the sources without one that would fit in it.
type proposedFolder struct {
	Folder  string        `json:"folder"`
	Sources []looseSource `json:"sources"`
}

type looseSource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

const (
	// looseSample is how many of the newest articles of a source are compared, closeTo with how many others each.
	looseSample = 10
	closeTo     = 5
	// A folder is proposed when it has at least looseVotes of the articles close to those, and looseShare of them.
	looseVotes = 4
	looseShare = 0.6
	// looseNear is how much of the search's threshold is enough: many articles say together what one alone does not.
	looseNear = 0.8
)

// proposeFolders finds a folder for the sources without one, from the vectors the articles already have.
func (s *Server) proposeFolders(ctx context.Context) ([]proposedFolder, error) {
	out := []proposedFolder{}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	folderOf, loose := map[string]string{}, map[string]store.Subscription{}
	for _, sub := range subs {
		if sub.Folder != "" {
			folderOf[sub.ID] = sub.Folder
		} else if sub.URL != store.SavedSourceURL && sub.URL != store.WebSourceURL {
			loose[sub.ID] = sub
		}
	}
	if len(folderOf) == 0 || len(loose) == 0 {
		return out, nil
	}
	e := s.embedder(ctx)
	if err := s.loadVectors(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return nil, err
	}
	type article struct {
		id int64
		at time.Time
	}
	theirs, sourceOf := map[string][]article{}, map[int64]string{}
	s.vecs.mu.RLock()
	for id, v := range s.vecs.about {
		sourceOf[id] = v.source
		if _, ok := loose[v.source]; ok {
			theirs[v.source] = append(theirs[v.source], article{id, v.published})
		}
	}
	s.vecs.mu.RUnlock()
	by := map[string][]looseSource{}
	for source, articles := range theirs {
		slices.SortFunc(articles, func(a, b article) int { return cmp.Or(b.at.Compare(a.at), cmp.Compare(a.id, b.id)) })
		var ids []int64
		for _, a := range articles[:min(looseSample, len(articles))] {
			ids = append(ids, a.id)
		}
		votes, all := map[string]int{}, 0
		if err := s.Store.VectorsOf(ctx, e.Name(), ids, func(_ int64, vec, _ []byte) {
			for _, near := range s.nearestOf(embed.Decode(vec), looseNear*e.Threshold(), closeTo, folderOf, sourceOf) {
				votes[folderOf[near]]++
				all++
			}
		}); err != nil {
			return nil, err
		}
		best := ""
		for f, n := range votes {
			if best == "" || n > votes[best] || n == votes[best] && f < best {
				best = f
			}
		}
		if best != "" && votes[best] >= looseVotes && float64(votes[best]) >= looseShare*float64(all) {
			by[best] = append(by[best], looseSource{source, loose[source].Name})
		}
	}
	for folder, sources := range by {
		slices.SortFunc(sources, func(a, b looseSource) int {
			return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
		})
		out = append(out, proposedFolder{folder, sources})
	}
	slices.SortFunc(out, func(a, b proposedFolder) int { return cmp.Compare(a.Folder, b.Folder) })
	return out, nil
}

// nearestOf lists the sources in a folder of the articles closest to vec, at least as close as threshold, one for each article.
func (s *Server) nearestOf(vec []float32, threshold float32, limit int, folderOf map[string]string, sourceOf map[int64]string) []string {
	s.vecs.mu.RLock()
	index := s.vecs.index
	s.vecs.mu.RUnlock()
	if index == nil {
		return nil
	}
	var out []string
	for _, h := range index.Search(vec, limit, vindex.Options{Whole: true, Keep: func(id int64) bool { return folderOf[sourceOf[id]] != "" }}) {
		if h.Score >= threshold {
			out = append(out, sourceOf[h.ID])
		}
	}
	return out
}

func (s *Server) looseSources(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.proposeFolders(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"folders": list})
	return nil
}
