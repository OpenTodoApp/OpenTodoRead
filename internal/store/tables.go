package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Table is a free space where a person lays out articles, highlights and notes, and the text they make of them (OpenSpec
// change tables).
type Table struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Page is the person's own text, with what they took into it from the table.
	Page []Block `json:"page"`
	// PageN counts the changes of the text, so that one written over an older copy is told from the next.
	PageN   int         `json:"pageN"`
	Changed time.Time   `json:"changed"`
	Cards   []Card      `json:"cards"`
	Links   []TableLink `json:"links"`
}

// Block is a part of the text: the person's own words, or a card taken into it.
type Block struct {
	Words string `json:"words,omitempty"`
	Card  string `json:"card,omitempty"`
}

// The kinds of a card.
const (
	CardArticle = "article"
	CardQuote   = "quote"
	CardNote    = "note"
	CardHeading = "heading"
)

// Card is something on a table. An article or a highlight has here what it said when it was laid there, so that the
// table has it also once its source, or the highlight, is gone.
type Card struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// X and Y are where its corner is, in the pixels of a table seen at its own size; what has the higher Z is above.
	X int `json:"x"`
	Y int `json:"y"`
	Z int `json:"z"`
	// Hue is the colour of a note.
	Hue string `json:"hue,omitempty"`
	// Words are a note's or a heading's, the highlight, or the start of an article.
	Words string `json:"words"`
	// Item, Kept and Mark are the article, the kept thing and the highlight it is of, each 0 when there is none any more.
	Item      int64     `json:"itemId,omitempty"`
	Kept      int64     `json:"keptId,omitempty"`
	Mark      int64     `json:"markId,omitempty"`
	Title     string    `json:"title,omitempty"`
	Author    string    `json:"author,omitempty"`
	Source    string    `json:"source,omitempty"`
	URL       string    `json:"url,omitempty"`
	Published time.Time `json:"published,omitzero"`
	Picture   string    `json:"picture,omitempty"`
	// Note is what the person noted beside the highlight.
	Note string `json:"note,omitempty"`
	// Off says that it was taken off the table: it is there only for the text, or to be put back.
	Off bool `json:"off,omitempty"`
}

// TableLink ties two cards, with a word or two on it when the person wrote them.
type TableLink struct {
	From string `json:"from"`
	To   string `json:"to"`
	Says string `json:"says,omitempty"`
}

// TableSeen is a table in the list of them: Dots are its cards, to draw it small.
type TableSeen struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// About tells one without a name from the others: its first heading, or its first card.
	About   string     `json:"about,omitempty"`
	Changed time.Time  `json:"changed"`
	Cards   int        `json:"cards"`
	Written bool       `json:"written"` // there is a text
	Dots    []TableDot `json:"dots"`
}

// TableDot is a card of a table drawn small.
type TableDot struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Kind string `json:"kind"`
	Hue  string `json:"hue,omitempty"`
}

// Limits of the tables.
const (
	MaxTables    = 200
	MaxCards     = 400 // on one table
	maxTableName = 120
	maxLinkSays  = 80
	maxPageSize  = 200000 // characters of a text
	tableEdge    = 1000000
	// offLasts is how long what was taken off a table can be put back.
	offLasts = 30 * 24 * time.Hour
	// cardStart is how much of an article's start its card has.
	cardStart = 280
)

// NoteHues are the colours a note can have; empty is paper.
var NoteHues = []string{"yellow", "green", "blue", "pink", "violet"}

var (
	// ErrTable says that what was asked of a table is not well formed.
	ErrTable = errors.New("table")
	// ErrTableFull says that there are MaxTables tables, or MaxCards cards on one.
	ErrTableFull = errors.New("no more room")
	// ErrPageChanged says that the text was changed since the copy that was written over.
	ErrPageChanged = errors.New("the text changed meanwhile")
)

var cardID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

func cleanTableName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if utf8.RuneCountInString(name) > maxTableName {
		return "", ErrTable
	}
	return name, nil
}

// AddTable makes an empty table.
func (s *Store) AddTable(ctx context.Context, name string, now time.Time) (id string, err error) {
	if name, err = cleanTableName(name); err != nil {
		return "", err
	}
	id = NewID()
	err = affected(s.db.ExecContext(ctx, `INSERT INTO tabletops (id, name, made_at, changed_at)
		SELECT ?1, ?2, ?3, ?3 WHERE (SELECT count(*) FROM tabletops) < ?4`, id, name, now.Unix(), MaxTables))
	if errors.Is(err, ErrNotFound) {
		err = ErrTableFull
	}
	return id, err
}

// RemoveTable forgets a table with its text. The articles and the highlights stay where they are.
func (s *Store) RemoveTable(ctx context.Context, id string) error {
	return affected(s.db.ExecContext(ctx, "DELETE FROM tabletops WHERE id = ?", id))
}

// Tables are the person's tables, the last changed first.
func (s *Store) Tables(ctx context.Context) ([]TableSeen, error) {
	all := []TableSeen{}
	err := s.each(ctx, func(scan func(...any) error) error {
		t := TableSeen{Dots: []TableDot{}}
		var changed int64
		var dots string
		if err := scan(&t.ID, &t.Name, &t.About, &changed, &t.Written, &dots); err != nil {
			return err
		}
		t.Changed = time.Unix(changed, 0)
		err := json.Unmarshal([]byte(dots), &t.Dots)
		t.Cards = len(t.Dots)
		all = append(all, t)
		return err
	}, `SELECT t.id, t.name, iif(t.name != '', '', coalesce((SELECT substr(iif(c.kind = 'article', c.title, c.words), 1, 120)
			FROM table_cards c WHERE c.table_id = t.id AND c.off_at = 0 AND iif(c.kind = 'article', c.title, c.words) != ''
			ORDER BY c.kind != 'heading', c.y, c.x, c.id LIMIT 1), '')), t.changed_at, t.page != '[]', (SELECT json_group_array(json_object('x', c.x, 'y', c.y, 'kind', c.kind, 'hue', c.hue))
		FROM table_cards c WHERE c.table_id = t.id AND c.off_at = 0) FROM tabletops t ORDER BY t.changed_at DESC, t.id`)
	return all, err
}

// Table reads one table with all that is on it.
func (s *Store) Table(ctx context.Context, id string) (*Table, error) {
	t := Table{ID: id, Cards: []Card{}, Links: []TableLink{}}
	var changed int64
	var page string
	err := s.rd.QueryRowContext(ctx, "SELECT name, page, page_n, changed_at FROM tabletops WHERE id = ?", id).Scan(&t.Name, &page, &t.PageN, &changed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	t.Changed = time.Unix(changed, 0)
	if err := json.Unmarshal([]byte(page), &t.Page); err != nil {
		return nil, err
	}
	if t.Cards, err = s.cards(ctx, id); err != nil {
		return nil, err
	}
	t.Cards = slices.DeleteFunc(t.Cards, func(c Card) bool {
		return c.Off && !slices.ContainsFunc(t.Page, func(b Block) bool { return b.Card == c.ID })
	})
	err = s.each(ctx, func(scan func(...any) error) error {
		var l TableLink
		err := scan(&l.From, &l.To, &l.Says)
		t.Links = append(t.Links, l)
		return err
	}, `SELECT l.a, l.b, l.says FROM table_links l JOIN table_cards a ON a.table_id = l.table_id AND a.id = l.a AND a.off_at = 0
		JOIN table_cards b ON b.table_id = l.table_id AND b.id = l.b AND b.off_at = 0 WHERE l.table_id = ? ORDER BY l.a, l.b`, id)
	return &t, err
}

func (s *Store) cards(ctx context.Context, table string) ([]Card, error) {
	all := []Card{}
	err := s.each(ctx, func(scan func(...any) error) error {
		var c Card
		var published int64
		err := scan(&c.ID, &c.Kind, &c.X, &c.Y, &c.Z, &c.Hue, &c.Words, &c.Item, &c.Kept, &c.Mark, &c.Title, &c.Author, &c.Source, &c.URL,
			&published, &c.Picture, &c.Note, &c.Off)
		if published > 0 {
			c.Published = time.Unix(published, 0)
		}
		all = append(all, c)
		return err
	}, `SELECT c.id, c.kind, c.x, c.y, c.z, c.hue, c.words, coalesce(i.id, 0), coalesce(m.id, 0), coalesce(k.id, 0), c.title, c.author, c.source, c.url,
		c.published, iif(c.kind = 'article', coalesce(i.picture, ''), ''), coalesce(k.note, ''), c.off_at > 0
		FROM table_cards c LEFT JOIN items i ON i.id = c.item_id AND c.item_id > 0
		LEFT JOIN marks k ON k.id = c.mark_id
		LEFT JOIN memory m ON m.id = coalesce(k.memory_id, (SELECT max(o.id) FROM memory o WHERE c.item_id > 0 AND o.item_id = c.item_id), c.memory_id)
		WHERE c.table_id = ? ORDER BY c.y, c.x, c.id`, table)
	return all, err
}

// CardChange is what to change of a card; what is not named stays. A note or a heading that is not there yet is made.
type CardChange struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"`
	X     *int    `json:"x"`
	Y     *int    `json:"y"`
	Z     *int    `json:"z"`
	Hue   *string `json:"hue"`
	Words *string `json:"words"`
	Off   *bool   `json:"off"`
}

// TableChange is what to change of a table, all of it or nothing.
type TableChange struct {
	Name *string `json:"name"`
	// Page is the whole text, written over the one that was number PageN.
	Page  *[]Block     `json:"page"`
	PageN *int         `json:"pageN"`
	Cards []CardChange `json:"cards"`
	// Links are made, or say something else; Unlink are taken away.
	Links  []TableLink `json:"links"`
	Unlink []TableLink `json:"unlink"`
}

// ChangeTable changes a table.
func (s *Store) ChangeTable(ctx context.Context, id string, c TableChange, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, "UPDATE tabletops SET changed_at = ? WHERE id = ?", now.Unix(), id)); err != nil {
			return err
		}
		if c.Name != nil {
			name, err := cleanTableName(*c.Name)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE tabletops SET name = ? WHERE id = ?", name, id); err != nil {
				return err
			}
		}
		for _, card := range c.Cards {
			if err := changeCard(ctx, tx, id, card, now); err != nil {
				return err
			}
		}
		for _, l := range c.Unlink {
			if _, err := tx.ExecContext(ctx, "DELETE FROM table_links WHERE table_id = ? AND ((a = ? AND b = ?) OR (a = ? AND b = ?))", id, l.From, l.To, l.To, l.From); err != nil {
				return err
			}
		}
		for _, l := range c.Links {
			if err := tie(ctx, tx, id, l); err != nil {
				return err
			}
		}
		if c.Page != nil {
			if err := writePage(ctx, tx, id, *c.Page, c.PageN); err != nil {
				return err
			}
		}
		if err := roomForCards(ctx, tx, id); err != nil {
			return err
		}
		// What was taken off long ago and is not in the text goes.
		_, err := tx.ExecContext(ctx, `DELETE FROM table_cards WHERE table_id = ?1 AND off_at > 0 AND off_at < ?2
			AND id NOT IN (SELECT b.value ->> 'card' FROM tabletops t, json_each(t.page) b WHERE t.id = ?1 AND b.value ->> 'card' IS NOT NULL)`, id, now.Add(-offLasts).Unix())
		return err
	})
}

func roomForCards(ctx context.Context, tx *sql.Tx, id string) error {
	var n int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM table_cards WHERE table_id = ? AND off_at = 0", id).Scan(&n); err != nil {
		return err
	}
	if n > MaxCards {
		return ErrTableFull
	}
	return nil
}

func changeCard(ctx context.Context, tx *sql.Tx, table string, c CardChange, now time.Time) error {
	if !cardID.MatchString(c.ID) {
		return ErrTable
	}
	var kind string
	err := tx.QueryRowContext(ctx, "SELECT kind FROM table_cards WHERE table_id = ? AND id = ?", table, c.ID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		if kind = c.Kind; kind != CardNote && kind != CardHeading {
			return ErrTable
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO table_cards (table_id, id, kind, x, y) VALUES (?, ?, ?, 0, 0)", table, c.ID, kind)
	}
	if err != nil {
		return err
	}
	own := kind == CardNote || kind == CardHeading
	if c.Kind != "" && c.Kind != kind {
		if !own || c.Kind != CardNote && c.Kind != CardHeading {
			return ErrTable
		}
		if _, err := tx.ExecContext(ctx, "UPDATE table_cards SET kind = ? WHERE table_id = ? AND id = ?", c.Kind, table, c.ID); err != nil {
			return err
		}
	}
	for _, n := range []*int{c.X, c.Y, c.Z} {
		if n != nil && (*n < -tableEdge || *n > tableEdge) {
			return ErrTable
		}
	}
	if c.Words != nil && (!own || len(*c.Words) > MaxNote*4 || utf8.RuneCountInString(*c.Words) > MaxNote) ||
		c.Hue != nil && *c.Hue != "" && (!own || !slices.Contains(NoteHues, *c.Hue)) {
		return ErrTable
	}
	var off *int64
	if c.Off != nil {
		off = new(int64)
		if *c.Off {
			*off = now.Unix()
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE table_cards SET x = coalesce(?, x), y = coalesce(?, y), z = coalesce(?, z), hue = coalesce(?, hue),
		words = coalesce(?, words), off_at = coalesce(?, off_at) WHERE table_id = ? AND id = ?`, c.X, c.Y, c.Z, c.Hue, c.Words, off, table, c.ID)
	return err
}

func tie(ctx context.Context, tx *sql.Tx, table string, l TableLink) error {
	says := strings.Join(strings.Fields(l.Says), " ")
	if l.From == l.To || utf8.RuneCountInString(says) > maxLinkSays {
		return ErrTable
	}
	// Two cards have one link, whichever way it was drawn.
	res, err := tx.ExecContext(ctx, "UPDATE table_links SET says = ?1 WHERE table_id = ?2 AND ((a = ?3 AND b = ?4) OR (a = ?4 AND b = ?3))", says, table, l.From, l.To)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	err = affected(tx.ExecContext(ctx, `INSERT INTO table_links (table_id, a, b, says) SELECT ?1, ?2, ?3, ?4
		WHERE (SELECT count(*) FROM table_cards WHERE table_id = ?1 AND id IN (?2, ?3)) = 2`, table, l.From, l.To, says))
	if errors.Is(err, ErrNotFound) {
		return ErrTable
	}
	return err
}

func writePage(ctx context.Context, tx *sql.Tx, id string, page []Block, over *int) error {
	size, clean := 0, []Block{}
	for _, b := range page {
		size += len(b.Words)
		switch {
		case b.Card != "" && b.Words != "", b.Card != "" && !cardID.MatchString(b.Card):
			return ErrTable
		case b.Card == "" && strings.TrimSpace(b.Words) == "":
			continue
		case b.Card != "":
			var n int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM table_cards WHERE table_id = ? AND id = ?", id, b.Card).Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return ErrTable
			}
		}
		clean = append(clean, b)
	}
	if size > maxPageSize || len(clean) > 4*MaxCards {
		return ErrTable
	}
	err := affected(tx.ExecContext(ctx, "UPDATE tabletops SET page = ?1, page_n = page_n + 1 WHERE id = ?2 AND (?3 IS NULL OR page_n = ?3)", asJSON(clean), id, over))
	if errors.Is(err, ErrNotFound) {
		return ErrPageChanged
	}
	return err
}

// ToLay names something to lay on a table: an article, a kept thing or a highlight.
type ToLay struct{ Item, Kept, Mark int64 }

// Laid reads what things say of themselves, as the cards they would be; one that is not there is left out. With of, the
// cards are for that table: what is on it already comes as it is there.
func (s *Store) Laid(ctx context.Context, of string, things []ToLay) ([]Card, error) {
	var there []Card
	if of != "" {
		var err error
		if there, err = s.cards(ctx, of); err != nil {
			return nil, err
		}
	}
	out := []Card{}
	for _, t := range things {
		c := Card{Kind: CardArticle, Item: t.Item, Kept: t.Kept, Mark: t.Mark}
		var published int64
		var err error
		switch {
		case t.Mark > 0:
			c.Kind = CardQuote
			err = s.rd.QueryRowContext(ctx, `SELECT m.item_id, m.id, k.quote, k.note, m.title, m.author, m.source, m.url, m.published
				FROM marks k JOIN memory m ON m.id = k.memory_id WHERE k.id = ?`, t.Mark).
				Scan(&c.Item, &c.Kept, &c.Words, &c.Note, &c.Title, &c.Author, &c.Source, &c.URL, &published)
		case t.Item > 0:
			err = s.rd.QueryRowContext(ctx, `SELECT coalesce((SELECT max(k.id) FROM memory k WHERE k.item_id = i.id), 0), i.summary, i.title, i.author, `+sourceName+`,
				i.url, i.published, i.picture FROM items i `+itemJoins+` WHERE i.id = ? AND `+visible, t.Item).
				Scan(&c.Kept, &c.Words, &c.Title, &c.Author, &c.Source, &c.URL, &published, &c.Picture)
		default:
			err = s.rd.QueryRowContext(ctx, `SELECT m.item_id, substr(m.text, 1, 400), m.title, m.author, m.source, m.url, m.published, coalesce(i.picture, '')
				FROM memory m LEFT JOIN items i ON i.id = m.item_id AND m.item_id > 0 WHERE m.id = ?`, t.Kept).
				Scan(&c.Item, &c.Words, &c.Title, &c.Author, &c.Source, &c.URL, &published, &c.Picture)
		}
		if errors.Is(err, sql.ErrNoRows) {
			continue
		} else if err != nil {
			return nil, err
		}
		if published > 0 {
			c.Published = time.Unix(published, 0)
		}
		if c.Kind == CardArticle {
			if r := []rune(strings.Join(strings.Fields(c.Words), " ")); len(r) > cardStart {
				c.Words = string(r[:cardStart-1]) + "…"
			} else {
				c.Words = string(r)
			}
		}
		if at := slices.IndexFunc(there, c.same); at >= 0 {
			c = there[at]
		}
		if !slices.ContainsFunc(out, c.same) {
			out = append(out, c)
		}
	}
	return out, nil
}

// same says whether two cards are of the same article or the same highlight.
func (c *Card) same(o Card) bool {
	if c.Kind != o.Kind || c.Kind == CardNote || c.Kind == CardHeading {
		return false
	}
	if c.Kind == CardQuote {
		return c.Mark > 0 && c.Mark == o.Mark
	}
	return c.Item > 0 && c.Item == o.Item || c.Item == 0 && o.Item == 0 && c.Kept > 0 && c.Kept == o.Kept
}

// Lay puts cards on a table where they say. One without an ID is new and gets one; the others were on it, and come back.
func (s *Store) Lay(ctx context.Context, table string, cards []Card, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, "UPDATE tabletops SET changed_at = ? WHERE id = ?", now.Unix(), table)); err != nil {
			return err
		}
		var top int
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(z), 0) FROM table_cards WHERE table_id = ?", table).Scan(&top); err != nil {
			return err
		}
		for i := range cards {
			c := &cards[i]
			if c.ID != "" {
				if err := affected(tx.ExecContext(ctx, "UPDATE table_cards SET x = ?, y = ?, off_at = 0 WHERE table_id = ? AND id = ?", c.X, c.Y, table, c.ID)); err != nil {
					return err
				}
				c.Off = false
				continue
			}
			c.ID, c.Z = NewID(), top+1
			var published int64
			if !c.Published.IsZero() {
				published = c.Published.Unix()
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO table_cards (table_id, id, kind, x, y, z, words, item_id, memory_id, mark_id, title, author, source, url, published)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, table, c.ID, c.Kind, c.X, c.Y, c.Z, c.Words, c.Item, c.Kept, c.Mark, c.Title, c.Author,
				c.Source, c.URL, published); err != nil {
				return err
			}
		}
		return roomForCards(ctx, tx, table)
	})
}

// MarksToLay are the highlights of articles and of kept things, in the order they have in each text.
func (s *Store) MarksToLay(ctx context.Context, items, kept []int64) ([]ToLay, error) {
	var all []ToLay
	err := s.each(ctx, func(scan func(...any) error) error {
		var t ToLay
		err := scan(&t.Item, &t.Kept, &t.Mark)
		all = append(all, t)
		return err
	}, `SELECT m.item_id, m.id, k.id FROM marks k JOIN memory m ON m.id = k.memory_id
		WHERE (m.item_id > 0 AND m.item_id IN (SELECT value FROM json_each(?))) OR m.id IN (SELECT value FROM json_each(?)) ORDER BY m.id, k.at, k.id`,
		idList(items), idList(kept))
	return all, err
}

// CollectionToLay is what is in a collection, and in those below it: what is kept first, then the newest articles.
func (s *Store) CollectionToLay(ctx context.Context, name string, limit int) ([]ToLay, error) {
	var all []ToLay
	// #nosec G202 -- fixed conditions; the values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var t ToLay
		err := scan(&t.Item, &t.Kept)
		all = append(all, t)
		return err
	}, `SELECT item, kept FROM (SELECT m.item_id AS item, m.id AS kept, m.kept_at AS at FROM memory m WHERE `+keptWithin+`
		UNION ALL SELECT i.id, 0, i.published FROM items i `+itemJoins+` WHERE `+itemWithin("i.id")+` AND `+visible+` AND NOT `+isKept+`)
		ORDER BY kept = 0, at DESC LIMIT ?`, append(append(itemWithinArgs(name), itemWithinArgs(name)...), limit)...)
	return all, err
}

// FindMarks are the highlights that say all of words, in the quote, the note beside it or the title of what it is in, the
// newest first; without words, the newest.
func (s *Store) FindMarks(ctx context.Context, words []string, limit int) ([]ToLay, error) {
	where, args := []string{"1"}, []any{}
	for _, w := range words {
		where = append(where, `k.quote || ' ' || k.note || ' ' || m.title LIKE ? ESCAPE '\'`)
		args = append(args, "%"+strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(w)+"%")
	}
	var all []ToLay
	// #nosec G202 -- a fixed condition for each word; the words are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var t ToLay
		err := scan(&t.Item, &t.Kept, &t.Mark)
		all = append(all, t)
		return err
	}, "SELECT m.item_id, m.id, k.id FROM marks k JOIN memory m ON m.id = k.memory_id WHERE "+strings.Join(where, " AND ")+
		" ORDER BY k.created_at DESC, k.id DESC LIMIT ?", append(args, limit)...)
	return all, err
}
