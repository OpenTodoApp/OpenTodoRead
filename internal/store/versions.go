package store

import (
	"context"
	"slices"
	"time"
)

// Version is another article on the news of an article of a list.
type Version struct {
	ID                          int64
	SourceID, SourceName, Title string
	Published                   time.Time
	Read                        bool
}

// known is the condition that item i, which the person did nothing with (its state is st), is on news they did
// something with in another article: read it, opened it, put it off, skipped it. That one says where the news is.
// What a rule or "mark all read" did does not count, or news nobody saw would be gone.
const known = `(coalesce(st.touched_at, 0) = 0 AND EXISTS (SELECT 1 FROM story_items a JOIN story_items b ON b.story_id = a.story_id
	JOIN item_states t ON t.item_id = b.item_id WHERE a.item_id = i.id AND t.touched_at > 0))`

// WithVersions fills in the versions of each of items. Articles of one source alone are no versions of each other.
func (s *Store) WithVersions(ctx context.Context, items []Item) error {
	at := make(map[int64]int, len(items))
	ids := make([]int64, len(items))
	for i := range items {
		at[items[i].ID], ids[i] = i, items[i].ID
		items[i].Versions, items[i].story = nil, 0
	}
	// #nosec G202 -- fixed columns and conditions; values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var id, story, published, read int64
		var v Version
		if err := scan(&id, &story, &v.ID, &v.SourceID, &v.SourceName, &v.Title, &published, &read); err != nil {
			return err
		}
		v.Published, v.Read = time.Unix(published, 0), read > 0
		it := &items[at[id]]
		it.Versions, it.story = append(it.Versions, v), story
		return nil
	}, `SELECT a.item_id, a.story_id, i.id, i.source_id, `+sourceName+`, i.title, i.published, coalesce(st.read_at, 0)
		FROM story_items a JOIN story_items b ON b.story_id = a.story_id AND b.item_id != a.item_id JOIN items i ON i.id = b.item_id `+itemJoins+`
		WHERE a.item_id IN (SELECT value FROM json_each(?)) AND `+visible+`
		ORDER BY i.published DESC, i.id DESC`, idList(ids))
	for i := range items {
		it := &items[i]
		if !slices.ContainsFunc(it.Versions, func(v Version) bool { return v.SourceID != it.SourceID || v.SourceName != it.SourceName }) {
			it.Versions, it.story = nil, 0
		}
	}
	return err
}

// itemsOnce is a page of the list of q with each piece of news once.
func (s *Store) itemsOnce(ctx context.Context, q Query) ([]Item, error) {
	var out []Item
	for page := q; ; {
		list, err := s.items(ctx, page)
		if err != nil {
			return nil, err
		}
		if err := s.WithVersions(ctx, list); err != nil {
			return nil, err
		}
		folded, err := s.folded(ctx, q, list)
		if err != nil {
			return nil, err
		}
		for i := range list {
			if !folded[list[i].ID] {
				out = append(out, list[i])
			}
			if len(out) == q.Limit {
				return out, nil
			}
		}
		if len(list) < q.Limit {
			return out, nil
		}
		last := list[len(list)-1].Cursor()
		page.Before = &last
	}
}

// folded says which of list, a page of q, have no row of their own: of the articles on one piece of news that q lists,
// on this page or another, those the person did something with keep theirs, or else the first one has it, with the
// others as its versions. So a page does not depend on the pages before it.
func (s *Store) folded(ctx context.Context, q Query, list []Item) (map[int64]bool, error) {
	out := map[int64]bool{}
	var ids []int64
	for i := range list {
		if len(list[i].Versions) > 0 {
			ids = append(ids, list[i].ID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	q.Before = nil
	from, args := q.where()
	key, keyArgs, way := q.key()
	first, touched := map[int64]int64{}, map[int64]bool{}
	// #nosec G202 -- fixed columns and the filter of Query.where, whose values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var id, story, at int64
		if err := scan(&id, &story, &at); err != nil {
			return err
		}
		if _, ok := first[story]; !ok {
			first[story] = id
		}
		touched[story] = touched[story] || at > 0
		return nil
	}, "SELECT i.id, (SELECT story_id FROM story_items WHERE item_id = i.id) AS story, coalesce(st.touched_at, 0) "+from+`
		AND i.id IN (SELECT b.item_id FROM story_items a JOIN story_items b ON b.story_id = a.story_id
		 WHERE a.item_id IN (SELECT value FROM json_each(?)))
		ORDER BY `+key+" "+way+", i.id "+way, slices.Concat(args, []any{idList(ids)}, keyArgs)...)
	for i := range list {
		it := &list[i]
		out[it.ID] = len(it.Versions) > 0 && it.TouchedAt.IsZero() && (touched[it.story] || first[it.story] != it.ID)
	}
	return out, err
}

// SameNews is ids with the articles on the same news that the person did nothing with.
func (s *Store) SameNews(ctx context.Context, ids []int64) ([]int64, error) {
	out := slices.Clone(ids)
	err := s.each(ctx, func(scan func(...any) error) error {
		var id int64
		if err := scan(&id); err != nil {
			return err
		}
		out = append(out, id)
		return nil
	}, `SELECT DISTINCT b.item_id FROM story_items a JOIN story_items b ON b.story_id = a.story_id
		LEFT JOIN item_states st ON st.item_id = b.item_id
		WHERE a.item_id IN (SELECT value FROM json_each(?1)) AND b.item_id NOT IN (SELECT value FROM json_each(?1))
		AND coalesce(st.touched_at, 0) = 0`, idList(ids))
	return out, err
}
