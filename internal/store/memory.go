package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Kept is something a person keeps for good: a copy of an article, its place among their categories, their note, and
// what they highlighted in it (OpenSpec change memory).
type Kept struct {
	ID     int64  `json:"id"`
	ItemID int64  `json:"itemId,omitempty"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Author string `json:"author,omitempty"`
	Source string `json:"source"`
	// Published is absent when the page does not say.
	Published time.Time `json:"published,omitzero"`
	// LinkOnly says that this is a web page whose text could not be read: only its title and address are kept.
	LinkOnly bool `json:"linkOnly,omitempty"`
	// Waiting says that Read has yet to read its text from its page, and will.
	Waiting bool `json:"waiting,omitempty"`
	// OnlyHighlights says that this is a book, or another thing without an address, brought in from another app: its text
	// is what was highlighted in it.
	OnlyHighlights bool `json:"onlyHighlights,omitempty"`
	// Content is the safe HTML; only a thing read on its own has it.
	Content  string `json:"content,omitempty"`
	Category string `json:"category"`
	// Collections are all those it is in: its category, and those its article was put in.
	Collections []string  `json:"collections"`
	PlacedBy    string    `json:"placedBy,omitempty"`
	Note        string    `json:"note,omitempty"`
	KeptAt      time.Time `json:"keptAt"`
	// Marks are all its highlights when read on its own; in a list, only the first.
	Marks []Mark `json:"marks"`
	// Counts, for a list.
	MarkCount int `json:"markCount"`
	NoteCount int `json:"noteCount"`
}

// Mark is a highlight in something kept, with the note beside it.
type Mark struct {
	ID    int64     `json:"id"`
	Quote string    `json:"quote"`
	At    int       `json:"at"`
	Note  string    `json:"note,omitempty"`
	When  time.Time `json:"createdAt"`
	Kept  int64     `json:"keptId"`
	Title string    `json:"title,omitempty"` // of what it is in, in a list of marks
	// Question and Hide are what the person is asked before they see it again: a question, or the quote without some of its
	// words, by their place in it.
	Question string `json:"question,omitempty"`
	Hide     []int  `json:"hide,omitempty"`
	// Resting is until when it does not come back by itself; Never says that it does not at all.
	Resting time.Time `json:"restingUntil,omitzero"`
	Never   bool      `json:"never,omitempty"`
}

// Category is a place in the memory and how many things it holds, its own and those below it.
type Category struct {
	Path string `json:"path"`
	N    int    `json:"n"`
	// Last is the title of what came last in a category at the top, below it too, and Picture its picture.
	Last    string `json:"last,omitempty"`
	Picture string `json:"picture,omitempty"`
}

// ErrMemory says that what was asked of the memory is not well formed.
var ErrMemory = errors.New("memory")

// MaxNote is the longest note, and MaxQuote the longest highlight.
const (
	MaxNote  = 4000
	MaxQuote = 16000
)

// CleanCategory turns "Tecnologia / Database" into "Tecnologia/Database": parts trimmed, empty parts dropped.
func CleanCategory(path string) (string, error) {
	var parts []string
	for _, p := range strings.Split(path, "/") {
		if p = strings.Join(strings.Fields(p), " "); p != "" {
			parts = append(parts, p)
		}
	}
	c := strings.Join(parts, "/")
	if len(parts) > 4 || len(c) > 120 {
		return "", ErrMemory
	}
	return c, nil
}

// Keep copies an item into the person's memory, with its plain text; keeping it again gives the same one back.
func (s *Store) Keep(ctx context.Context, it *Item, category, placedBy string, now time.Time) (*Kept, error) {
	category, err := CleanCategory(category)
	if err != nil {
		return nil, err
	}
	var id int64
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		if id, err = keep(ctx, tx, it, category, placedBy, now); err == nil {
			err = touched(ctx, tx, it.ID, now)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.KeptOne(ctx, id)
}

// touched notes that the person did something with an article.
func touched(ctx context.Context, tx *sql.Tx, id int64, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO item_states (item_id, touched_at) VALUES (?, ?)
		ON CONFLICT DO UPDATE SET touched_at = excluded.touched_at`, id, now.Unix())
	return err
}

// keep copies an item into the memory inside tx, unless it is there, and gives its id there.
func keep(ctx context.Context, tx *sql.Tx, it *Item, category, placedBy string, now time.Time) (id int64, err error) {
	err = tx.QueryRowContext(ctx, "SELECT id FROM memory WHERE item_id = ? AND item_id > 0", it.ID).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	if id, err = adoptPage(ctx, tx, it); id > 0 || err != nil {
		return id, err
	}
	from := it.SourceName
	if site := Site(it.URL); site != "" {
		// A page saved by hand is from its site, not from "Saved".
		if err := tx.QueryRowContext(ctx, "SELECT iif(url = ?, ?, ?) FROM sources WHERE id = ?", SavedSourceURL,
			site, from, it.SourceID).Scan(&from); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO memory (item_id, url, title, author, source, published, content,
		text, category, placed_by, kept_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, it.ID, it.URL, it.Title,
		it.Author, from, it.Published.Unix(), it.Content, keptText(it.Content, it.Summary), category, placedBy, now.Unix())
	if err != nil {
		return 0, err
	}
	if id, err = res.LastInsertId(); err != nil {
		return 0, err
	}
	if category != "" && placedBy == "" {
		if err := ownLabel(ctx, tx, category, now); err != nil {
			return 0, err
		}
	}
	return id, reindexKept(ctx, tx, id)
}

// adoptPage makes the page kept from the article's own address, if there is one, the kept copy of the article; 0 when
// there is none.
func adoptPage(ctx context.Context, tx *sql.Tx, it *Item) (int64, error) {
	ids, err := sameAddress(ctx, tx, "memory", it.URL)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		var text string
		err := tx.QueryRowContext(ctx, "UPDATE memory SET item_id = ? WHERE id = ? AND item_id = 0 RETURNING text", it.ID, id).Scan(&text)
		if errors.Is(err, sql.ErrNoRows) {
			continue // kept from another article with the same address
		}
		if err == nil && text == "" {
			err = retextKept(ctx, tx, id, it.Content, keptText(it.Content, it.Summary))
		}
		return id, err
	}
	return 0, nil
}

// Page is a web page to keep. Without Text, only its title and address are.
type Page struct {
	URL, Title, Author, Source string
	Published                  time.Time // zero when the page does not say
	Content, Text              string
}

// plain is the page's text as highlights point into it: the app finds them in the words its HTML shows.
func (p Page) plain() string {
	return keptText(p.Content, strings.Join(strings.Fields(p.Text), " "))
}

// KeepPage keeps a web page that is no article of a source. One that is kept already stays as it is, and only gets its
// text if it had none.
func (s *Store) KeepPage(ctx context.Context, p Page, category string, now time.Time) (*Kept, error) {
	category, err := CleanCategory(category)
	if err != nil {
		return nil, err
	}
	text := p.plain()
	var published int64
	if !p.Published.IsZero() {
		published = p.Published.Unix()
	}
	var id int64
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		ids, err := sameAddress(ctx, tx, "memory", p.URL)
		if err != nil {
			return err
		}
		if len(ids) > 0 {
			id = ids[0]
			if text == "" {
				return nil
			}
			res, err := tx.ExecContext(ctx, `UPDATE memory SET title = ?, author = ?, source = ?, published = ?
				WHERE id = ? AND text = '' AND item_id = 0`, p.Title, p.Author, p.Source, published, id)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return nil
			}
			return retextKept(ctx, tx, id, p.Content, text)
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO memory (url, title, author, source, published, content, text, category,
			kept_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, p.URL, p.Title, p.Author, p.Source, published, p.Content, text, category, now.Unix())
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		return reindexKept(ctx, tx, id)
	})
	if err != nil {
		return nil, err
	}
	return s.KeptOne(ctx, id)
}

// keptText is the plain text of something kept, which its highlights point into.
func keptText(html, summary string) string {
	if text := strings.Join(strings.Fields(content.Text(html, content.MaxText)), " "); text != "" {
		return text
	}
	return summary
}

// reindexKept writes what search finds of a kept thing: its title, its text, and its highlights and notes.
func reindexKept(ctx context.Context, tx *sql.Tx, id int64) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM memory_fts WHERE rowid = ?", id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO memory_fts (rowid, title, body, marks)
		SELECT m.id, m.title, m.text, m.note || ' ' || coalesce((SELECT group_concat(k.quote || ' ' || k.note, ' ')
		FROM marks k WHERE k.memory_id = m.id), '') FROM memory m WHERE m.id = ?`, id)
	return err
}

var keptColumns = `m.id, m.item_id, m.url, m.title, m.author, m.source, m.published, m.category, m.placed_by, m.note, m.kept_at,
	(SELECT count(*) FROM marks k WHERE k.memory_id = m.id),
	(SELECT count(*) FROM marks k WHERE k.memory_id = m.id AND k.note != '') + (m.note != ''),
	m.item_id = 0 AND m.text = '', m.text = '' AND EXISTS (SELECT 1 FROM kept_waiting w WHERE w.memory_id = m.id),
	m.item_id = 0 AND m.url = '', iif(m.item_id > 0, ` + keptCollections + `, iif(m.category = '', '[]', json_array(m.category)))`

var keptCollections = collectionsOf("m.item_id")

func scanKept(row interface{ Scan(...any) error }, content *string) (*Kept, error) {
	var k Kept
	var published, keptAt int64
	var in string
	dest := []any{&k.ID, &k.ItemID, &k.URL, &k.Title, &k.Author, &k.Source, &published, &k.Category, &k.PlacedBy,
		&k.Note, &keptAt, &k.MarkCount, &k.NoteCount, &k.LinkOnly, &k.Waiting, &k.OnlyHighlights, &in}
	if content != nil {
		dest = append(dest, content)
	}
	if err := row.Scan(dest...); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	if k.KeptAt = time.Unix(keptAt, 0); published != 0 {
		k.Published = time.Unix(published, 0)
	}
	return &k, json.Unmarshal([]byte(in), &k.Collections)
}

// KeptOne reads one kept thing with its content and every highlight.
func (s *Store) KeptOne(ctx context.Context, id int64) (*Kept, error) {
	var content string
	k, err := scanKept(s.rd.QueryRowContext(ctx, "SELECT "+keptColumns+", m.content FROM memory m WHERE m.id = ?",
		id), &content)
	if err != nil {
		return nil, err
	}
	k.Content = content
	k.Marks, err = s.marks(ctx, "WHERE k.memory_id = ? ORDER BY k.at, k.id", id)
	return k, err
}

const markColumns = "k.id, k.quote, k.at, k.note, k.created_at, k.memory_id, k.question, k.hide, k.rests_days, k.rests_until"

// scanMark scans markColumns, then what follows them into more.
func scanMark(rows *sql.Rows, more ...any) (m Mark, err error) {
	var at, days, until int64
	var hide string
	if err := rows.Scan(append([]any{&m.ID, &m.Quote, &m.At, &m.Note, &at, &m.Kept, &m.Question, &hide, &days, &until}, more...)...); err != nil {
		return m, err
	}
	m.When = time.Unix(at, 0)
	if m.Never = days < 0; until > 0 {
		m.Resting = time.Unix(until, 0)
	}
	return m, json.Unmarshal([]byte(hide), &m.Hide)
}

func (s *Store) marks(ctx context.Context, where string, args ...any) ([]Mark, error) {
	// #nosec G202 -- where is a constant of this package; values are parameters
	rows, err := s.rd.QueryContext(ctx, "SELECT "+markColumns+`, m.title
		FROM marks k JOIN memory m ON m.id = k.memory_id `+where, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Mark{}
	for rows.Next() {
		var title string
		m, err := scanMark(rows, &title)
		if err != nil {
			return nil, err
		}
		m.Title = title
		all = append(all, m)
	}
	return all, rows.Err()
}

// MemoryQuery is what to list of a person's memory: words searched in titles, texts, highlights and notes; a category
// and what is below it ("-" for what is not placed yet); and the page, kept before Before (an id).
type MemoryQuery struct {
	Search string // a text whose words are looked for
	// Terms must all hold, beside Search: a search as a person writes it.
	Terms    words.Query
	Category string
	Before   int64
	Now      time.Time // for what Terms ask of the last days
	Limit    int
	// AnyWord finds what has any of the words, not all of them.
	AnyWord bool
	// Ranked lists what has the words best first (bm25), not newest first.
	Ranked bool
	// IDs, when not nil, lists only these, in no order: the caller orders them.
	IDs []int64
	// Pages lists only what is no article of a source: web pages and books.
	Pages bool
}

// Memory lists what a person kept, newest first, each with its first highlight.
func (s *Store) Memory(ctx context.Context, q MemoryQuery) ([]Kept, error) {
	where, args := []string{"1"}, []any{}
	m := matchQuery(q.Search)
	if q.AnyWord {
		m = strings.ReplaceAll(strings.TrimSuffix(m, "*"), `" "`, `" OR "`)
	}
	from, order := "memory m", "m.kept_at DESC, m.id DESC"
	switch {
	case q.IDs != nil:
		if len(q.IDs) == 0 {
			return []Kept{}, nil
		}
		where = append(where, "m.id IN (?"+strings.Repeat(", ?", len(q.IDs)-1)+")")
		for _, id := range q.IDs {
			args = append(args, id)
		}
	case m != "" && q.Ranked:
		from, order = "memory m JOIN (SELECT rowid, rank FROM memory_fts WHERE memory_fts MATCH ?) f ON f.rowid = m.id", "f.rank, m.id DESC"
		args = append([]any{m}, args...)
	case m != "":
		where = append(where, "m.id IN (SELECT rowid FROM memory_fts WHERE memory_fts MATCH ?)")
		args = append(args, m)
	}
	found, foundArgs := memorySearch.where(q.Terms, q.Now, 0)
	where, args = append(where, found...), append(args, foundArgs...)
	switch q.Category {
	case "":
	case "-":
		where = append(where, unplaced)
	default:
		where = append(where, keptWithin)
		args = append(args, itemWithinArgs(q.Category)...)
	}
	if q.Pages {
		where = append(where, "m.item_id = 0")
	}
	if q.Before > 0 {
		where = append(where, "(m.kept_at, m.id) < (SELECT b.kept_at, b.id FROM memory b WHERE b.id = ?)")
		args = append(args, q.Before)
	}
	if q.Limit <= 0 || q.Limit > 200 {
		q.Limit = 50
	}
	// #nosec G202 -- from, order and where are fixed fragments of this function; values go in args.
	rows, err := s.rd.QueryContext(ctx, "SELECT "+keptColumns+" FROM "+from+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY "+order+" LIMIT ?", append(args, q.Limit)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Kept{}
	for rows.Next() {
		k, err := scanKept(rows, nil)
		if err != nil {
			return nil, err
		}
		all = append(all, *k)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].MarkCount == 0 {
			all[i].Marks = []Mark{}
			continue
		}
		if all[i].Marks, err = s.marks(ctx, "WHERE k.memory_id = ? ORDER BY k.at, k.id LIMIT 1", all[i].ID); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// Categories lists the collections that hold something kept, each with how much, its own and below it, by name; those
// above a name are listed even when they hold nothing of their own. unplaced is how much is in none.
func (s *Store) Categories(ctx context.Context) (all []Category, unplacedN int, err error) {
	if err := s.rd.QueryRowContext(ctx, "SELECT count(*) FROM memory m WHERE "+unplaced).Scan(&unplacedN); err != nil {
		return nil, 0, err
	}
	in := map[string]map[int64]bool{}
	type kept struct{ id, at int64 }
	last := map[string]kept{}
	err = s.each(ctx, func(scan func(...any) error) error {
		var path string
		var k kept
		if err := scan(&path, &k.id, &k.at); err != nil {
			return err
		}
		for _, p := range append(parents(path), path) {
			if in[p] == nil {
				in[p] = map[int64]bool{}
			}
			in[p][k.id] = true
			if !strings.Contains(p, "/") && k.at >= last[p].at {
				last[p] = k
			}
		}
		return nil
	}, `SELECT category, id, kept_at FROM memory WHERE category != ''
		UNION SELECT l.label, m.id, m.kept_at FROM memory m JOIN item_labels l ON l.item_id = m.item_id WHERE m.item_id > 0`)
	if err != nil {
		return nil, 0, err
	}
	all = []Category{}
	for p, ids := range in {
		one := Category{Path: p, N: len(ids)}
		if k, top := last[p]; top {
			var text string
			if err := s.rd.QueryRowContext(ctx, "SELECT title, content FROM memory WHERE id = ?", k.id).Scan(&one.Last, &text); err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, 0, err
			}
			one.Picture = content.Picture(text)
		}
		all = append(all, one)
	}
	slices.SortFunc(all, func(a, b Category) int { return byName(a.Path, b.Path) })
	return all, unplacedN, nil
}

// ChangeKept places a kept thing in a category, or changes its note. nil leaves that one as it is.
func (s *Store) ChangeKept(ctx context.Context, id int64, category *string, placedBy string, note *string) error {
	if category != nil {
		c, err := CleanCategory(*category)
		if err != nil {
			return err
		}
		category = &c
	}
	if note != nil && len(*note) > MaxNote {
		return ErrMemory
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE memory SET category = coalesce(?, category),
			placed_by = CASE WHEN ? IS NULL THEN placed_by ELSE ? END, note = coalesce(?, note) WHERE id = ?`,
			category, category, placedBy, note, id)
		if err != nil {
			return err
		}
		if category != nil && placedBy == "" {
			if _, err := tx.ExecContext(ctx, "UPDATE ai_labels SET kept_at = unixepoch() WHERE label = ? AND kept_at = 0", *category); err != nil {
				return err
			}
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return reindexKept(ctx, tx, id)
	})
}

// Forget takes something out of the memory, with its highlights.
func (s *Store) Forget(ctx context.Context, id int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		// Its article stays in the collection it was kept in.
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label, added_at, by_ai)
			SELECT m.item_id, m.category, m.kept_at, m.placed_by != '' FROM memory m JOIN items i ON i.id = m.item_id
			WHERE m.id = ? AND m.item_id > 0 AND m.category != '' ON CONFLICT DO NOTHING`, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM memory WHERE id = ?", id)
		return affected(res, err)
	})
}

// AddMark highlights a quote in something kept, with an optional note. The quote must be in its text; at is where
// the person saw it start, and the nearest place it is found is kept.
func (s *Store) AddMark(ctx context.Context, keptID int64, quote string, at int, note string, now time.Time) (*Mark, error) {
	quote = strings.Join(strings.Fields(quote), " ")
	note = strings.TrimSpace(note)
	if quote == "" || len(quote) > MaxQuote || len(note) > MaxNote {
		return nil, ErrMemory
	}
	var m Mark
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var text, title string
		err := tx.QueryRowContext(ctx, "SELECT text, title FROM memory WHERE id = ?", keptID).Scan(&text, &title)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		found := nearest(text, quote, at)
		if found < 0 {
			return ErrMemory
		}
		res, err := tx.ExecContext(ctx, "INSERT INTO marks (memory_id, quote, at, note, created_at) VALUES (?, ?, ?, ?, ?)",
			keptID, quote, found, note, now.Unix())
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		m = Mark{ID: id, Quote: quote, At: found, Note: note, When: time.Unix(now.Unix(), 0), Kept: keptID, Title: title}
		if err != nil {
			return err
		}
		return reindexKept(ctx, tx, keptID)
	})
	return &m, err
}

// nearest is where quote starts in text, in characters, closest to at; -1 when it is not there. Spaces do not count: where
// one block of a page ends and the next begins, whoever copied the words may have one or none.
func nearest(text, quote string, at int) int {
	words, places := unspaced(text)
	quote, _ = unspaced(quote)
	if quote == "" {
		return -1
	}
	best, bestDist := -1, -1
	for from := 0; from <= len(words); {
		i := strings.Index(words[from:], quote)
		if i < 0 {
			break
		}
		pos := places[from+i]
		d := pos - at
		if d < 0 {
			d = -d
		}
		if best < 0 || d < bestDist {
			best, bestDist = pos, d
		}
		from += i + 1
	}
	return best
}

// unspaced is s without its spaces, and for each byte which character of s it is of.
func unspaced(s string) (string, []int) {
	var b strings.Builder
	places := make([]int, 0, len(s))
	n := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			for range b.Len() + utf8.RuneLen(r) - len(places) {
				places = append(places, n)
			}
			b.WriteRune(r)
		}
		n++
	}
	return b.String(), places
}

// MarkChange is what to change of a highlight; nil leaves that as it is.
type MarkChange struct {
	Note     *string `json:"note"`
	Question *string `json:"question"`
	Hide     *[]int  `json:"hide"`
	// Again is how soon it comes back: soon, later or never.
	Again string `json:"again"`
}

// How long a highlight rests, in days: the same time when the person wants it soon; each time twice as long when later.
const (
	restSoon     = 7
	restLater    = 30
	restMost     = 365
	maxQuestion  = 300
	neverAgain   = -1
	secondsInDay = 24 * 60 * 60
)

// ChangeMark changes a highlight's note, what is asked of it, or when it comes back.
func (s *Store) ChangeMark(ctx context.Context, id int64, c MarkChange, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var keptID, until int64
		var days int
		var quote, note, question, hide string
		err := tx.QueryRowContext(ctx, "SELECT memory_id, quote, note, question, hide, rests_days, rests_until FROM marks WHERE id = ?", id).
			Scan(&keptID, &quote, &note, &question, &hide, &days, &until)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if c.Note != nil {
			if note = strings.TrimSpace(*c.Note); len(note) > MaxNote {
				return ErrMemory
			}
		}
		if c.Question != nil {
			if question = strings.Join(strings.Fields(*c.Question), " "); utf8.RuneCountInString(question) > maxQuestion {
				return ErrMemory
			}
		}
		if c.Hide != nil {
			covered := slices.Clone(*c.Hide)
			slices.Sort(covered)
			covered = slices.Compact(covered)
			if n := len(covered); n > 0 && (covered[0] < 0 || covered[n-1] >= len(strings.Fields(quote))) {
				return ErrMemory
			}
			raw, err := json.Marshal(append([]int{}, covered...))
			if err != nil {
				return err
			}
			hide = string(raw)
		}
		switch c.Again {
		case "":
		case "soon":
			days = restSoon
		case "later":
			days = min(max(restLater, days*2), restMost)
		case "never":
			days = neverAgain
		default:
			return ErrMemory
		}
		if c.Again != "" {
			if until = 0; days > 0 {
				until = now.Unix() + int64(days)*secondsInDay
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE marks SET note = ?, question = ?, hide = ?, rests_days = ?, rests_until = ? WHERE id = ?",
			note, question, hide, days, until, id); err != nil {
			return err
		}
		return reindexKept(ctx, tx, keptID)
	})
}

// RemoveMark takes a highlight away.
func (s *Store) RemoveMark(ctx context.Context, id int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var keptID int64
		err := tx.QueryRowContext(ctx, `DELETE FROM marks WHERE id = ? RETURNING memory_id`, id).Scan(&keptID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		return reindexKept(ctx, tx, keptID)
	})
}
