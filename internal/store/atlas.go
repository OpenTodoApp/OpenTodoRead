package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"math"
	"slices"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/names"
)

// The atlas (OpenSpec: entities): the names in the articles and in what is kept, found without a model (package names) or
// told by one. A name is a row for each thing it may mean: "Washington" a place, and a person where the model said so.
// Two rows the person calls one stay two, one pointing at the other, so that it can be taken back.

// atlasVersion is the migration after which rekeyNames runs.
const atlasVersion = 73

// Who says what a name is. A stronger one is never overridden by a weaker one.
const (
	byGuess = iota
	byModel
	byPerson
)

// writingsOf are the rows of a name, its own and those the person says are the same; it takes the name twice.
const writingsOf = "(SELECT ? UNION ALL SELECT id FROM names WHERE same_as = ?)"

// theOne is the name that the row of names at alias stands for.
func theOne(alias string) string {
	return "iif(" + alias + ".same_as != 0, " + alias + ".same_as, " + alias + ".id)"
}

// rekeyNames gives the names found by the model before the atlas their keys, and joins those that are one now ("Italia"
// and "Italy").
func rekeyNames(ctx context.Context, tx *sql.Tx) error {
	type row struct {
		id              int64
		kind, name, key string
	}
	rows, err := all(ctx, tx, "SELECT id, kind, name, key FROM names ORDER BY id", func(r *row) []any { return []any{&r.id, &r.kind, &r.name, &r.key} })
	if err != nil {
		return err
	}
	for _, r := range rows {
		key := names.Key(r.name)
		if key == r.key || key == "" {
			continue
		}
		var other int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM names WHERE key = ? AND kind = ? AND id != ?", key, r.kind, r.id).Scan(&other)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err := tx.ExecContext(ctx, "UPDATE names SET key = ? WHERE id = ?", key, r.id); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		for _, q := range []string{"UPDATE OR IGNORE item_names SET name_id = ? WHERE name_id = ?", "UPDATE watchers SET entity_id = ? WHERE entity_id = ?"} {
			if _, err := tx.ExecContext(ctx, q, other, r.id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM names WHERE id = ?", r.id); err != nil {
			return err
		}
	}
	return nil
}

// nameID is the row of a name that says what it is (kind, empty when nothing does), made when there is none; 0 when it
// has no letters. A guess goes with the row there is, whatever that says; only the model makes a second one.
func nameID(ctx context.Context, tx *sql.Tx, key, written, kind string, sure int) (int64, error) {
	if key == "" {
		return 0, nil
	}
	type row struct {
		id   int64
		kind string
		sure int
	}
	there, err := all(ctx, tx, "SELECT id, kind, sure FROM names WHERE key = ? ORDER BY sure DESC, id", func(r *row) []any { return []any{&r.id, &r.kind, &r.sure} }, key)
	if err != nil {
		return 0, err
	}
	// A subject ("europe") never turns a place into one.
	guessed := func(r row) bool { return r.sure == byGuess && (r.kind == "" || sure == byModel && kind != Topic) }
	pick := slices.IndexFunc(there, func(r row) bool { return r.kind == kind })
	if pick < 0 {
		pick = slices.IndexFunc(there, func(r row) bool { return r.sure == byPerson || guessed(r) })
	}
	if pick < 0 && len(there) > 0 && (sure == byGuess || kind == Topic) {
		pick = 0
	}
	if pick < 0 {
		var id int64
		err := tx.QueryRowContext(ctx, "INSERT INTO names (kind, name, key, sure) VALUES (?, ?, ?, ?) RETURNING id", kind, written, key, sure).Scan(&id)
		return id, err
	}
	r := there[pick]
	if kind != "" && (r.kind != kind && guessed(r) || r.kind == kind && r.sure < sure) {
		if _, err := tx.ExecContext(ctx, "UPDATE names SET kind = ?, sure = max(sure, ?) WHERE id = ?", kind, sure, r.id); err != nil {
			return 0, err
		}
	}
	return r.id, nil
}

// ToName is an article, or something kept, waiting to be read for names.
type ToName struct {
	ID    int64
	Kept  bool
	Title string
	// Content is HTML of an article, and plain text of what is kept.
	Content string
}

// Unnamed lists what was not read for names yet: what is kept first, then the newest articles.
func (s *Store) Unnamed(ctx context.Context, limit int) ([]ToName, error) {
	return all(ctx, s.rd, `SELECT * FROM (SELECT id, 1, title, text FROM memory WHERE id NOT IN (SELECT memory_id FROM kept_named) ORDER BY id DESC LIMIT ?1)
		UNION ALL SELECT * FROM (SELECT i.id, 0, i.title, `+itemContent+` FROM items i `+itemPage+`
			WHERE i.id NOT IN (SELECT item_id FROM items_named) ORDER BY i.id DESC LIMIT ?1)`,
		func(n *ToName) []any { return []any{&n.ID, &n.Kept, &n.Title, &n.Content} }, limit)
}

// Named is what was found in an article or in something kept.
type Named struct {
	ID    int64
	Kept  bool
	Names []names.Name
}

// SetNames records the names of what was read, in the place of those found in it before. What the model said of an
// article stays.
func (s *Store) SetNames(ctx context.Context, read []Named) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, r := range read {
			clear, mark := "DELETE FROM item_names WHERE item_id = ? AND told = 0", "INSERT OR IGNORE INTO items_named SELECT id FROM items WHERE id = ?"
			link := `INSERT INTO item_names (item_id, name_id, times, main) SELECT id, ?2, ?3, ?4 FROM items WHERE id = ?1
				ON CONFLICT DO UPDATE SET times = times + excluded.times, main = max(main, excluded.main)`
			if r.Kept {
				clear, mark = "DELETE FROM kept_names WHERE memory_id = ?", "INSERT OR IGNORE INTO kept_named SELECT id FROM memory WHERE id = ?"
				link = `INSERT INTO kept_names (memory_id, name_id, times, main) SELECT id, ?2, ?3, ?4 FROM memory WHERE id = ?1
					ON CONFLICT DO UPDATE SET times = times + excluded.times, main = max(main, excluded.main)`
			} else if _, err := tx.ExecContext(ctx, "UPDATE item_names SET times = 0 WHERE item_id = ? AND times > 0", r.ID); err != nil {
				return err
			}
			for _, q := range []string{clear, mark} {
				if _, err := tx.ExecContext(ctx, q, r.ID); err != nil {
					return err
				}
			}
			for _, n := range r.Names {
				kind := ""
				switch {
				case n.Place:
					kind = Place
				case n.Person:
					kind = Person
				case n.Org:
					kind = Org
				}
				shown := names.Shown(n.Text)
				id, err := nameID(ctx, tx, n.Key, shown, kind, byGuess)
				if err != nil {
					return err
				}
				if id == 0 {
					continue
				}
				if err := vote(ctx, tx, id, shown); err != nil {
					return err
				}
				if _, err := tx.ExecContext(ctx, link, r.ID, id, n.Times, n.Main()); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// vote counts one more article that writes a name so: the writing that most use is the one shown, in the end.
func vote(ctx context.Context, tx *sql.Tx, id int64, written string) error {
	_, err := tx.ExecContext(ctx, `UPDATE names SET votes = iif(name = ?1, votes + 1, max(votes - 1, 0)), name = iif(name != ?1 AND votes <= 1, ?1, name)
		WHERE id = ?2`, written, id)
	return err
}

// KnownNames are the keys of the names that at least this many articles are about.
func (s *Store) KnownNames(ctx context.Context, articles int) (map[string]bool, error) {
	keys, err := all(ctx, s.rd, `SELECT key FROM names WHERE hidden = 0 AND kind != 'topic' AND
		id IN (SELECT name_id FROM item_names WHERE main = 1 GROUP BY name_id HAVING count(*) >= ?)`, func(k *string) []any { return []any{k} }, articles)
	known := make(map[string]bool, len(keys))
	for _, k := range keys {
		known[k] = true
	}
	return known, err
}

// NameRow is a name as the person left it: Same is the one they joined it to, and Sure says that they said what it is.
type NameRow struct {
	Entity
	Same   int64
	Hidden bool
	Sure   bool
}

// Name reads the row of a name as it is, hidden or joined to another.
func (s *Store) Name(ctx context.Context, id int64) (*NameRow, error) {
	var n NameRow
	err := s.rd.QueryRowContext(ctx, "SELECT id, kind, name, same_as, hidden, sure = 2 FROM names WHERE id = ?", id).Scan(&n.ID, &n.Kind, &n.Name, &n.Same, &n.Hidden, &n.Sure)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &n, err
}

// EntityByID reads one entity, or the one the person says it is another writing of.
func (s *Store) EntityByID(ctx context.Context, id int64) (*Entity, error) {
	n, err := s.Name(ctx, id)
	if err == nil && n.Same != 0 {
		n, err = s.Name(ctx, n.Same)
	}
	if err != nil {
		return nil, err
	}
	if n.Hidden {
		return nil, ErrNotFound
	}
	return &n.Entity, nil
}

// NameChange is what the person says of a name.
type NameChange struct {
	Kind   *string
	Hidden *bool
	// Same is the name it is another writing of; 0 takes it back.
	Same *int64
}

// ErrName says that a name cannot be joined to that one, or cannot be of that kind.
var ErrName = errors.New("name")

// ChangeName records what the person says of a name.
func (s *Store) ChangeName(ctx context.Context, id int64, c NameChange) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var key, kind string
		err := tx.QueryRowContext(ctx, "SELECT key, kind FROM names WHERE id = ?", id).Scan(&key, &kind)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if c.Kind != nil {
			if !slices.Contains([]string{"", Person, Org, Place, Topic}, *c.Kind) {
				return ErrName
			}
			// The same name as a thing of that kind is there already: it is that one.
			var other int64
			err := tx.QueryRowContext(ctx, "SELECT id FROM names WHERE key = ? AND kind = ? AND id != ?", key, *c.Kind, id).Scan(&other)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				if _, err := tx.ExecContext(ctx, "UPDATE names SET kind = ?, sure = ? WHERE id = ?", *c.Kind, byPerson, id); err != nil {
					return err
				}
			case err != nil:
				return err
			default:
				if c.Same == nil {
					c.Same = &other
				}
			}
		}
		if c.Hidden != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE names SET hidden = ? WHERE id = ?", *c.Hidden, id); err != nil {
				return err
			}
		}
		if c.Same == nil {
			return nil
		}
		to := *c.Same
		if to != 0 {
			err := tx.QueryRowContext(ctx, "SELECT iif(same_as != 0, same_as, id) FROM names WHERE id = ? AND hidden = 0", to).Scan(&to)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return err
			}
			if to == id {
				return ErrName
			}
			// Those that were this one are that one too: a name never points at one that points further.
			if _, err := tx.ExecContext(ctx, "UPDATE names SET same_as = ? WHERE same_as = ?", to, id); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE names SET same_as = ? WHERE id = ?", to, id)
		return err
	})
}

// ItemNames are the names an article has, with how many other articles and kept things have each, counted up to most;
// those the article is about first.
func (s *Store) ItemNames(ctx context.Context, itemID int64, most int) ([]ItemName, error) {
	found, err := all(ctx, s.rd, `SELECT e.id, e.kind, e.name, max(l.main), max(l.told), sum(l.times), group_concat(w.key, char(10)),
			(SELECT count(*) FROM (SELECT 1 FROM item_names o WHERE o.name_id IN (SELECT e.id UNION ALL SELECT id FROM names WHERE same_as = e.id) AND o.item_id != ?1 LIMIT ?2)) +
			(SELECT count(*) FROM (SELECT 1 FROM kept_names k JOIN memory m ON m.id = k.memory_id
				WHERE k.name_id IN (SELECT e.id UNION ALL SELECT id FROM names WHERE same_as = e.id) AND m.item_id != ?1 LIMIT ?2))
		FROM item_names l JOIN names w ON w.id = l.name_id AND w.hidden = 0 JOIN names e ON e.id = `+theOne("w")+` AND e.hidden = 0
		WHERE l.item_id = ?1 GROUP BY e.id ORDER BY max(l.main) DESC, sum(l.times) DESC, e.name COLLATE NOCASE, e.id`,
		func(n *itemNameRow) []any {
			return []any{&n.ID, &n.Kind, &n.Name, &n.Main, &n.Told, &n.Times, &n.keys, &n.Others}
		}, itemID, most)
	out := make([]ItemName, len(found))
	for i, n := range found {
		out[i] = n.ItemName
		out[i].Keys = strings.Split(n.keys, "\n")
	}
	return out, err
}

// ItemName is a name of one article; Keys are those of its writings there.
type ItemName struct {
	Entity
	Main, Told    bool
	Times, Others int
	Keys          []string
}

type itemNameRow struct {
	ItemName
	keys string
}

// Tie says in how many articles and kept things two names are together.
type Tie struct {
	A int64 `json:"a"`
	B int64 `json:"b"`
	N int64 `json:"count"`
}

// nearFrom is how many of its newest articles say what a name appears with.
const nearFrom = 2000

// Beside lists the names that appear with one in its articles and in what is kept, those closest to it first: one that is
// everywhere ("United States") comes after one that is mostly there, and one that no other article has is left out, for it leads nowhere.
func (s *Store) Beside(ctx context.Context, id int64, limit int) ([]EntityCount, error) {
	type row struct {
		EntityCount
		everywhere int
	}
	found, err := all(ctx, s.rd, `WITH mine AS (SELECT name_id FROM (SELECT ?1 AS name_id UNION ALL SELECT id FROM names WHERE same_as = ?1)),
		near AS (
			SELECT name_id, count(*) AS n FROM item_names WHERE item_id IN (
				SELECT item_id FROM item_names WHERE name_id IN mine ORDER BY item_id DESC LIMIT ?2) GROUP BY name_id
			UNION ALL
			SELECT k.name_id, count(*) FROM kept_names k JOIN memory m ON m.id = k.memory_id
				WHERE k.memory_id IN (SELECT memory_id FROM kept_names WHERE name_id IN mine) AND m.item_id NOT IN (SELECT item_id FROM items_named) GROUP BY k.name_id)
		SELECT e.id, e.kind, e.name, sum(n) AS n, (SELECT count(*) FROM item_names o WHERE o.name_id = e.id) AS everywhere
		FROM near JOIN names w ON w.id = near.name_id AND w.hidden = 0 JOIN names e ON e.id = `+theOne("w")+` AND e.hidden = 0
		WHERE e.id != ?1 GROUP BY e.id HAVING n > 1 OR everywhere > 1 ORDER BY n DESC, e.id LIMIT 200`,
		func(r *row) []any { return []any{&r.ID, &r.Kind, &r.Name, &r.Count, &r.everywhere} }, id, nearFrom)
	if err != nil {
		return nil, err
	}
	close := func(r row) float64 { return float64(r.Count) / math.Pow(float64(max(r.everywhere, r.Count)), 0.35) }
	slices.SortStableFunc(found, func(a, b row) int {
		return cmp.Or(-cmp.Compare(min(a.Count, 2), min(b.Count, 2)), -cmp.Compare(close(a), close(b)))
	})
	out := []EntityCount{}
	for _, r := range found[:min(limit, len(found))] {
		out = append(out, r.EntityCount)
	}
	return out, nil
}

// Ties are, for each two of these names, in how many of their newest articles and kept things both are.
func (s *Store) Ties(ctx context.Context, ids []int64) ([]Tie, error) {
	return all(ctx, s.rd, `WITH asked AS (SELECT w.id, `+theOne("w")+` AS name FROM names w WHERE w.hidden = 0 AND `+theOne("w")+` IN (SELECT value FROM json_each(?1))),
		l AS MATERIALIZED (SELECT 'i' || o.item_id AS thing, asked.name FROM asked JOIN item_names o ON o.name_id = asked.id
				WHERE o.item_id > (SELECT coalesce(max(id), 0) - 50000 FROM items)
			UNION SELECT 'k' || k.memory_id, asked.name FROM asked JOIN kept_names k ON k.name_id = asked.id JOIN memory m ON m.id = k.memory_id
				WHERE m.item_id NOT IN (SELECT item_id FROM items_named))
		SELECT a.name, b.name, count(*) FROM l a JOIN l b ON b.thing = a.thing AND b.name > a.name GROUP BY 1, 2 ORDER BY 3 DESC, 1, 2`,
		func(t *Tie) []any { return []any{&t.A, &t.B, &t.N} }, idList(ids))
}

// Atlas lists the names with most articles and kept things, of one kind or of all. Each source counts by the square root of its articles, so that
// what several sources write about comes before what one of them puts in every footer.
func (s *Store) Atlas(ctx context.Context, kind string, limit int) ([]EntityCount, error) {
	type row struct {
		EntityCount
		source string
	}
	rows, err := all(ctx, s.rd, `WITH top AS (
			SELECT e.id, e.kind, e.name FROM (SELECT name_id, count(*) AS n FROM item_names GROUP BY name_id
				UNION ALL SELECT name_id, count(*) FROM kept_names GROUP BY name_id) c
			JOIN names w ON w.id = c.name_id AND w.hidden = 0 JOIN names e ON e.id = `+theOne("w")+` AND e.hidden = 0
			WHERE e.kind = ?1 OR ?1 = '' AND e.kind != 'topic'
			GROUP BY e.id ORDER BY sum(c.n) DESC, e.id LIMIT 400),
		mine AS MATERIALIZED (SELECT id AS name, id AS row FROM top UNION ALL SELECT top.id, w.id FROM top CROSS JOIN names w ON w.same_as = top.id AND w.same_as != 0)
		SELECT top.id, top.kind, top.name, c.n, c.source FROM top JOIN (
			SELECT mine.name, i.source_id AS source, count(DISTINCT i.id) AS n FROM mine CROSS JOIN item_names l ON l.name_id = mine.row CROSS JOIN items i ON i.id = l.item_id GROUP BY 1, 2
			UNION ALL SELECT mine.name, 'kept ' || m.source, count(DISTINCT m.id) FROM mine CROSS JOIN kept_names k ON k.name_id = mine.row CROSS JOIN memory m ON m.id = k.memory_id
				WHERE m.item_id NOT IN (SELECT item_id FROM items_named) GROUP BY 1, 2) c ON c.name = top.id`,
		func(r *row) []any { return []any{&r.ID, &r.Kind, &r.Name, &r.Count, &r.source} }, kind)
	if err != nil {
		return nil, err
	}
	weight, of := map[int64]float64{}, map[int64]*EntityCount{}
	for _, r := range rows {
		if of[r.ID] == nil {
			e := r.EntityCount
			e.Count = 0
			of[r.ID] = &e
		}
		of[r.ID].Count += r.Count
		weight[r.ID] += math.Sqrt(float64(r.Count))
	}
	out := []EntityCount{}
	for _, e := range of {
		if e.Count > 1 || len(of) < 30 {
			out = append(out, *e)
		}
	}
	slices.SortFunc(out, func(a, b EntityCount) int {
		return cmp.Or(-cmp.Compare(weight[a.ID], weight[b.ID]), cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return out[:min(limit, len(out))], nil
}

// SearchNames finds the names with a word that starts as typed, those with most articles and kept things first. Topics are found too.
func (s *Store) SearchNames(ctx context.Context, typed, kind string, limit int) ([]EntityCount, error) {
	// A plain key: "usa" starts a name, whatever it is another writing of.
	plain := names.Typed(typed)
	if plain == "" {
		return []EntityCount{}, nil
	}
	like := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(plain) + "%"
	return s.entityCounts(ctx, `SELECT e.id, e.kind, e.name, sum((SELECT count(*) FROM item_names WHERE name_id = w.id)
			+ (SELECT count(*) FROM kept_names k JOIN memory m ON m.id = k.memory_id WHERE k.name_id = w.id AND m.item_id NOT IN (SELECT item_id FROM items_named))) AS n
		FROM names w JOIN names e ON e.id = `+theOne("w")+` AND e.hidden = 0
		WHERE w.hidden = 0 AND (w.key LIKE ?1 ESCAPE '\' OR w.key LIKE '% ' || ?1 ESCAPE '\' OR w.key = ?2) AND (?3 = '' OR e.kind = ?3)
		GROUP BY e.id HAVING n > 0 ORDER BY n DESC, e.name COLLATE NOCASE, e.id LIMIT ?4`, like, names.Key(typed), kind, limit)
}

// Resembling lists the names that may be confused with one: the same words for another kind of thing, its short form, and the whole forms of it.
func (s *Store) Resembling(ctx context.Context, id int64, limit int) ([]EntityCount, error) {
	var key string
	if err := s.rd.QueryRowContext(ctx, "SELECT key FROM names WHERE id = ?", id).Scan(&key); err != nil {
		return nil, err
	}
	parts := strings.Fields(key)
	last := parts[len(parts)-1]
	esc := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(last)
	return s.entityCounts(ctx, `SELECT e.id, e.kind, e.name, (SELECT count(*) FROM item_names WHERE name_id = e.id)
			+ (SELECT count(*) FROM kept_names k JOIN memory m ON m.id = k.memory_id WHERE k.name_id = e.id AND m.item_id NOT IN (SELECT item_id FROM items_named)) AS n
		FROM names e WHERE e.id != ?1 AND e.same_as = 0 AND e.hidden = 0 AND (e.key = ?2 OR e.key = ?3 OR e.key LIKE '% ' || ?4 ESCAPE '\')
		AND (n > 1 OR n > 0 AND e.key IN (?2, ?3)) ORDER BY e.key = ?2 DESC, e.key = ?3 DESC, n DESC, e.id LIMIT ?5`, id, key, last, esc, limit)
}

// Writings lists the names the person says are this one.
func (s *Store) Writings(ctx context.Context, id int64) ([]Entity, error) {
	return all(ctx, s.rd, "SELECT id, kind, name FROM names WHERE same_as = ? ORDER BY name COLLATE NOCASE, id", func(e *Entity) []any { return []any{&e.ID, &e.Kind, &e.Name} }, id)
}

// NameSources lists the sources that write about a name, with how many of their articles do.
func (s *Store) NameSources(ctx context.Context, id int64, limit int) ([]NameSource, error) {
	return all(ctx, s.rd, `SELECT i.source_id, `+sourceName+`, count(DISTINCT i.id) AS n FROM item_names l JOIN items i ON i.id = l.item_id
		JOIN sources s ON s.id = i.source_id JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE l.name_id IN `+writingsOf+` GROUP BY i.source_id ORDER BY n DESC, 2 COLLATE NOCASE, 1 LIMIT ?`,
		func(n *NameSource) []any { return []any{&n.ID, &n.Title, &n.Count} }, id, id, limit)
}

// NameSource is a source that writes about a name.
type NameSource struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Count int    `json:"count"`
}

// KeptNaming lists what is kept that names it, what is about it first, then the newest.
func (s *Store) KeptNaming(ctx context.Context, id int64, limit int) (ids []int64, err error) {
	return all(ctx, s.rd, `SELECT m.id FROM kept_names k JOIN memory m ON m.id = k.memory_id WHERE k.name_id IN `+writingsOf+`
		GROUP BY m.id ORDER BY max(k.main) DESC, m.kept_at DESC, m.id DESC LIMIT ?`, func(n *int64) []any { return []any{n} }, id, id, limit)
}
