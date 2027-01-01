package store

import (
	"context"
	"database/sql"
	"errors"
	"html"
	"strings"
	"time"
)

// collectionsVersion is the migration after which routesIntoCollections runs.
const collectionsVersion = 54

// oldStep is a step of a route as it was before 54: a kept thing, or a thought when kept is 0.
type oldStep struct {
	kept       int64
	bond, text string
}

// routesIntoCollections makes each route a person carried a collection with the same name and its articles in the same
// order, and drops the routes. Why an article was there, and a thought, which came after an article, go to the note of
// that article under the name of the route; the thoughts of a route without articles become a page of the memory, so
// that nothing written is lost. It is written for the tables as they are at 54.
func routesIntoCollections(ctx context.Context, tx *sql.Tx) error {
	type route struct {
		id, created, changed int64
		title                string
	}
	routes, err := all(ctx, tx, "SELECT id, created_at, changed_at, title FROM routes ORDER BY id",
		func(r *route) []any { return []any{&r.id, &r.created, &r.changed, &r.title} })
	if err != nil {
		return err
	}
	for _, r := range routes {
		steps, err := all(ctx, tx, `SELECT coalesce(memory_id, 0), bond, text FROM route_steps WHERE route_id = ?
			ORDER BY place, id`, func(s *oldStep) []any { return []any{&s.kept, &s.bond, &s.text} }, r.id)
		if err != nil {
			return err
		}
		articles, notes, loose := byArticle(r.title, steps)
		if len(articles) == 0 && len(loose) > 0 {
			if err := keepThoughts(ctx, tx, r.title, loose, r.changed); err != nil {
				return err
			}
			continue
		}
		var last int64
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(place), 0) FROM item_labels WHERE label = ?", r.title).Scan(&last); err != nil {
			return err
		}
		for i, kept := range articles {
			if note := strings.Join(notes[kept], "\n\n"); note != "" {
				if _, err := tx.ExecContext(ctx, "UPDATE memory SET note = trim(note || char(10, 10) || ?, char(10)) WHERE id = ?", note, kept); err != nil {
					return err
				}
				if err := reindexKept(ctx, tx, kept); err != nil {
					return err
				}
			}
			item, err := itemOfKept(ctx, tx, kept)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label, added_at, place) VALUES (?, ?, ?, ?)
				ON CONFLICT DO UPDATE SET by_ai = 0, place = excluded.place`, item, r.title, r.created, last+int64(i)+1); err != nil {
				return err
			}
		}
		if len(articles) > 0 {
			if err := ownLabel(ctx, tx, r.title, time.Unix(r.changed, 0)); err != nil {
				return err
			}
		}
	}
	_, err = tx.ExecContext(ctx, "DROP TABLE route_steps; DROP TABLE routes")
	return err
}

// byArticle are the kept things of a route in order, what was written of each, and the thoughts when there is no
// article to put them with.
func byArticle(title string, steps []oldStep) (articles []int64, notes map[int64][]string, loose []string) {
	notes = map[int64][]string{}
	for _, s := range steps {
		if s.kept == 0 {
			if s.text == "" {
				continue
			}
			if len(articles) == 0 {
				loose = append(loose, s.text)
				continue
			}
			last := articles[len(articles)-1]
			notes[last] = append(notes[last], title+": "+s.text)
			continue
		}
		articles = append(articles, s.kept)
		for _, thought := range loose { // what was thought before the first article
			notes[s.kept] = append(notes[s.kept], title+": "+thought)
		}
		loose = nil
		said := title
		if s.bond != "" {
			said += " (" + s.bond + ")"
		}
		if s.text != "" {
			said += ": " + s.text
		}
		if said != title {
			notes[s.kept] = append(notes[s.kept], said)
		}
	}
	return articles, notes, loose
}

// itemOfKept is the article a kept thing is the copy of; one that never was an article, a web page or a book's
// highlights, becomes one among the saved pages, read already, so that it can be in a collection.
func itemOfKept(ctx context.Context, tx *sql.Tx, kept int64) (id int64, err error) {
	err = tx.QueryRowContext(ctx, "SELECT i.id FROM memory m JOIN items i ON i.id = m.item_id WHERE m.id = ?", kept).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	var source string
	err = tx.QueryRowContext(ctx, "SELECT id FROM sources WHERE url = ?", SavedSourceURL).Scan(&source)
	if errors.Is(err, sql.ErrNoRows) {
		source = NewID()
		_, err = tx.ExecContext(ctx, `INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at)
			SELECT ?, ?, 'Saved', '', ?, kept_at, kept_at FROM memory WHERE id = ?`, source, SavedSourceURL, int64(DefaultEvery/time.Second), kept)
	}
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO subscriptions (source_id, folder, created_at) SELECT ?, '', kept_at FROM memory WHERE id = ?
		ON CONFLICT DO NOTHING`, source, kept); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO items (source_id, guid, url, title, author, content, summary, published, fetched_at)
		SELECT ?, 'kept:' || id, url, title, author, content, substr(text, 1, 300), iif(published > 0, published, kept_at), kept_at
		FROM memory WHERE id = ?`, source, kept)
	if err != nil {
		return 0, err
	}
	if id, err = res.LastInsertId(); err != nil {
		return 0, err
	}
	for _, q := range []string{
		"INSERT INTO items_fts (rowid, title, body) SELECT ?1, title, author || ' ' || text FROM memory WHERE id = ?2",
		"INSERT INTO item_states (item_id, read_at, opened_at, touched_at) SELECT ?1, kept_at, kept_at, kept_at FROM memory WHERE id = ?2",
		"UPDATE memory SET item_id = ?1 WHERE id = ?2",
	} {
		if _, err := tx.ExecContext(ctx, q, id, kept); err != nil {
			return 0, err
		}
	}
	return id, nil
}

// keepThoughts puts what was thought on a route without articles on a page of the memory.
func keepThoughts(ctx context.Context, tx *sql.Tx, title string, thoughts []string, at int64) error {
	var page strings.Builder
	for _, t := range thoughts {
		page.WriteString("<p>" + html.EscapeString(t) + "</p>")
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO memory (url, title, published, content, text, kept_at) VALUES ('', ?, ?, ?, ?, ?)`,
		title, at, page.String(), keptText(page.String(), ""), at)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	return reindexKept(ctx, tx, id)
}

// all reads every row of a query into values, at the places into gives.
func all[T any](ctx context.Context, tx interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, query string, into func(*T) []any, args ...any) ([]T, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []T
	for rows.Next() {
		var v T
		if err := rows.Scan(into(&v)...); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
