package server

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Search by meaning (OpenSpec change semantic-search): a question finds articles and kept things by its words (FTS5)
// and by its vector, compared with the vector of each whole article and of each of its passages; the two lists are
// merged by reciprocal rank fusion. What is kept is searched forever, articles for vecDays and when saved.

const (
	// searchMost is how many articles or kept things the vectors propose to the fusion.
	searchMost = 50
	// searchSpread is how far below the best a vector's match may be and still be proposed: a question close to one
	// article and far from all the others proposes that one alone.
	searchSpread = 0.2
)

// standOut is how many standard deviations above the mean of all a match must be: what is close to everything is close
// to nothing in particular.
var standOut = 1.7

// keptVectors is the in-memory copy of the vectors of everything kept, by everyone, of one embedder.
type keptVectors struct {
	mu    sync.RWMutex
	model string
	byID  map[int64]keptEntry
}

type keptEntry struct {
	user string
	vecs embed.Packed // the whole kept thing, then its passages
}

func (k *keptVectors) add(id int64, user string, vecs embed.Packed) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.byID != nil {
		k.byID[id] = keptEntry{user, vecs}
	}
}

// loadKept reads the vectors of what is kept from the store when the copy in memory is of another model.
func (s *Server) loadKept(ctx context.Context, model string) error {
	s.kept.mu.Lock()
	defer s.kept.mu.Unlock()
	if s.kept.model == model && s.kept.byID != nil {
		return nil
	}
	byID := map[int64]keptEntry{}
	err := s.Store.KeptPassages(ctx, model, func(id int64, user string, vec, passages []byte) {
		byID[id] = keptEntry{user, embed.Pack([][]float32{embed.Decode(vec)}).Join(embed.Unpack(passages))}
	})
	if err != nil {
		return err
	}
	s.kept.model, s.kept.byID = model, byID
	return nil
}

// floor is the least similarity of a question to what it finds by vector alone.
func floor(e embed.Embedder) float32 { return e.Threshold() * 0.4 }

type scored struct {
	id    int64
	score float32
}

// best keeps the scores at least least, within searchSpread of the first and well above the others (standOut
// standard deviations above their mean, when there are enough to tell), best first, at most searchMost.
func best(all []scored, least float32) []int64 {
	if len(all) >= 10 {
		var mean, sq float64
		for _, s := range all {
			mean += float64(s.score)
		}
		mean /= float64(len(all))
		for _, s := range all {
			sq += (float64(s.score) - mean) * (float64(s.score) - mean)
		}
		least = max(least, float32(mean+standOut*math.Sqrt(sq/float64(len(all)))))
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].score > all[j].score || (all[i].score == all[j].score && all[i].id > all[j].id)
	})
	var ids []int64
	for _, s := range all {
		if s.score < least || (len(ids) > 0 && s.score < all[0].score-searchSpread) || len(ids) == searchMost {
			break
		}
		ids = append(ids, s.id)
	}
	return ids
}

// queryVector is the vector of a question, or nil when the embedder cannot make it now.
func (s *Server) queryVector(ctx context.Context, e embed.Embedder, question string) []float32 {
	ectx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	q, err := e.Embed(ectx, []string{question})
	if err != nil || len(q) != 1 {
		s.Log.Warn("a question's vector", "error", err)
		return nil
	}
	return q[0]
}

// articlesByVector lists the ids of the articles closest to the question, by the whole article or by any passage.
func (s *Server) articlesByVector(ctx context.Context, e embed.Embedder, question string) ([]int64, error) {
	if err := s.loadVectors(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return nil, err
	}
	q := s.queryVector(ctx, e, question)
	if q == nil {
		return nil, nil
	}
	var all []scored
	s.vecs.mu.RLock()
	for id, v := range s.vecs.byID {
		if d, at := v.vecs.Best(q); at >= 0 {
			all = append(all, scored{id, d})
		}
	}
	s.vecs.mu.RUnlock()
	return best(all, floor(e)), nil
}

// material finds the articles a question is about, best first: by its words and by its vector.
func (s *Server) material(ctx context.Context, userID, question string, limit int) ([]store.Item, error) {
	byWords, err := s.Store.Related(ctx, userID, question, limit)
	if err != nil {
		return nil, err
	}
	e := s.embedder(ctx)
	ids, err := s.articlesByVector(ctx, e, question)
	if err != nil {
		return nil, err
	}
	byVector, err := s.Store.ItemsByID(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	return fuse(limit, byWords, byVector[:min(limit, len(byVector))]), nil
}

// keptByVector finds kept things of a person close to the subject, by the whole or by any passage, best first.
func (s *Server) keptByVector(ctx context.Context, userID, subject string) ([]int64, error) {
	e := s.embedder(ctx)
	if err := s.loadKept(ctx, e.Name()); err != nil {
		return nil, err
	}
	q := s.queryVector(ctx, e, subject)
	if q == nil {
		return nil, nil
	}
	var all []scored
	s.kept.mu.RLock()
	for id, k := range s.kept.byID {
		if k.user != userID {
			continue
		}
		if d, at := k.vecs.Best(q); at >= 0 {
			all = append(all, scored{id, d})
		}
	}
	s.kept.mu.RUnlock()
	return best(all, floor(e)), nil
}
