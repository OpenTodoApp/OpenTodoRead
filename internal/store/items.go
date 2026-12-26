package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Item is one article as a person sees it.
type Item struct {
	ID                                   int64
	SourceID, SourceName                 string
	URL, Title, Author, Content, Summary string
	EnclosureURL, EnclosureType          string
	// Seconds is how long the episode lasts (0: unknown), Heard where the person stopped in it (0: from the start) and
	// HeardAt when they last listened (zero: never).
	Seconds, Heard int
	HeardAt        time.Time
	// Place is where the person stopped reading, in characters of the plain text as its highlights count them (0: from
	// the start).
	Place              int
	Published, Fetched time.Time
	Read               bool
	// Opened is whether the person ever opened it: read without it is an article they skipped.
	Opened bool
	// Said is the person's thumb on it: true for more like this, false for less, nil when they gave none.
	Said   *bool
	Labels []string
	// AILabels are those of Labels the AI put it in.
	AILabels []AILabel
	// LaterAt is when the person put it off to read later (zero: not put off), LaterUntil when it comes back among
	// the unread (zero: when they have time).
	LaterAt, LaterUntil time.Time
	// Size is the length of its content, to tell the reading time in a list without the content.
	Size int
	// Covered is how many other sources write about the same news; ByRule the collection a rule put it in, if any:
	// why it is in front of the person.
	Covered int
	ByRule  string
	// Kept is the id of its copy in the person's memory; 0 when not kept.
	Kept int64
	// Echo is something the person kept that this article relates to, and its title; 0 when none.
	Echo      int64
	EchoTitle string
	// FromPage says that Content is the text of the article's page, not its feed's; Page is what is known of reading it.
	// Of an episode whose TranscriptURL is not empty, the page is that file: what is said in it.
	FromPage      bool
	Page          PageState
	TranscriptURL string
	// Picture is where the app asks for the picture that stands for it; empty when it has none.
	Picture string
}

// NewItem is an item as a fetch found it, already sanitised. Text is its plain text, for search and rules.
type NewItem struct {
	GUID, URL, Title, Author, Content, Summary, Text string
	EnclosureURL, EnclosureType                      string
	Seconds                                          int // how long the episode lasts; 0 unknown
	Published                                        time.Time
	TranscriptURL                                    string // what is said in the episode, when its feed has it
	Picture                                          string // where the app asks for its picture, through this server
}

// File is the type of the file an item came from; empty for one of a feed or a page.
func (it *Item) File() string {
	if it.URL == "" && it.EnclosureURL == "" {
		return it.EnclosureType
	}
	return ""
}

// ItemOf is the item a source calls guid.
func (s *Store) ItemOf(ctx context.Context, sourceID, guid string) (id int64, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT id FROM items WHERE source_id = ? AND guid = ?", sourceID, guid).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return id, err
}

// KeepItems is how many items of one source are kept, besides those chosen (see chosen).
const KeepItems = 500

// AddItems stores the items of a fetch that are new, and updates those whose text changed. It returns how many were new.
func (s *Store) AddItems(ctx context.Context, sourceID string, items []NewItem, now time.Time) (added int, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var last int64
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM items").Scan(&last); err != nil {
			return err
		}
		var fresh []storedItem
		arrived := 0
		for _, it := range items {
			published := it.Published
			if published.IsZero() || published.After(now) {
				published = now
			}
			var id int64
			err := tx.QueryRowContext(ctx, "SELECT id FROM items WHERE source_id = ? AND guid = ?", sourceID, it.GUID).Scan(&id)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				var res sql.Result
				res, err = tx.ExecContext(ctx, `INSERT INTO items (source_id, guid, url, title, author, content, summary, published, fetched_at, enclosure_url, enclosure_type, enclosure_seconds, transcript_url, picture)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
					sourceID, it.GUID, it.URL, it.Title, it.Author, it.Content, it.Summary, published.Unix(), now.Unix(), it.EnclosureURL, it.EnclosureType, it.Seconds, it.TranscriptURL, it.Picture)
				if err == nil {
					id, _ = res.LastInsertId()
					_, err = tx.ExecContext(ctx, "INSERT INTO items_fts (rowid, title, body) VALUES (?, ?, ?)", id, it.Title, it.Author+" "+it.Text)
					fresh = append(fresh, storedItem{id: id, NewItem: it})
				}
				added++
				if published.After(now.Add(-freshFor)) {
					arrived++
				}
			case err == nil: // an edit: the text changes, the date and whether it was read do not
				// An episode's address changes under the same text: hosts sign them for some days.
				if _, err = tx.ExecContext(ctx, `UPDATE items SET enclosure_url = ?1, enclosure_type = ?2,
					enclosure_seconds = coalesce(nullif(?3, 0), enclosure_seconds) WHERE id = ?4
					AND (enclosure_url != ?1 OR enclosure_type != ?2 OR (enclosure_seconds = 0 AND ?3 > 0))`,
					it.EnclosureURL, it.EnclosureType, it.Seconds, id); err != nil {
					return err
				}
				if _, err = tx.ExecContext(ctx, "UPDATE items SET picture = ?1 WHERE id = ?2 AND picture != ?1 AND ?1 != ''", it.Picture, id); err != nil {
					return err
				}
				if err = setTranscript(ctx, tx, id, it.TranscriptURL); err != nil {
					return err
				}
				var old string
				if err = tx.QueryRowContext(ctx, "SELECT content || title || url FROM items WHERE id = ?", id).Scan(&old); err != nil || old == it.Content+it.Title+it.URL {
					break
				}
				_, err = tx.ExecContext(ctx, `UPDATE items SET url = ?, title = ?, author = ?, content = ?, summary = ?
					WHERE id = ?`, it.URL, it.Title, it.Author, it.Content, it.Summary, id)
				if err == nil {
					_, err = tx.ExecContext(ctx, "DELETE FROM items_fts WHERE rowid = ?", id)
				}
				if err == nil { // the vector was of the old text
					_, err = tx.ExecContext(ctx, "DELETE FROM vectors WHERE item_id = ?", id)
				}
				if err == nil { // an article read from its page is still found by the page's text
					_, err = tx.ExecContext(ctx, `INSERT INTO items_fts (rowid, title, body) VALUES (?, ?, ? || ' ' ||
						coalesce((SELECT nullif(text, '') FROM item_pages WHERE item_id = ?), ?))`, id, it.Title, it.Author, id, it.Text)
				}
			}
			if err != nil {
				return err
			}
		}
		if err := applyRules(ctx, tx, sourceID, fresh, now); err != nil {
			return err
		}
		if len(fresh) > 0 {
			if err := applyMutes(ctx, tx, last+1, math.MaxInt64, now); err != nil {
				return err
			}
		}
		if arrived > 0 {
			if err := note(ctx, tx, now, ActArrived, sourceID, arrived, 0); err != nil {
				return err
			}
		}
		// The oldest go, except what the person chose to keep. Saved pages were chosen one by one.
		// #nosec G202 -- chosen is fixed SQL with a fixed column name; the values are parameters
		_, err := tx.ExecContext(ctx, `DELETE FROM items WHERE source_id = ? AND source_id NOT IN (SELECT id FROM sources WHERE url = '`+SavedSourceURL+`') AND id NOT IN (
			SELECT id FROM items WHERE source_id = ? ORDER BY published DESC, id DESC LIMIT ?)
			AND NOT `+chosen("items.id"), sourceID, sourceID, KeepItems)
		return err
	})
	return added, err
}

// setTranscript keeps the address of an episode's transcript up to date. The first one may come days after the episode:
// then the episode is as one whose text was never looked for.
func setTranscript(ctx context.Context, tx *sql.Tx, id int64, address string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM item_pages WHERE item_id = ?1 AND content = '' AND refused = 0
		AND ?2 != '' AND (SELECT transcript_url FROM items WHERE id = ?1) = ''`, id, address); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE items SET transcript_url = ?1 WHERE id = ?2 AND transcript_url != ?1", address, id)
	return err
}

// chosen is the condition that the person chose the item whose id is the column named: kept it, put it in a collection
// themselves, put it off until later and not read it yet, has it among today's five, or sent it to OpenTodo and not
// done it yet. A chosen item outlives the KeepItems of its source and the source itself, when it is not followed any
// more; what a rule or the AI labelled does not count, or a broad rule would keep everything.
func chosen(id string) string {
	return `(EXISTS (SELECT 1 FROM item_states c WHERE c.item_id = ` + id + ` AND c.later_at > 0 AND c.read_at = 0)
		OR EXISTS (SELECT 1 FROM memory c WHERE c.item_id = ` + id + ` AND c.item_id > 0)
		OR EXISTS (SELECT 1 FROM item_labels c WHERE c.item_id = ` + id + ` AND c.rule_id = '' AND c.by_ai = 0)
		OR EXISTS (SELECT 1 FROM picks c WHERE c.item_id = ` + id + `)
		OR EXISTS (SELECT 1 FROM otd_tasks c WHERE c.item_id = ` + id + ` AND c.closed_at = 0))`
}

// visible is the condition that the person of the joins sub and st (itemsFrom) may see item i: they follow its
// source, or kept it.
const visible = "(sub.source_id IS NOT NULL OR " + isKept + ")"

// isKept is the condition that item i is in the memory.
const isKept = "EXISTS (SELECT 1 FROM memory k WHERE k.item_id = i.id AND k.item_id > 0)"

type storedItem struct {
	id int64
	NewItem
}

// unreadNow says that an item (its state is st) is among the unread: not read, nor put off until later than the
// moment given.
const unreadNow = `coalesce(st.read_at, 0) = 0
	AND NOT (coalesce(st.later_at, 0) > 0 AND (coalesce(st.later_until, 0) = 0 OR st.later_until > ?))`

// listedNow says that an item is unreadNow and no mute hides it. The lists, their counts and "mark all read" share it,
// so that they never disagree.
const listedNow = unreadNow + " AND NOT " + hidden

// Query says which items to list.
type Query struct {
	SourceID string // empty for every source followed
	Folder   string // only sources in this folder
	Unread   bool   // unread, and not put off until later
	// Untouched leaves out what the person opened, kept, put off or collected, and what is muted already.
	Untouched bool
	Later     bool      // put off to read later, and unread
	Heard     bool      // episodes half heard
	Episodes  bool      // episodes nobody started
	Now       time.Time // for what was put off until a time
	Label     string    // only items with this label
	Entity    int64     // only items about this entity
	Search    string    // what to find in the title, author or text, as words.Parse reads it
	Fetched   time.Time // only items fetched since then
	// The next five are for the other RSS apps (apps.go). Until lists only items fetched up to then; Followed leaves out
	// what was kept from a source not followed any more; Read is what is not among the unread; Kept and NotKept what
	// is in the memory and what is not.
	Until                         time.Time
	Followed, Read, Kept, NotKept bool
	After                         int64 // only items stored after this one (by id)
	// Oldest lists the oldest first, instead of the newest.
	Oldest bool
	// Before lists the items that come after this one in the list (by published, then id), for the next page.
	BeforeTime time.Time
	BeforeID   int64
	Limit      int
}

// itemContent is the text of item i as it is read: its page's when there is one (p), or its feed's.
const itemContent = "coalesce(nullif(p.content, ''), i.content)"

// What an item i is, with its source s and its state st: an episode, as HasAudio says; an issue of a newsletter, as
// kindOf says; put off to read later, and unread; started and not finished, halfwayPlace being the argument; and come
// from a file of the type given.
const (
	isAudio   = "(i.enclosure_url != '' AND lower(i.enclosure_type) LIKE 'audio/%')"
	isLater   = "(coalesce(st.read_at, 0) = 0 AND coalesce(st.later_at, 0) > 0)"
	isStarted = "(coalesce(st.read_at, 0) = 0 AND (coalesce(st.heard, 0) > 0 OR coalesce(st.place, 0) >= ?))"
	isFile    = "EXISTS (SELECT 1 FROM item_files f WHERE f.item_id = i.id AND f.type = ?)"
)

const isMail = "(s.url LIKE '" + MailSourcePrefix + "%')"

// itemPage joins the page of item i.
const itemPage = "LEFT JOIN item_pages p ON p.item_id = i.id"

// listColumns are itemColumns without the text: a list shows the summary.
var listColumns = strings.Replace(itemColumns, itemContent, "''", 1)

var itemColumns = `i.id, i.source_id, coalesce(nullif(sub.title, ''), s.title, ''), i.url, i.title, i.author, ` + itemContent + `, i.summary,
	i.enclosure_url, i.enclosure_type, i.published, coalesce(st.read_at, 0) > 0,
	coalesce((SELECT json_group_array(label) FROM (SELECT label FROM item_labels WHERE item_id = i.id ORDER BY label)), '[]'),
	coalesce((SELECT json_group_array(json_object('label', label, 'temporary', json(iif(temporary, 'true', 'false')))) FROM
	 (SELECT l.label, ` + temporary("l.label") + ` AS temporary FROM item_labels l WHERE l.item_id = i.id AND l.by_ai = 1 ORDER BY l.label)), '[]'),
	coalesce(st.later_at, 0), coalesce(st.later_until, 0), length(` + itemContent + `),
	(SELECT count(DISTINCT o.source_id) FROM story_items a JOIN story_items b ON b.story_id = a.story_id
	 JOIN items o ON o.id = b.item_id WHERE a.item_id = i.id AND o.source_id != i.source_id),
	coalesce((SELECT l.label FROM item_labels l WHERE l.item_id = i.id
	 AND l.rule_id != '' ORDER BY l.label LIMIT 1), ''),
	coalesce((SELECT m.id FROM memory m WHERE m.item_id = i.id AND m.item_id > 0), 0),
	coalesce((SELECT e.memory_id FROM memory_echoes e WHERE e.item_id = i.id
	 ORDER BY e.score DESC LIMIT 1), 0),
	coalesce((SELECT m.title FROM memory_echoes e JOIN memory m ON m.id = e.memory_id
	 WHERE e.item_id = i.id ORDER BY e.score DESC LIMIT 1), ''), coalesce(st.opened_at, 0) > 0,
	(SELECT f.more FROM pick_feedback f WHERE f.item_id = i.id),
	coalesce(p.content, '') != '', coalesce(p.said, 0), coalesce(p.said_by, ''), i.transcript_url, coalesce(p.tries, 0), coalesce(p.tried_at, 0), coalesce(p.refused, 0), coalesce(sub.pages, ''), coalesce(sub.proxy, 0),
	i.enclosure_seconds, coalesce(st.heard, 0), coalesce(st.heard_at, 0), coalesce(st.place, 0), i.fetched_at, i.picture`

// UnreadAt says whether the article is among the unread at now, as unreadNow does: not read, nor put off until later.
func (it *Item) UnreadAt(now time.Time) bool {
	off := !it.LaterAt.IsZero() && (it.LaterUntil.IsZero() || it.LaterUntil.After(now))
	return !it.Read && !off
}

func scanItem(row interface{ Scan(...any) error }) (*Item, error) {
	var it Item
	var published, laterAt, laterUntil, triedAt, heardAt, fetched int64
	var labels, byAI string
	err := row.Scan(&it.ID, &it.SourceID, &it.SourceName, &it.URL, &it.Title, &it.Author, &it.Content, &it.Summary,
		&it.EnclosureURL, &it.EnclosureType, &published, &it.Read, &labels, &byAI, &laterAt, &laterUntil, &it.Size, &it.Covered, &it.ByRule, &it.Kept, &it.Echo, &it.EchoTitle, &it.Opened, &it.Said,
		&it.FromPage, &it.Page.Said, &it.Page.SaidBy, &it.TranscriptURL, &it.Page.Tries, &triedAt, &it.Page.Refused, &it.Page.When, &it.Page.Proxy,
		&it.Seconds, &it.Heard, &heardAt, &it.Place, &fetched, &it.Picture)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	it.Published, it.Fetched, it.Page.TriedAt = time.Unix(published, 0), time.Unix(fetched, 0), time.Unix(triedAt, 0)
	if heardAt > 0 {
		it.HeardAt = time.Unix(heardAt, 0)
	}
	if laterAt > 0 {
		it.LaterAt = time.Unix(laterAt, 0)
	}
	if laterUntil > 0 {
		it.LaterUntil = time.Unix(laterUntil, 0)
	}
	return &it, errors.Join(json.Unmarshal([]byte(labels), &it.Labels), json.Unmarshal([]byte(byAI), &it.AILabels))
}

// where is the filter of q, after the joins of itemsFrom, with its arguments.
func (q Query) where() (string, []any) {
	var where []string
	args := []any{}
	// What a person follows, and what they kept from a source they no longer follow.
	where = append(where, visible)
	if q.SourceID != "" {
		where = append(where, "i.source_id = ?")
		args = append(args, q.SourceID)
	}
	if q.Folder != "" {
		where = append(where, "sub.folder = ?")
		args = append(args, q.Folder)
	}
	if q.Unread {
		where = append(where, unreadNow)
		args = append(args, q.Now.Unix())
	}
	if q.Read {
		where = append(where, "NOT ("+unreadNow+")")
		args = append(args, q.Now.Unix())
	}
	if q.Followed {
		where = append(where, "sub.source_id IS NOT NULL")
	}
	if q.Kept {
		where = append(where, isKept)
	}
	if q.NotKept {
		where = append(where, "NOT "+isKept)
	}
	if !q.Until.IsZero() {
		where = append(where, "i.fetched_at <= ?")
		args = append(args, q.Until.Unix())
	}
	if q.Later {
		where = append(where, isLater)
	}
	if q.Heard {
		where = append(where, "coalesce(st.heard, 0) > 0")
	}
	if q.Episodes {
		where = append(where, isAudio+" AND coalesce(st.heard, 0) = 0")
	}
	if q.Label != "" {
		where = append(where, "EXISTS (SELECT 1 FROM item_labels l WHERE l.item_id = i.id AND l.label = ?)")
		args = append(args, q.Label)
	}
	if q.Entity != 0 {
		where = append(where, "i.id IN (SELECT item_id FROM item_entities WHERE entity_id = ?)")
		args = append(args, q.Entity)
	}
	asked := words.Parse(q.Search)
	if q.Untouched {
		where = append(where, "NOT "+chosenByHand)
	}
	// A search and a subject ask for something by name, and find what is muted too.
	if q.Untouched || (!asked.Names() && q.Entity == 0) {
		where = append(where, "NOT "+hidden)
	}
	found, foundArgs := itemSearch.where(asked, q.Now)
	where, args = append(where, found...), append(args, foundArgs...)
	if !q.Fetched.IsZero() {
		where = append(where, "i.fetched_at >= ?")
		args = append(args, q.Fetched.Unix())
	}
	if q.After != 0 {
		where = append(where, "i.id > ?")
		args = append(args, q.After)
	}
	if !q.BeforeTime.IsZero() {
		if q.Oldest {
			where = append(where, "(i.published > ? OR (i.published = ? AND i.id > ?))")
		} else {
			where = append(where, "(i.published < ? OR (i.published = ? AND i.id < ?))")
		}
		args = append(args, q.BeforeTime.Unix(), q.BeforeTime.Unix(), q.BeforeID)
	}
	return "FROM items i " + itemJoins + " WHERE " + strings.Join(where, " AND "), args
}

// itemJoins are the tables itemColumns and Query.where read beside items i.
const itemJoins = `JOIN sources s ON s.id = i.source_id
	LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
	LEFT JOIN item_states st ON st.item_id = i.id
	` + itemPage

// Items lists items, newest first unless q says otherwise. Content is left out: a list shows the summary.
func (s *Store) Items(ctx context.Context, q Query) ([]Item, error) {
	from, args := q.where()
	if q.Search != "" && q.SourceID == "" {
		// A search walks the articles in the list's order and keeps those that match, which stops at the page. Left to
		// itself SQLite looks up every match and sorts them: 0.2 s for a common word in a year of 200 sources.
		from = strings.Replace(from, "FROM items i ", "FROM items i INDEXED BY items_published ", 1)
	}
	limit := q.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit)
	way := "DESC"
	if q.Oldest {
		way = "ASC"
	}
	// The page is chosen on ids alone, and only its rows get their columns: SQLite computes every column of every
	// match before it sorts, and a column here runs five subqueries, so a search that matches thousands of articles
	// took most of a second (finding S1 of docs/review/2026-12-21-architecture-review.md).
	// #nosec G202 -- fixed columns and the filter of Query.where, whose values are parameters
	rows, err := s.rd.QueryContext(ctx, "WITH page AS MATERIALIZED (SELECT i.id, i.published "+from+
		" ORDER BY i.published "+way+", i.id "+way+" LIMIT ?) SELECT "+listColumns+
		" FROM page JOIN items i ON i.id = page.id "+itemJoins+" ORDER BY page.published "+way+", page.id "+way, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *it)
	}
	return all, rows.Err()
}

// CountItems counts what Items would list, without a limit.
func (s *Store) CountItems(ctx context.Context, q Query) (int, error) {
	from, args := q.where()
	var n int
	err := s.rd.QueryRowContext(ctx, "SELECT count(*) "+from, args...).Scan(&n)
	return n, err
}

// Arrived counts the articles published since then in the sources followed, read or not, and those sources.
func (s *Store) Arrived(ctx context.Context, since time.Time) (articles, sources int, err error) {
	err = s.rd.QueryRowContext(ctx, `SELECT count(*), count(DISTINCT i.source_id) FROM items i
		JOIN subscriptions sub ON sub.source_id = i.source_id WHERE i.published >= ?`, since.Unix()).Scan(&articles, &sources)
	return articles, sources, err
}

// matchQuery turns what a person typed into an FTS5 query: every word must be there, the last one may be the start
// of a word. Quotes keep FTS5's syntax out.
func matchQuery(typed string) string {
	var terms []string
	for _, w := range strings.FieldsFunc(typed, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		terms = append(terms, `"`+w+`"`)
	}
	if len(terms) == 0 {
		return ""
	}
	terms[len(terms)-1] += "*"
	return strings.Join(terms, " ")
}

// Item reads one item with its content, if the person may see it.
func (s *Store) Item(ctx context.Context, id int64) (*Item, error) {
	return itemIn(ctx, s.rd, id)
}

func itemIn(ctx context.Context, db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, id int64) (*Item, error) {
	return scanItem(db.QueryRowContext(ctx, "SELECT "+itemColumns+`
		FROM items i `+itemJoins+`
		WHERE i.id = ? AND `+visible, id))
}

// SetRead marks an item read or unread.
func (s *Store) SetRead(ctx context.Context, id int64, read bool, now time.Time) error {
	if _, err := s.Item(ctx, id); err != nil {
		return err
	}
	at := int64(0)
	if read {
		at = now.Unix()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at) VALUES (?, ?)
		ON CONFLICT DO UPDATE SET read_at = excluded.read_at`, id, at)
	return err
}

// ErrNoAudio says that an item has no sound to listen to.
var ErrNoAudio = errors.New("not an episode")

// HasAudio says whether the item is an episode to listen to.
func (it *Item) HasAudio() bool {
	return it.EnclosureURL != "" && strings.HasPrefix(strings.ToLower(it.EnclosureType), "audio/")
}

// heardAll says whether who stopped at that second heard the episode: they were in its last 30 seconds, or in the last
// twentieth of one shorter than ten minutes.
func heardAll(at, seconds int) bool {
	return seconds > 0 && at >= seconds-min(30, seconds/20)
}

// SetHeard keeps where the person stopped in an episode, and how long it is when the player says (0: as known). One
// heard to the end, or said to be finished, is read and starts over the next time; it answers whether it was.
func (s *Store) SetHeard(ctx context.Context, id int64, at, seconds int, finished bool, now time.Time) (bool, error) {
	it, err := s.Item(ctx, id)
	if err != nil {
		return false, err
	}
	if !it.HasAudio() {
		return false, ErrNoAudio
	}
	if seconds == 0 {
		seconds = it.Seconds
	}
	finished = finished || heardAll(at, seconds)
	readAt := int64(0)
	if finished {
		at, readAt = 0, now.Unix()
	}
	return finished, s.inTx(ctx, func(tx *sql.Tx) error {
		if seconds != it.Seconds {
			if _, err := tx.ExecContext(ctx, "UPDATE items SET enclosure_seconds = ? WHERE id = ?", seconds, id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at, heard, heard_at) VALUES (?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET heard = excluded.heard, heard_at = excluded.heard_at,
			read_at = iif(read_at > 0, read_at, excluded.read_at)`, id, readAt, at, now.Unix())
		return err
	})
}

// SetPlace keeps where the person stopped reading an article; 0 is from the start, also once they reached the end.
func (s *Store) SetPlace(ctx context.Context, id int64, place int) error {
	if _, err := s.Item(ctx, id); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, place) VALUES (?, ?)
		ON CONFLICT DO UPDATE SET place = excluded.place`, id, place)
	return err
}

// SetLater puts an item off to read later, until a time or, with until zero, until the person has time. What is put off
// is still to read, also when it was opened before, which marks it read. A zero at takes it back.
func (s *Store) SetLater(ctx context.Context, id int64, at, until time.Time) error {
	if _, err := s.Item(ctx, id); err != nil {
		return err
	}
	unix := func(t time.Time) int64 {
		if t.IsZero() {
			return 0
		}
		return t.Unix()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, later_at, later_until) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET later_at = excluded.later_at, later_until = excluded.later_until,
		read_at = iif(excluded.later_at > 0, 0, read_at)`,
		id, unix(at), unix(until))
	return err
}

// CountLater counts what is listed under Later: put off, and still to read.
func (s *Store) CountLater(ctx context.Context) (n int, err error) {
	err = s.rd.QueryRowContext(ctx, `SELECT count(*) FROM item_states st JOIN items i ON i.id = st.item_id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE st.later_at > 0 AND st.read_at = 0 AND `+visible).Scan(&n)
	return n, err
}

// MarkAllRead marks read every item that q lists (without its limit) up to and including the newest one shown.
func (s *Store) MarkAllRead(ctx context.Context, q Query, upTo int64, now time.Time) (int64, error) {
	var where []string
	args := []any{now.Unix(), upTo, now.Unix()}
	if q.SourceID != "" {
		where = append(where, "i.source_id = ?")
		args = append(args, q.SourceID)
	}
	if q.Folder != "" {
		where = append(where, "sub.folder = ?")
		args = append(args, q.Folder)
	}
	extra := ""
	if len(where) > 0 {
		extra = " AND " + strings.Join(where, " AND ")
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at)
		SELECT i.id, ? FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		WHERE i.id <= ? AND `+listedNow+extra+`
		ON CONFLICT DO UPDATE SET read_at = excluded.read_at`, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
