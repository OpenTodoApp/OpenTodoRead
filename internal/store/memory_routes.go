package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Route is a question or a subject a person carries, with what they think now, if they said (OpenSpec change routes).
type Route struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	// Answer is what the person thinks now: the last thought among the steps.
	Answer string `json:"answer,omitempty"`
	// Articles is how many kept articles bear on it.
	Articles int `json:"articles"`
	// Line is its steps in short, in order, to draw it and to see which routes share an article.
	Line      []LineStop `json:"line,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	ChangedAt time.Time  `json:"changedAt"`
}

// LineStop is a step in short: a kept thing, or a thought when Kept is 0.
type LineStop struct {
	Kept int64 `json:"kept,omitempty"`
	// Contradicts says that the article does.
	Contradicts bool `json:"contradicts,omitempty"`
}

// Step is one step of a route: a kept article that bears on it, or a thought.
type Step struct {
	ID int64 `json:"id"`
	// Kept is the article; a step without one is a thought.
	Kept *StepKept `json:"kept,omitempty"`
	// Bond is how the article bears on the route: one of Bonds, or empty when not said.
	Bond string `json:"bond,omitempty"`
	// Text is why the article does, or the thought itself.
	Text    string    `json:"text"`
	AddedBy string    `json:"addedBy,omitempty"`
	At      time.Time `json:"at"`
}

// StepKept is what a step shows of its article: the first highlight says what the person saw in it.
type StepKept struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Source   string `json:"source"`
	Category string `json:"category"`
	Quote    string `json:"quote,omitempty"`
}

// Bonds are the ways an article bears on a route.
var Bonds = []string{"supports", "deepens", "contradicts"}

// ErrRoute says that a route or a step is not well formed, and ErrTwice that the article is already in it.
var (
	ErrRoute = errors.New("route")
	ErrTwice = errors.New("already in the route")
)

// MaxRoute is the longest title, in characters.
const MaxRoute = 200

func cleanTitle(q string) (string, error) {
	q = strings.Join(strings.Fields(q), " ")
	if q == "" || utf8.RuneCountInString(q) > MaxRoute {
		return "", ErrRoute
	}
	return q, nil
}

const routeColumns = `q.id, q.title, q.created_at, q.changed_at,
	(SELECT count(*) FROM route_steps s WHERE s.route_id = q.id AND s.memory_id IS NOT NULL),
	coalesce((SELECT s.text FROM route_steps s WHERE s.route_id = q.id AND s.memory_id IS NULL
		ORDER BY s.place DESC, s.id DESC LIMIT 1), '')`

func scanRoute(row interface{ Scan(...any) error }) (*Route, error) {
	var q Route
	var created, changed int64
	if err := row.Scan(&q.ID, &q.Title, &created, &changed, &q.Articles, &q.Answer); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	q.CreatedAt, q.ChangedAt = time.Unix(created, 0), time.Unix(changed, 0)
	return &q, nil
}

// Routes lists the routes, the last changed first.
func (s *Store) Routes(ctx context.Context) ([]Route, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+routeColumns+" FROM routes q ORDER BY q.changed_at DESC, q.id DESC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Route{}
	for rows.Next() {
		q, err := scanRoute(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *q)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	return all, s.drawLines(ctx, all)
}

// drawLines gives each route its line.
func (s *Store) drawLines(ctx context.Context, routes []Route) error {
	at := make(map[int64]*Route, len(routes))
	for i := range routes {
		at[routes[i].ID] = &routes[i]
	}
	rows, err := s.rd.QueryContext(ctx, `SELECT route_id, coalesce(memory_id, 0), bond = 'contradicts' FROM route_steps ORDER BY place, id`)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var stop LineStop
		if err := rows.Scan(&id, &stop.Kept, &stop.Contradicts); err != nil {
			return err
		}
		if r := at[id]; r != nil {
			r.Line = append(r.Line, stop)
		}
	}
	return rows.Err()
}

// KeptBrief reads kept things in short, in the order of ids; one forgotten in the meantime is left out.
func (s *Store) KeptBrief(ctx context.Context, ids []int64) ([]StepKept, error) {
	out := make([]StepKept, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	// Only question marks are joined into the query, one for each id.
	rows, err := s.rd.QueryContext(ctx, `SELECT m.id, m.title, m.source, m.category, `+firstQuote+` FROM memory m
		WHERE m.id IN (?`+strings.Repeat(", ?", len(ids)-1)+`)`, args...) // #nosec G202 -- placeholders only
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	found := make(map[int64]StepKept, len(ids))
	for rows.Next() {
		var k StepKept
		if err := rows.Scan(&k.ID, &k.Title, &k.Source, &k.Category, &k.Quote); err != nil {
			return nil, err
		}
		found[k.ID] = k
	}
	for _, id := range ids {
		if k, ok := found[id]; ok {
			out = append(out, k)
		}
	}
	return out, rows.Err()
}

// firstQuote is the first highlight of the kept thing m.
const firstQuote = `coalesce((SELECT k.quote FROM marks k WHERE k.memory_id = m.id ORDER BY k.at, k.id LIMIT 1), '')`

// RouteOne reads one route with its steps, in order.
func (s *Store) RouteOne(ctx context.Context, id int64) (*Route, []Step, error) {
	q, err := scanRoute(s.rd.QueryRowContext(ctx, "SELECT "+routeColumns+" FROM routes q WHERE q.id = ?", id))
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.rd.QueryContext(ctx, `SELECT s.id, s.bond, s.text, s.added_by, s.created_at, m.id, m.title, m.source,
		m.category, `+firstQuote+`
		FROM route_steps s LEFT JOIN memory m ON m.id = s.memory_id WHERE s.route_id = ? ORDER BY s.place, s.id`, id)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()
	steps := []Step{}
	for rows.Next() {
		var st Step
		var at int64
		var kept sql.NullInt64
		var title, source, category sql.NullString
		var quote string
		if err := rows.Scan(&st.ID, &st.Bond, &st.Text, &st.AddedBy, &at, &kept, &title, &source, &category, &quote); err != nil {
			return nil, nil, err
		}
		st.At = time.Unix(at, 0)
		if kept.Valid {
			st.Kept = &StepKept{ID: kept.Int64, Title: title.String, Source: source.String, Category: category.String, Quote: quote}
		}
		steps = append(steps, st)
	}
	return q, steps, rows.Err()
}

// RouteArticles are the kept things in each route, by route.
func (s *Store) RouteArticles(ctx context.Context) (map[int64][]int64, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT route_id, memory_id FROM route_steps WHERE memory_id IS NOT NULL ORDER BY place, id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[int64][]int64{}
	for rows.Next() {
		var q, k int64
		if err := rows.Scan(&q, &k); err != nil {
			return nil, err
		}
		all[q] = append(all[q], k)
	}
	return all, rows.Err()
}

// AddRoute opens a route, with what the person thinks of it so far, when they say.
func (s *Store) AddRoute(ctx context.Context, title, answer, by string, now time.Time) (int64, error) {
	title, err := cleanTitle(title)
	if err != nil {
		return 0, err
	}
	answer = strings.TrimSpace(answer)
	if len(answer) > MaxNote {
		return 0, ErrRoute
	}
	var id int64
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "INSERT INTO routes (title, created_at, changed_at) VALUES (?, ?, ?)", title, now.Unix(), now.Unix())
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil || answer == "" {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO route_steps (route_id, place, text, added_by, created_at) VALUES (?, 0, ?, ?, ?)", id, answer, by, now.Unix())
		return err
	})
	return id, err
}

// ChangeRoute rewords a route.
func (s *Store) ChangeRoute(ctx context.Context, id int64, title string, now time.Time) error {
	title, err := cleanTitle(title)
	if err != nil {
		return err
	}
	return s.one(ctx, "UPDATE routes SET title = ?, changed_at = ? WHERE id = ?", title, now.Unix(), id)
}

// RemoveRoute removes a route with its steps; what was kept stays.
func (s *Store) RemoveRoute(ctx context.Context, id int64) error {
	return s.one(ctx, "DELETE FROM routes WHERE id = ?", id)
}

// one runs a change to one row, which must be there.
func (s *Store) one(ctx context.Context, query string, args ...any) error {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func checkStep(article bool, bond, text string) error {
	if len(text) > MaxNote || (!article && (text == "" || bond != "")) || (bond != "" && !slices.Contains(Bonds, bond)) {
		return ErrRoute
	}
	return nil
}

// AddStep adds a step to a route: a kept article (keptID) with how it bears on it and why, or, with keptID 0, a
// thought. place is how many steps come before it; nil puts it at the end, where a thought becomes the answer.
func (s *Store) AddStep(ctx context.Context, routeID, keptID int64, bond, text string, place *int, by string, now time.Time) error {
	text = strings.TrimSpace(text)
	if err := checkStep(keptID != 0, bond, text); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var there, kept, twice bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM routes WHERE id = ?),
			? = 0 OR EXISTS (SELECT 1 FROM memory WHERE id = ?),
			EXISTS (SELECT 1 FROM route_steps WHERE route_id = ? AND memory_id = ?)`,
			routeID, keptID, keptID, routeID, keptID).Scan(&there, &kept, &twice); err != nil {
			return err
		}
		switch {
		case !there || !kept:
			return ErrNotFound
		case twice:
			return ErrTwice
		}
		var id int64
		if err := tx.QueryRowContext(ctx, `INSERT INTO route_steps (route_id, place, memory_id, bond, text, added_by, created_at)
			VALUES (?1, (SELECT coalesce(max(place), -1) + 1 FROM route_steps WHERE route_id = ?1), nullif(?2, 0), ?3, ?4, ?5, ?6)
			RETURNING id`, routeID, keptID, bond, text, by, now.Unix()).Scan(&id); err != nil {
			return err
		}
		if place != nil {
			if err := putStep(ctx, tx, routeID, id, *place); err != nil {
				return err
			}
		}
		return touchRoute(ctx, tx, routeID, now)
	})
}

// putStep moves a step so that place others come before it; a place past the end is the end.
func putStep(ctx context.Context, tx *sql.Tx, routeID, id int64, place int) error {
	if place < 0 {
		return ErrRoute
	}
	rows, err := tx.QueryContext(ctx, "SELECT id FROM route_steps WHERE route_id = ? AND id <> ? ORDER BY place, id", routeID, id)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var order []int64
	for rows.Next() {
		var other int64
		if err := rows.Scan(&other); err != nil {
			return err
		}
		order = append(order, other)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for i, step := range slices.Insert(order, min(place, len(order)), id) {
		if _, err := tx.ExecContext(ctx, "UPDATE route_steps SET place = ? WHERE id = ?", i, step); err != nil {
			return err
		}
	}
	return nil
}

func touchRoute(ctx context.Context, tx *sql.Tx, id int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, "UPDATE routes SET changed_at = ? WHERE id = ?", now.Unix(), id)
	return err
}

// StepChange is what to change of a step; nil leaves that one as it is.
type StepChange struct {
	// Bond is how the article bears on its route, Text why, or the thought.
	Bond, Text *string
	// Place is how many steps come before it.
	Place *int
}

// ChangeStep changes a step. by is who changes it: words the person changes are theirs from then on; moving a step
// does not say who wrote it.
func (s *Store) ChangeStep(ctx context.Context, id int64, c StepChange, by string, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var route int64
		var article bool
		var oldBond, oldText string
		err := tx.QueryRowContext(ctx, "SELECT route_id, memory_id IS NOT NULL, bond, text FROM route_steps WHERE id = ?", id).
			Scan(&route, &article, &oldBond, &oldText)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if c.Bond != nil {
			oldBond = *c.Bond
		}
		if c.Text != nil {
			oldText = strings.TrimSpace(*c.Text)
		}
		if err := checkStep(article, oldBond, oldText); err != nil {
			return err
		}
		if c.Bond != nil || c.Text != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE route_steps SET bond = ?, text = ?, added_by = ? WHERE id = ?", oldBond, oldText, by, id); err != nil {
				return err
			}
		}
		if c.Place != nil {
			if err := putStep(ctx, tx, route, id, *c.Place); err != nil {
				return err
			}
		}
		return touchRoute(ctx, tx, route, now)
	})
}

// RemoveStep takes a step out of its route.
func (s *Store) RemoveStep(ctx context.Context, id int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var route int64
		err := tx.QueryRowContext(ctx, "DELETE FROM route_steps WHERE id = ? RETURNING route_id", id).Scan(&route)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		return touchRoute(ctx, tx, route, now)
	})
}
