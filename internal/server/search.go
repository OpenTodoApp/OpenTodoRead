package server

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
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
var standOut = 2.0

// keptVectors are the vectors of everything kept, of one embedder: the first of the whole kept thing, then those of
// its passages.
type keptVectors struct {
	mu    sync.RWMutex
	model string
	index vindex.Index
}

func (k *keptVectors) add(id int64, vecs embed.Packed) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.index != nil {
		k.index.Put(id, vecs)
		if t, ok := k.index.(vindex.Tidier); ok {
			t.Tidy()
		}
	}
}

// loadKept reads the vectors of what is kept from the store when those in memory are of another model.
func (s *Server) loadKept(ctx context.Context, model string) error {
	s.kept.mu.Lock()
	defer s.kept.mu.Unlock()
	if s.kept.model == model && s.kept.index != nil {
		return nil
	}
	index := vindex.NewMemory(2, func(ids []int64) map[int64]embed.Packed {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		out := make(map[int64]embed.Packed, len(ids))
		err := s.Store.KeptVectorsOf(ctx, model, ids, func(id int64, vec, passages []byte) {
			out[id] = embed.Pack([][]float32{embed.Decode(vec)}).Join(embed.Unpack(passages))
		})
		if err != nil {
			s.Log.Warn("reading kept vectors", "error", err)
		}
		return out
	})
	err := s.Store.KeptPassages(ctx, model, func(id int64, vec, passages []byte) {
		index.Put(id, embed.Pack([][]float32{embed.Decode(vec)}).Join(embed.Unpack(passages)))
	})
	if err != nil {
		return err
	}
	index.Tidy()
	s.kept.model, s.kept.index = model, index
	return nil
}

// floor is the least similarity of a question to what it finds by vector alone.
func floor(e embed.Embedder) float32 { return e.Threshold() * 0.4 }

type scored struct {
	id    int64
	score float32
}

// best keeps the scores at least least, best first, at most searchMost, and within searchSpread of the first.
func hits(found []vindex.Hit) []scored {
	all := make([]scored, len(found))
	for i, h := range found {
		all[i] = scored{h.ID, h.Score}
	}
	return all
}

func best(all []scored, least float32) []int64 {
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

// background are texts on everything and nothing in particular. How close a question is to them says how close it is
// to any text at all: a match must stand out from them by standOut standard deviations, whether a person has kept
// five things or five thousand.
var background = []string{
	"The government presented its budget for next year after long negotiations.",
	"Il governo ha presentato la legge di bilancio dopo una lunga trattativa.",
	"Heavy rain and wind are expected across the north this weekend.",
	"Previste piogge e vento forte al nord nel fine settimana.",
	"The team won the final match of the season in front of its fans.",
	"La squadra ha vinto la partita davanti ai suoi tifosi.",
	"A new study looks at how children learn to read at school.",
	"Uno studio racconta come i bambini imparano a leggere.",
	"The company reported higher profits and plans to hire more staff.",
	"L'azienda ha chiuso l'anno con utili in crescita e nuove assunzioni.",
	"The museum opens a new exhibition of paintings from the last century.",
	"Il museo apre una mostra di dipinti del secolo scorso.",
	"Doctors recommend regular exercise and a balanced diet.",
	"I medici consigliano attività fisica e un'alimentazione equilibrata.",
	"The city council approved a plan for new roads and parks.",
	"Il consiglio comunale ha approvato nuove strade e parchi.",
	"A software update fixes several bugs and improves performance.",
	"Un aggiornamento del programma corregge errori e lo rende più veloce.",
	"Prices of food and energy rose again last month.",
	"I prezzi di cibo ed energia sono saliti ancora il mese scorso.",
	"The festival brings music and theatre to the old town every summer.",
	"Il festival porta musica e teatro nel centro storico ogni estate.",
	"Scientists observed a rare bird in the mountains.",
	"Gli scienziati hanno osservato un uccello raro in montagna.",
	"The airline cancelled flights because of a strike.",
	"La compagnia aerea ha cancellato voli per uno sciopero.",
	"A new book tells the story of a family over three generations.",
	"Un nuovo romanzo racconta la storia di una famiglia in tre generazioni.",
	"The court will decide on the case next month.",
	"Il tribunale deciderà sul caso il mese prossimo.",
	"Farmers worry about the harvest after a dry spring.",
	"Il ministro ha incontrato i sindacati per parlare di lavoro.",
}

// backgrounds are the vectors of background, by embedder.
var backgrounds sync.Map // name → [][]float32

// standing is the least similarity a question's match must have to stand out: floor, or standOut standard deviations
// above the question's mean similarity to background, whichever is higher.
func (s *Server) standing(ctx context.Context, e embed.Embedder, q []float32) float32 {
	least := floor(e)
	vecs, ok := backgrounds.Load(e.Name())
	if !ok {
		ectx, cancel := context.WithTimeout(ctx, 30*time.Second)
		got, err := e.Embed(ectx, background)
		cancel()
		if err != nil || len(got) != len(background) {
			return least
		}
		vecs, _ = backgrounds.LoadOrStore(e.Name(), got)
	}
	var sum, sq float64
	all := vecs.([][]float32)
	for _, v := range all {
		sum += float64(embed.Dot(q, v))
	}
	mean := sum / float64(len(all))
	for _, v := range all {
		d := float64(embed.Dot(q, v)) - mean
		sq += d * d
	}
	return max(least, float32(mean+standOut*math.Sqrt(sq/float64(len(all)))))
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
	s.vecs.mu.RLock()
	index := s.vecs.index
	s.vecs.mu.RUnlock()
	return best(hits(index.Search(q, searchMost, vindex.Options{})), s.standing(ctx, e, q)), nil
}

// material finds the articles a question is about, best first: by its words and by its vector.
func (s *Server) material(ctx context.Context, question string, limit int) ([]store.Item, error) {
	byWords, err := s.Store.Related(ctx, question, limit)
	if err != nil {
		return nil, err
	}
	e := s.embedder(ctx)
	ids, err := s.articlesByVector(ctx, e, question)
	if err != nil {
		return nil, err
	}
	byVector, err := s.Store.ItemsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	return fuse(limit, byWords, byVector[:min(limit, len(byVector))]), nil
}

// keptByVector finds kept things close to the subject, by the whole or by any passage, best first.
func (s *Server) keptByVector(ctx context.Context, subject string) ([]int64, error) {
	e := s.embedder(ctx)
	if err := s.loadKept(ctx, e.Name()); err != nil {
		return nil, err
	}
	q := s.queryVector(ctx, e, subject)
	if q == nil {
		return nil, nil
	}
	s.kept.mu.RLock()
	index := s.kept.index
	s.kept.mu.RUnlock()
	return best(hits(index.Search(q, searchMost, vindex.Options{})), s.standing(ctx, e, q)), nil
}
