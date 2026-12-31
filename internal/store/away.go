package store

import (
	"context"
	"time"
)

// What arrived while the person was away (OpenSpec change welcome-back).

// Arrivals are all the items q lists that came in since q.Fetched, however many, each with the least
// that tells how much each matters (its source, its date, how many sources cover it, whether a rule collected it or it
// follows up something kept). There can be thousands, of which few are then read whole.
func (s *Store) Arrivals(ctx context.Context, q Query) ([]Item, error) {
	from, args := q.where()
	var all []Item
	// The date bounds the walk of the list, whose index is by date: nothing arrives much before it is published. One that
	// does come in late, such as from a source that was down, still counts.
	// #nosec G202 -- fixed columns and the filter of Query.where, whose values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var it Item
		var published int64
		if err := scan(&it.ID, &it.SourceID, &published, &it.story, &it.Covered, &it.Echo, &it.ByRule); err != nil {
			return err
		}
		it.Published = time.Unix(published, 0)
		all = append(all, it)
		return nil
	}, `SELECT i.id, i.source_id, i.published, coalesce((SELECT story_id FROM story_items WHERE item_id = i.id), 0),
		`+coveredBy+`,
		coalesce((SELECT e.memory_id FROM memory_echoes e WHERE e.item_id = i.id LIMIT 1), 0),
		coalesce((SELECT l.label FROM item_labels l WHERE l.item_id = i.id AND l.rule_id != '' LIMIT 1), '')
		`+from+" AND i.published >= ? ORDER BY i.published DESC, i.id DESC", append(args, q.Fetched.Add(-freshFor).Unix())...)
	return all, err
}

// Story is what holds together an item of Arrivals and the others on the same news (0: none).
func (it *Item) Story() int64 { return it.story }

// OnlyArrivals are the articles that are the one thing their source brought since a time, by id.
func (s *Store) OnlyArrivals(ctx context.Context, since time.Time) (map[int64]bool, error) {
	only := map[int64]bool{}
	err := s.each(ctx, func(scan func(...any) error) error {
		var id int64
		if err := scan(&id); err != nil {
			return err
		}
		only[id] = true
		return nil
	}, `SELECT max(i.id) FROM items i WHERE i.published >= ? AND i.fetched_at >= ? AND i.archive = 0 AND NOT `+isAudio+`
		GROUP BY i.source_id HAVING count(*) = 1`, since.Add(-freshFor).Unix(), since.Unix())
	return only, err
}

// LastTouched is when the person last did something with an article; zero when they never did.
func (s *Store) LastTouched(ctx context.Context) (at time.Time, err error) {
	var unix int64
	err = s.rd.QueryRowContext(ctx, "SELECT coalesce(max(touched_at), 0) FROM item_states WHERE touched_at > 0").Scan(&unix)
	if unix > 0 {
		at = time.Unix(unix, 0)
	}
	return at, err
}
