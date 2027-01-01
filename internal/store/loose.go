package store

import (
	"context"
	"time"
)

// What is in no collection, and what is in one, for the suggestions of where a thing belongs (OpenSpec change tidy-up).

// Loose is something the person set apart, kept or put off, and never filed.
type Loose struct {
	// Item is its article, 0 for a page or a book; Kept is its id in the memory, 0 for what is only put off.
	Item, Kept int64
	Title      string
	Start      string // of its text
	Source     string
	Published  time.Time
	Vec        []byte
}

// inNone is the condition that the item in the column named is in no collection but those the AI made for a while.
func inNone(id string) string {
	return "NOT EXISTS (SELECT 1 FROM item_labels l WHERE l.item_id = " + id + " AND NOT " + temporary("l.label") + ")"
}

// LooseThings are the newest things kept or put off that are in no collection, each with its vector of model if it has
// one.
func (s *Store) LooseThings(ctx context.Context, model string, limit int) (all []Loose, err error) {
	// #nosec G202 -- fixed conditions
	err = s.each(ctx, func(scan func(...any) error) error {
		var l Loose
		var at, published int64
		if err := scan(&l.Item, &l.Kept, &l.Title, &l.Start, &l.Source, &published, &at, &l.Vec); err != nil {
			return err
		}
		if published > 0 {
			l.Published = time.Unix(published, 0)
		}
		all = append(all, l)
		return nil
	}, `SELECT iif(EXISTS (SELECT 1 FROM items i WHERE i.id = m.item_id), m.item_id, 0), m.id, m.title, substr(m.text, 1, 200), m.source, m.published, m.kept_at,
			iif(m.vec_model = ?1, m.vec, NULL)
		FROM memory m WHERE m.category = '' AND (m.item_id = 0 OR `+inNone("m.item_id")+`)
		UNION ALL
		SELECT i.id, 0, i.title, substr(i.summary, 1, 200), `+sourceName+`, i.published, st.later_at, (SELECT v.vec FROM vectors v WHERE v.item_id = i.id AND v.model = ?1)
		FROM items i `+itemJoins+` WHERE st.later_at > 0 AND coalesce(st.read_at, 0) = 0 AND `+visible+` AND NOT `+isKept+` AND `+inNone("i.id")+`
		ORDER BY 7 DESC, 2 DESC, 1 DESC LIMIT ?2`, model, limit)
	return all, err
}

// Filed is the vector of something in a collection.
type Filed struct {
	Label string
	Item  int64
	Vec   []byte
}

// FiledThings are the newest things the person, or a rule, put in a collection of theirs, with their vectors of model.
func (s *Store) FiledThings(ctx context.Context, model string, limit int) (all []Filed, err error) {
	// #nosec G202 -- fixed conditions
	err = s.each(ctx, func(scan func(...any) error) error {
		var f Filed
		if err := scan(&f.Label, &f.Item, &f.Vec); err != nil {
			return err
		}
		all = append(all, f)
		return nil
	}, `SELECT label, item, vec FROM (
			SELECT l.label, l.item_id AS item, v.vec, l.added_at AS at FROM item_labels l JOIN vectors v ON v.item_id = l.item_id AND v.model = ?1
				WHERE l.by_ai = 0 AND NOT `+temporary("l.label")+`
			UNION ALL
			SELECT m.category, m.item_id, m.vec, m.kept_at FROM memory m WHERE m.category != '' AND m.vec_model = ?1 AND m.vec IS NOT NULL AND NOT `+temporary("m.category")+`
		) ORDER BY at DESC LIMIT ?2`, model, limit)
	return all, err
}

// FiledIn is how many of these articles and kept things are in each collection.
func (s *Store) FiledIn(ctx context.Context, items, kept []int64) (map[string]int, error) {
	in := map[string]int{}
	// #nosec G202 -- a fixed subquery
	return in, s.each(ctx, func(scan func(...any) error) error {
		var label string
		var n int
		if err := scan(&label, &n); err != nil {
			return err
		}
		in[label] = n
		return nil
	}, `SELECT l.value, count(*) FROM (
			SELECT `+collectionsOf("j.value")+` AS labels FROM json_each(?) j
			UNION ALL
			SELECT iif(m.item_id > 0, `+keptCollections+`, json_array(m.category)) FROM memory m WHERE m.id IN (SELECT value FROM json_each(?))
		) x, json_each(x.labels) l GROUP BY l.value`, idList(items), idList(kept))
}
