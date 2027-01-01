package server

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// Every article of a followed source of the last vecDays, and every article kept, gets vectors: one of the whole
// article, and one of each of its passages when it is long, made by the built-in model, or by the model the owner set
// up, or from its words. Those vectors are also in the vector index in memory (package vindex): an exact scan while
// there are few, a graph once there are many, saved in the data folder (graphs.go).
const (
	vecEvery = 5 * time.Minute
	vecDays  = 365
	vecBatch = 32
	vecMost  = 1000  // articles in one pass
	vecText  = 2000  // characters of an article's text that go into the vector of the whole article
	vecRead  = 30000 // characters of an article's text that are searched, passage by passage
	// passagesMost is how many passages of an article are searched; of a kept thing, keptPassagesMost.
	passagesMost     = 24
	keptPassagesMost = 96
)

// vectors are the vectors of the articles of the last vecDays and of those kept, all of one embedder: in index, the
// first of the whole article, then those of its passages; in about, what is known of each article.
type vectors struct {
	mu    sync.RWMutex
	model string
	index vindex.Index
	about map[int64]articleAbout
	// fresh says the copy was just read from the store: its recent articles may need stories.
	fresh bool
}

type articleAbout struct {
	source    string
	published time.Time
	kept      bool
}

// vectorsOf is the vectors of the article id, if it has some.
func (s *Server) vectorsOf(id int64) (embed.Packed, bool) {
	s.vecs.mu.RLock()
	defer s.vecs.mu.RUnlock()
	if s.vecs.index == nil {
		return embed.Packed{}, false
	}
	return s.vecs.index.Get(id)
}

// Added says that a fetch kept new articles: their pages are read when wanted, their vectors are made now, and the
// tagger reads them.
func (s *Server) Added() {
	s.wakePages()
	s.wakeVectors()
	s.wakeTagger()
}

// wakeVectors says that there is a new text, an article's or a kept one's: it gets its vector, and is read for names.
func (s *Server) wakeVectors() {
	s.wakeNames()
	select {
	case s.vecWake <- struct{}{}:
	default:
	}
}

func (s *Server) vectorizer(ctx context.Context) {
	tick := time.NewTicker(vecEvery)
	defer tick.Stop()
	// The memory is ordered beside the vectors: a slow model that places what is kept does not hold up new articles.
	var ordering sync.WaitGroup
	defer ordering.Wait()
	var busy atomic.Bool
	order := func() {
		defer busy.Store(false)
		if err := s.Observe.Run(ctx, jobMemory, func(ctx context.Context) error { _, err := s.memoryPass(ctx); return err }); err != nil && ctx.Err() == nil {
			s.Log.Warn("ordering the memory", "error", err)
		}
	}
	for {
		if err := s.Observe.Run(ctx, jobVectors, func(ctx context.Context) error { _, err := s.vectorPass(ctx); return err }); err != nil && ctx.Err() == nil {
			s.Log.Warn("making vectors", "error", err)
		}
		if busy.CompareAndSwap(false, true) {
			ordering.Go(order)
		}
		select {
		case <-ctx.Done():
			s.vecs.mu.RLock()
			index, model := s.vecs.index, s.vecs.model
			s.vecs.mu.RUnlock()
			s.saveGraph(index, model)
			return
		case <-tick.C:
		case <-s.vecWake:
		}
	}
}

// vectorPass makes the vectors that are missing, and says how many it made.
func (s *Server) vectorPass(ctx context.Context) (int, error) {
	e := s.embedder(ctx)
	since := s.Now().Add(-vecDays * 24 * time.Hour)
	if err := s.loadVectors(ctx, e.Name(), since); err != nil {
		return 0, err
	}
	s.vecs.mu.Lock()
	fresh := s.vecs.fresh
	s.vecs.fresh = false
	s.vecs.mu.Unlock()
	if fresh {
		// Vectors made before stories existed, or by another model: put the recent ones in stories now.
		if err := s.clusterRecent(ctx, e.Same()); err != nil {
			return 0, err
		}
	}
	waiting, err := s.Store.Unembedded(ctx, e.Name(), since, vecMost)
	if err != nil {
		return 0, err
	}
	done, titles := 0, map[int64]embed.Title{}
	for len(waiting) > 0 {
		batch := waiting[:min(vecBatch, len(waiting))]
		waiting = waiting[len(batch):]
		texts := make([]articleText, len(batch))
		for i, it := range batch {
			texts[i] = articleText{it.Title, content.Bare(content.Text(it.Content, vecRead))}
		}
		docs, passages, err := s.embedArticles(ctx, e, texts, passagesMost)
		if err != nil {
			return done, err
		}
		for i, it := range batch {
			if err := s.Store.SetVector(ctx, it.ID, e.Name(), embed.Encode(docs[i]), passages[i].Bytes()); err != nil {
				return done, err
			}
		}
		s.vecs.mu.Lock()
		for i, it := range batch {
			s.vecs.about[it.ID] = articleAbout{source: it.Origin, published: it.Published, kept: it.Published.Before(since)}
			s.vecs.index.Put(it.ID, embed.Pack([][]float32{docs[i]}).Join(passages[i]))
		}
		s.vecs.mu.Unlock()
		for _, it := range batch {
			if err := s.cluster(ctx, it.ID, e.Same(), titles); err != nil {
				return done, err
			}
		}
		done += len(batch)
	}
	if done == vecMost {
		s.wakeVectors() // more are waiting: the next pass starts at once
	} else {
		s.tidyVectors()
	}
	if done > 0 {
		return done, s.Store.ForgetStories(ctx)
	}
	return done, nil
}

// embedPatiently asks for vectors nobody is searching with, waiting for a busy model as long as the person does.
func (s *Server) embedPatiently(ctx context.Context, e embed.Embedder, texts []string) ([][]float32, error) {
	ctx, cancel := context.WithTimeout(ctx, s.modelWait(ctx))
	defer cancel()
	return e.Embed(ctx, texts)
}

// articleText is what an article's vectors are made of.
type articleText struct{ title, text string }

// embedArticles makes the vector of each whole article, of its title and the start of its text, and those of its
// passages when it has more than one, at most most of them.
func (s *Server) embedArticles(ctx context.Context, e embed.Embedder, articles []articleText, most int) ([][]float32, []embed.Packed, error) {
	var texts []string
	starts := make([]int, len(articles)+1)
	for i, a := range articles {
		texts = append(texts, a.title+"\n\n"+truncate(a.text, vecText))
		if ps := embed.Passages(a.title, a.text, embed.PassageSize, most); len(ps) > 1 {
			texts = append(texts, ps...)
		}
		starts[i+1] = len(texts)
	}
	vecs := make([][]float32, 0, len(texts))
	for len(vecs) < len(texts) {
		batch := texts[len(vecs):min(len(texts), len(vecs)+vecBatch)]
		got, err := s.embedPatiently(ctx, e, batch)
		if err != nil {
			return nil, nil, err
		}
		vecs = append(vecs, got...)
	}
	docs := make([][]float32, len(articles))
	passages := make([]embed.Packed, len(articles))
	for i := range articles {
		docs[i] = vecs[starts[i]]
		passages[i] = embed.Pack(vecs[starts[i]+1 : starts[i+1]])
	}
	return docs, passages, nil
}

// storyHours is how far apart two articles on the same news can be published.
const storyHours = 48

// sameNews says whether two articles are on the same news, and how surely. Close vectors alone say that they are on one
// subject ("how to start with a new iPhone", twice), and two accounts of one event can use other words: so the titles
// count as much as the texts, and must share three telling words. Texts that are all but the same need no title.
//
// Measured on the front pages of 29 newspapers and magazines in English and Italian (915 articles, December 2026):
// vectors at Same and above alone found 19 pairs, 3 of them on other news, and missed most of what several of them carried.
func sameNews(vectors, same float32, title, other embed.Title) (sure float32, ok bool) {
	alike, shared := title.Alike(other)
	sure = vectors + alike
	return sure, vectors >= same+0.15 || shared >= 3 && sure >= same+0.35
}

// farthest is how far below the embedder's Same the vectors of two articles on the same news can be.
const farthest = 0.35

// cluster puts an article in the story of the article of another source, published near it, that is most surely on the
// same news. It joins a story only when it is on the same news as at least half of its articles: else one near the
// last would draw in the next, up to all there is on a subject. The titles it reads stay in titles, for the next one.
func (s *Server) cluster(ctx context.Context, id int64, same float32, titles map[int64]embed.Title) error {
	// Only the articles published near it are compared: an exact scan of a few days, not a search of the year.
	near := map[int64]float32{}
	s.vecs.mu.RLock()
	me, ok := s.vecs.about[id]
	if mine, has := s.vecs.index.Get(id); ok && has {
		q := mine.Vec(0)
		for other, v := range s.vecs.about {
			if other == id || v.source == me.source || absHours(v.published.Sub(me.published)) > storyHours {
				continue
			}
			if h, has := s.vecs.index.Compare(other, q, vindex.Options{Whole: true}); has && h.Score >= same-farthest {
				near[other] = h.Score
			}
		}
	}
	s.vecs.mu.RUnlock()
	if len(near) == 0 {
		return nil
	}
	var unread []int64
	for _, x := range append(slices.Collect(maps.Keys(near)), id) {
		if titles[x] == nil {
			unread = append(unread, x)
		}
	}
	read, err := s.Store.Titles(ctx, unread)
	if err != nil {
		return err
	}
	for x, title := range read {
		titles[x] = embed.TitleOf(title)
	}
	type match struct {
		id   int64
		sure float32
	}
	var found []match
	var ids []int64
	for other, score := range near {
		if sure, ok := sameNews(score, same, titles[id], titles[other]); ok {
			found, ids = append(found, match{other, sure}), append(ids, other)
		}
	}
	if len(found) == 0 {
		return nil
	}
	told, err := s.Store.Tales(ctx, ids)
	if err != nil {
		return err
	}
	in := map[int64]int{} // how many of each story are on the same news
	for _, t := range told {
		in[t.Story]++
	}
	slices.SortFunc(found, func(a, b match) int {
		return cmp.Or(cmp.Compare(b.sure, a.sure), cmp.Compare(a.id, b.id))
	})
	for _, m := range found {
		if t := told[m.id]; t.Story == 0 || 2*in[t.Story] >= t.Of {
			return s.Store.JoinStory(ctx, id, m.id, s.Now())
		}
	}
	return nil
}

// clusterRecent puts in stories the articles of the last storyHours that are in none.
func (s *Server) clusterRecent(ctx context.Context, same float32) error {
	floor := s.Now().Add(-storyHours * time.Hour)
	var ids []int64
	s.vecs.mu.RLock()
	for id, v := range s.vecs.about {
		if !v.published.Before(floor) {
			ids = append(ids, id)
		}
	}
	s.vecs.mu.RUnlock()
	slices.Sort(ids) // oldest first, as they arrived
	in, err := s.Store.Stories(ctx, ids)
	if err != nil {
		return err
	}
	titles := map[int64]embed.Title{}
	for _, id := range ids {
		if in[id] != 0 {
			continue
		}
		if err := s.cluster(ctx, id, same, titles); err != nil {
			return err
		}
	}
	return nil
}

func absHours(d time.Duration) float64 {
	if d < 0 {
		d = -d
	}
	return d.Hours()
}

// loadVectors reads the vectors of model from the store when those in memory are of another model, and forgets those
// older than since.
func (s *Server) loadVectors(ctx context.Context, model string, since time.Time) error {
	s.vecs.mu.Lock()
	defer s.vecs.mu.Unlock()
	if s.vecs.model == model {
		// What is older is forgotten, except what is kept.
		for id, v := range s.vecs.about {
			if v.published.Before(since) && !v.kept {
				delete(s.vecs.about, id)
				s.vecs.index.Remove(id)
			}
		}
		return nil
	}
	index := vindex.NewMemory(1, s.articleVectors(model))
	about := map[int64]articleAbout{}
	err := s.Store.Vectors(ctx, model, since, 0, func(v store.Vector) {
		about[v.ItemID] = articleAbout{source: v.Origin, published: v.Published, kept: v.Kept}
		index.Put(v.ItemID, embed.Pack([][]float32{embed.Decode(v.Vec)}).Join(embed.Unpack(v.Passages)))
	})
	if err != nil {
		return err
	}
	s.loadGraph(index, model)
	s.vecs.model, s.vecs.index, s.vecs.about, s.vecs.fresh = model, index, about, true
	return nil
}

// nearest lists the ids of the articles whose vectors are closest to vec, at least as close as threshold, best first.
func (s *Server) nearest(vec []float32, threshold float32, leaveOut int64, limit int) []int64 {
	s.vecs.mu.RLock()
	index := s.vecs.index
	s.vecs.mu.RUnlock()
	if index == nil {
		return nil
	}
	var ids []int64
	for _, h := range index.Search(vec, limit, vindex.Options{Whole: true, Keep: func(id int64) bool { return id != leaveOut }}) {
		if h.Score >= threshold {
			ids = append(ids, h.ID)
		}
	}
	return ids
}

// similar lists up to limit articles a person can read that are similar to the article id.
func (s *Server) similar(ctx context.Context, id int64, limit int) ([]store.Item, error) {
	e := s.embedder(ctx)
	vec, err := s.itemVector(ctx, e, id)
	if err != nil || vec == nil {
		return nil, err
	}
	// More than asked for: some may be of sources the person does not follow.
	items, err := s.Store.ItemsByID(ctx, s.nearest(vec, e.Threshold(), id, 50))
	if err != nil {
		return nil, err
	}
	return items[:min(limit, len(items))], nil
}

// itemVector is the vector of the article id made by e, or nil when it has none yet.
func (s *Server) itemVector(ctx context.Context, e embed.Embedder, id int64) ([]float32, error) {
	if err := s.loadVectors(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return nil, err
	}
	if v, ok := s.vectorsOf(id); ok {
		return v.Vec(0), nil
	}
	// Older than the days in memory, or not made yet.
	var vec []float32
	err := s.Store.Vectors(ctx, e.Name(), s.Now(), id, func(found store.Vector) { vec = embed.Decode(found.Vec) })
	return vec, err
}

// fuse merges ranked lists by reciprocal rank fusion (k = 60): an article high in either list, or in both, comes first.
func fuse(limit int, lists ...[]store.Item) []store.Item {
	score := map[int64]float64{}
	item := map[int64]store.Item{}
	var order []int64
	for _, list := range lists {
		for rank, it := range list {
			if _, ok := item[it.ID]; !ok {
				item[it.ID] = it
				order = append(order, it.ID)
			}
			score[it.ID] += 1 / float64(60+rank+1)
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return score[order[i]] > score[order[j]] })
	out := make([]store.Item, 0, min(limit, len(order)))
	for _, id := range order[:min(limit, len(order))] {
		out = append(out, item[id])
	}
	return out
}

// articleVectors reads the exact vectors of articles for the index, which keeps only what finds them in memory.
func (s *Server) articleVectors(model string) vindex.Loader {
	return func(ids []int64) map[int64]embed.Packed {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		out := make(map[int64]embed.Packed, len(ids))
		err := s.Store.VectorsOf(ctx, model, ids, func(id int64, vec, passages []byte) {
			out[id] = embed.Pack([][]float32{embed.Decode(vec)}).Join(embed.Unpack(passages))
		})
		if err != nil {
			s.Log.Warn("reading vectors", "error", err)
		}
		return out
	}
}
