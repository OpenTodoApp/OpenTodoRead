package server

import (
	"context"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Every article someone follows of the last vecDays gets a vector: from its words when no embedding model is set up,
// from the model otherwise. The vectors of those days are also kept in memory, where comparing all of them takes
// milliseconds.
const (
	vecEvery = 5 * time.Minute
	vecDays  = 30
	vecBatch = 32
	vecMost  = 1000 // articles in one pass
	vecText  = 2000 // characters of an article's text that go into its vector
)

// vectors is the in-memory copy of the vectors of the last vecDays, all of one embedder.
type vectors struct {
	mu    sync.RWMutex
	model string
	byID  map[int64]vectorEntry
	// fresh says the copy was just read from the store: its recent articles may need stories.
	fresh bool
}

type vectorEntry struct {
	source    string
	published time.Time
	vec       []float32
}

// Added says that a fetch kept new articles: their vectors are made now, and the tagger reads them.
func (s *Server) Added() {
	s.wakeVectors()
	s.wakeTagger()
}

func (s *Server) wakeVectors() {
	select {
	case s.vecWake <- struct{}{}:
	default:
	}
}

// embedder is the embedding model the owner set up, or Words.
func (s *Server) embedder(ctx context.Context) embed.Embedder {
	c, ok, err := s.loadAI(ctx)
	if err != nil || !ok || c.EmbedModel == "" {
		return embed.Words{}
	}
	e, err := embed.NewRemote(c.EmbedConfig(), s.ModelHTTP)
	if err != nil {
		return embed.Words{}
	}
	return e
}

func (s *Server) vectorizer(ctx context.Context) {
	tick := time.NewTicker(vecEvery)
	defer tick.Stop()
	for {
		if _, err := s.vectorPass(ctx); err != nil && ctx.Err() == nil {
			s.Log.Warn("making vectors", "error", err)
		}
		if _, err := s.memoryPass(ctx); err != nil && ctx.Err() == nil {
			s.Log.Warn("ordering the memory", "error", err)
		}
		select {
		case <-ctx.Done():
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
	done := 0
	for len(waiting) > 0 {
		batch := waiting[:min(vecBatch, len(waiting))]
		waiting = waiting[len(batch):]
		texts := make([]string, len(batch))
		for i, it := range batch {
			texts[i] = it.Title + "\n\n" + content.Text(it.Content, vecText)
		}
		ectx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		vecs, err := e.Embed(ectx, texts)
		cancel()
		if err != nil {
			return done, err
		}
		for i, it := range batch {
			if err := s.Store.SetVector(ctx, it.ID, e.Name(), embed.Encode(vecs[i])); err != nil {
				return done, err
			}
		}
		s.vecs.mu.Lock()
		for i, it := range batch {
			s.vecs.byID[it.ID] = vectorEntry{source: it.SourceID, published: it.Published, vec: vecs[i]}
		}
		s.vecs.mu.Unlock()
		for _, it := range batch {
			if err := s.cluster(ctx, it.ID, e.Same()); err != nil {
				return done, err
			}
		}
		done += len(batch)
	}
	if done > 0 {
		return done, s.Store.ForgetStories(ctx)
	}
	return done, nil
}

// storyHours is how far apart two articles on the same news can be published.
const storyHours = 48

// cluster puts an article in the story of the closest article of another source published near it, when the two are
// on the same news.
func (s *Server) cluster(ctx context.Context, id int64, same float32) error {
	s.vecs.mu.RLock()
	me, ok := s.vecs.byID[id]
	var best int64
	bestScore := same
	if ok {
		for other, v := range s.vecs.byID {
			if other == id || v.source == me.source || absHours(v.published.Sub(me.published)) > storyHours {
				continue
			}
			if d := embed.Dot(me.vec, v.vec); d >= bestScore {
				best, bestScore = other, d
			}
		}
	}
	s.vecs.mu.RUnlock()
	if best == 0 {
		return nil
	}
	return s.Store.JoinStory(ctx, id, best, s.Now())
}

// clusterRecent puts in stories the articles of the last storyHours that are in none.
func (s *Server) clusterRecent(ctx context.Context, same float32) error {
	floor := s.Now().Add(-storyHours * time.Hour)
	var ids []int64
	s.vecs.mu.RLock()
	for id, v := range s.vecs.byID {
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
	for _, id := range ids {
		if in[id] != 0 {
			continue
		}
		if err := s.cluster(ctx, id, same); err != nil {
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

// loadVectors reads the vectors of model from the store when the copy in memory is of another model, and forgets
// those older than since.
func (s *Server) loadVectors(ctx context.Context, model string, since time.Time) error {
	s.vecs.mu.Lock()
	defer s.vecs.mu.Unlock()
	if s.vecs.model == model {
		for id, v := range s.vecs.byID {
			if v.published.Before(since) {
				delete(s.vecs.byID, id)
			}
		}
		return nil
	}
	byID := map[int64]vectorEntry{}
	err := s.Store.Vectors(ctx, model, since, 0, func(v store.Vector) {
		byID[v.ItemID] = vectorEntry{source: v.SourceID, published: v.Published, vec: embed.Decode(v.Vec)}
	})
	if err != nil {
		return err
	}
	s.vecs.model, s.vecs.byID, s.vecs.fresh = model, byID, true
	return nil
}

// nearest lists the ids of the articles whose vectors are closest to vec, at least as close as threshold, best first.
func (s *Server) nearest(vec []float32, threshold float32, leaveOut int64, limit int) []int64 {
	type scored struct {
		id    int64
		score float32
	}
	var best []scored
	s.vecs.mu.RLock()
	for id, v := range s.vecs.byID {
		if id == leaveOut {
			continue
		}
		if d := embed.Dot(vec, v.vec); d >= threshold {
			best = append(best, scored{id, d})
		}
	}
	s.vecs.mu.RUnlock()
	sort.Slice(best, func(i, j int) bool {
		return best[i].score > best[j].score || (best[i].score == best[j].score && best[i].id > best[j].id)
	})
	ids := make([]int64, 0, min(limit, len(best)))
	for _, b := range best[:min(limit, len(best))] {
		ids = append(ids, b.id)
	}
	return ids
}

// similar lists up to limit articles a person can read that are similar to the article id.
func (s *Server) similar(ctx context.Context, userID string, id int64, limit int) ([]store.Item, error) {
	e := s.embedder(ctx)
	vec, err := s.itemVector(ctx, e, id)
	if err != nil || vec == nil {
		return nil, err
	}
	// More than asked for: some may be of sources the person does not follow.
	items, err := s.Store.ItemsByID(ctx, userID, s.nearest(vec, e.Threshold(), id, 50))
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
	s.vecs.mu.RLock()
	v, ok := s.vecs.byID[id]
	s.vecs.mu.RUnlock()
	if ok {
		return v.vec, nil
	}
	// Older than the days in memory, or not made yet.
	var vec []float32
	err := s.Store.Vectors(ctx, e.Name(), s.Now(), id, func(found store.Vector) { vec = embed.Decode(found.Vec) })
	return vec, err
}

// material finds the articles a question is about: by its words (FTS5) and by its vector, merged by reciprocal rank
// fusion. Without vectors it is the words alone.
func (s *Server) material(ctx context.Context, userID, question string, limit int) ([]store.Item, error) {
	byWords, err := s.Store.Related(ctx, userID, question, limit)
	if err != nil {
		return nil, err
	}
	e := s.embedder(ctx)
	if err := s.loadVectors(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return nil, err
	}
	ectx, cancel := context.WithTimeout(ctx, 30*time.Second)
	q, err := e.Embed(ectx, []string{question})
	cancel()
	if err != nil {
		s.Log.Warn("a question's vector", "error", err)
		return byWords, nil
	}
	// A question is short, so it is compared without the threshold of two articles; the fusion keeps the best.
	byVector, err := s.Store.ItemsByID(ctx, userID, s.nearest(q[0], 0.05, 0, 50))
	if err != nil {
		return nil, err
	}
	return fuse(limit, byWords, byVector[:min(limit, len(byVector))]), nil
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
