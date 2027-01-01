package store

import (
	"context"
	"encoding/json"
	"time"
)

// ToMap is an article or a kept thing to put on the map of the galaxy. Kept is its id in the memory, or 0; Item the
// article's, or 0 for what was kept from elsewhere.
type ToMap struct {
	Item, Kept   int64
	Title, Start string // Start is the beginning of its text
	// Source is the source it came from, empty for what was kept.
	Source string
	Vec    []byte
}

// ToMap calls each with what has a vector of model: everything kept, then the newest articles published since then
// that the person follows and did not keep, at most limit in all.
func (s *Store) ToMap(ctx context.Context, model string, since time.Time, limit int, each func(ToMap)) error {
	rows, err := s.rd.QueryContext(ctx, `SELECT * FROM (SELECT item_id, id, title, substr(text, 1, 240), '', vec FROM memory
		WHERE vec_model = ?1 AND vec IS NOT NULL ORDER BY kept_at DESC, id DESC LIMIT ?3)
		UNION ALL SELECT * FROM (SELECT i.id, 0, i.title, substr(i.summary, 1, 240), i.source_id, v.vec FROM vectors v JOIN items i ON i.id = v.item_id
		JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE v.model = ?1 AND i.published >= ?2 AND NOT `+isKept+` ORDER BY i.published DESC, i.id DESC LIMIT ?3)
		LIMIT ?3`, model, since.Unix(), limit)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var m ToMap
		if err := rows.Scan(&m.Item, &m.Kept, &m.Title, &m.Start, &m.Source, &m.Vec); err != nil {
			return err
		}
		each(m)
	}
	return rows.Err()
}

// OnMap is what the map says of an article or a kept thing.
type OnMap struct {
	Item, Kept    int64
	Title, Source string
	Published     time.Time
	// SourceID is empty for what was kept from elsewhere.
	SourceID string
	// Read says it was read or opened; Later that it is put off.
	Read, Later bool
	// Collections are those it is in, by name.
	Collections []string
}

// OnMap reads the articles items the person can read, and the kept things kept, in no order. An article kept since
// comes with the id of what was kept.
func (s *Store) OnMap(ctx context.Context, items, kept []int64) ([]OnMap, error) {
	// #nosec G202 -- fixed parts of SQL; every value is bound
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, coalesce((SELECT max(k.id) FROM memory k WHERE k.item_id = i.id), 0), i.title,
		`+sourceName+`, i.published, coalesce(st.read_at, 0) > 0, coalesce(st.later_at, 0) > 0,
		i.source_id, `+collectionsOf("i.id")+`
		FROM items i `+itemJoins+` WHERE i.id IN (SELECT value FROM json_each(?)) AND `+visible+`
		UNION ALL SELECT 0, m.id, m.title, m.source, m.published, 1, 0, '',
		iif(m.category = '', '[]', json_array(m.category)) FROM memory m WHERE m.id IN (SELECT value FROM json_each(?))`,
		idList(items), idList(kept))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := make([]OnMap, 0, len(items)+len(kept))
	for rows.Next() {
		var m OnMap
		var published int64
		var in string
		if err := rows.Scan(&m.Item, &m.Kept, &m.Title, &m.Source, &published, &m.Read, &m.Later, &m.SourceID, &in); err != nil {
			return nil, err
		}
		if in != "[]" {
			if err := json.Unmarshal([]byte(in), &m.Collections); err != nil {
				return nil, err
			}
		}
		m.Published = time.Unix(published, 0)
		all = append(all, m)
	}
	return all, rows.Err()
}

// SourcesOnSameNews says, for each source followed, how many of its articles published since then are on a piece of news that
// another source followed carried too: with each, and with any ("").
func (s *Store) SourcesOnSameNews(ctx context.Context, since time.Time) (map[string]map[string]int, error) {
	out := map[string]map[string]int{}
	err := s.each(ctx, func(scan func(...any) error) error {
		var id, other string
		var n int
		if err := scan(&id, &other, &n); err != nil {
			return err
		}
		if out[id] == nil {
			out[id] = map[string]int{}
		}
		out[id][other] = n
		return nil
	}, `WITH same AS (SELECT DISTINCT i.source_id AS mine, o.source_id AS theirs, i.id FROM items i
		JOIN story_items a ON a.item_id = i.id JOIN story_items b ON b.story_id = a.story_id JOIN items o ON o.id = b.item_id
		JOIN subscriptions x ON x.source_id = i.source_id JOIN subscriptions y ON y.source_id = o.source_id
		WHERE i.published >= ? AND o.source_id != i.source_id)
		SELECT mine, theirs, count(*) FROM same GROUP BY 1, 2
		UNION ALL SELECT mine, '', count(DISTINCT id) FROM same GROUP BY 1`, since.Unix())
	return out, err
}
