package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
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
	// ReadAt is when it was read, or skipped (zero: neither), and Read whether it was. OpenedAt is when the person last
	// opened it, and TouchedAt when they last did anything with it (zero: never).
	Read                        bool
	ReadAt, OpenedAt, TouchedAt time.Time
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
	// KeptIn is the category of that copy, empty for none.
	KeptIn string
	// Echo is something the person kept that this article relates to, and its title; 0 when none.
	Echo      int64
	EchoTitle string
	// FromPage says that Content is the text of the article's page, not its feed's; Page is what is known of reading it.
	// Of an episode whose TranscriptURL is not empty, the page is that file: what is said in it.
	FromPage bool
	// Paid says that its own site declares it to be for those who pay; false when it does not, or nobody looked.
	Paid          bool
	Page          PageState
	TranscriptURL string
	// Picture is where the app asks for the picture that stands for it, an episode's or its podcast's; empty when it has
	// none.
	Picture string
	// Versions are the other articles on the same news the person can read, the newest first, and story what holds them
	// together (0: none); only where Versions was asked for them.
	Versions []Version
	story    int64
	// EditedAt is when what it says was last found changed, after it came out (zero: never).
	EditedAt time.Time
	// key is its place in the list it came in, for the page after it.
	key int64
}

// Where an article is: nothing was done with it, it is put off to read later, opened and not finished, read, or set
// aside as read without opening it. Opening is not reading (OpenSpec change one-library).
const (
	StateNew     = "new"
	StateLater   = "later"
	StateStarted = "started"
	StateRead    = "read"
	StateSkipped = "skipped"
)

// State says where the article is.
func (it *Item) State() string {
	opened := it.OpenedAt
	if it.HeardAt.After(opened) {
		opened = it.HeardAt
	}
	switch {
	case it.Read && opened.IsZero():
		return StateSkipped
	case it.Read:
		return StateRead
	case !it.LaterAt.IsZero() && !it.LaterAt.Before(opened):
		return StateLater
	case !opened.IsZero():
		return StateStarted
	}
	return StateNew
}

// NewItem is an item as a fetch found it, already sanitised. Text is its plain text, for search and rules.
type NewItem struct {
	GUID, URL, Title, Author, Content, Summary, Text string
	EnclosureURL, EnclosureType                      string
	Seconds                                          int // how long the episode lasts; 0 unknown
	Published                                        time.Time
	TranscriptURL                                    string            // what is said in the episode, when its feed has it
	Picture                                          string            // where the app asks for its picture, through this server
	Chapters                                         []content.Chapter // the contents a book gives of itself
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

// AddItems stores the items of a fetch that are new, and updates those whose text changed. It returns how many were new. Of
// two published at the same moment, as all without a date are, the last one given is the newer.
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
				var left bool
				if left, err = wasLeft(ctx, tx, sourceID, it.GUID); err != nil || left {
					break
				}
				if id, err = insertItem(ctx, tx, sourceID, it, published, now); err == nil {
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
				var was, title, address string
				if err = tx.QueryRowContext(ctx, "SELECT content, title, url FROM items WHERE id = ?", id).Scan(&was, &title, &address); err != nil ||
					was == it.Content && title == it.Title && address == it.URL {
					break
				}
				if err = feedEdited(ctx, tx, id, title, was, it, now); err != nil {
					return err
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
		// The oldest go, except what the person chose to keep. Saved pages were chosen one by one. Until the first page of
		// an archive was read, what the feed still has beyond KeepItems goes as before: it would come back as new.
		// #nosec G202 -- chosen is fixed SQL with a fixed column name; the values are parameters
		res, err := tx.ExecContext(ctx, `DELETE FROM items WHERE source_id = ?1 AND source_id NOT IN (SELECT id FROM sources WHERE url = '`+SavedSourceURL+`') AND id NOT IN (
			SELECT id FROM items WHERE source_id = ?1 ORDER BY published DESC, id DESC
			LIMIT iif(EXISTS (SELECT 1 FROM archives a WHERE a.source_id = ?1 AND a.pages > 0), ?3, ?2))
			AND id NOT IN (SELECT item_id FROM queue)
			AND NOT `+chosen("items.id"), sourceID, KeepItems, ArchiveItems)
		if err != nil {
			return err
		}
		if gone, err := res.RowsAffected(); err != nil || gone == 0 {
			return err
		}
		if err := leave(ctx, tx, sourceID, items); err != nil {
			return err
		}
		ids := make([]int64, len(fresh))
		for i := range fresh {
			ids[i] = fresh[i].id
		}
		return tx.QueryRowContext(ctx, "SELECT count(*) FROM items WHERE id IN (SELECT value FROM json_each(?))", idList(ids)).Scan(&added)
	})
	return added, err
}

// An item that goes to make room, while its feed still has it, is noted among the addresses seen of its source
// (page_links), or the next fetch would bring it back as new: a feed of 1,300 articles without dates gave hundreds
// of articles already read as unread at every fetch.

// mostLeft is how many bytes of these addresses are noted of one source: beyond them, those its feed has no more are
// forgotten. A feed that names its items anew at every fetch would otherwise fill the disk.
const mostLeft = 4 << 20

// leave notes those of items that are not stored.
func leave(ctx context.Context, tx *sql.Tx, sourceID string, items []NewItem) error {
	guids := make([]string, len(items))
	for i := range items {
		guids[i] = items[i].GUID
	}
	had := asJSON(guids)
	if _, err := tx.ExecContext(ctx, `INSERT INTO page_links (source_id, url) SELECT ?1, value FROM json_each(?2)
		WHERE NOT EXISTS (SELECT 1 FROM items WHERE source_id = ?1 AND guid = value) ON CONFLICT DO NOTHING`, sourceID, had); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM page_links WHERE source_id = ?1 AND url NOT IN (SELECT value FROM json_each(?2))
		AND (SELECT sum(octet_length(url)) FROM page_links WHERE source_id = ?1) > ?3`, sourceID, had, mostLeft)
	return err
}

// wasLeft says whether leave noted the item a source calls guid.
func wasLeft(ctx context.Context, tx *sql.Tx, sourceID, guid string) (left bool, err error) {
	err = tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM page_links WHERE source_id = ? AND url = ?)", sourceID, guid).Scan(&left)
	return left, err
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

// chosen is the condition that the person chose the item whose id is the column named: opened it, kept it, put it in a collection
// themselves, put it off until later and not read it yet, has it among today's five or on a front page, laid it on a table, or sent it to OpenTodo and not
// done it yet. A chosen item outlives the KeepItems of its source and the source itself, when it is not followed any
// more; what a rule or the AI labelled does not count, or a broad rule would keep everything.
func chosen(id string) string {
	return `(EXISTS (SELECT 1 FROM item_states c WHERE c.item_id = ` + id + ` AND ((c.later_at > 0 AND c.read_at = 0) OR c.opened_at > 0))
		OR EXISTS (SELECT 1 FROM memory c WHERE c.item_id = ` + id + ` AND c.item_id > 0)
		OR ` + filedByHand(id) + `
		OR EXISTS (SELECT 1 FROM picks c WHERE c.item_id = ` + id + `)
		OR EXISTS (SELECT 1 FROM front_picks c WHERE c.item_id = ` + id + `)
		OR EXISTS (SELECT 1 FROM table_cards c WHERE c.item_id = ` + id + ` AND c.item_id > 0)
		OR EXISTS (SELECT 1 FROM otd_tasks c WHERE c.item_id = ` + id + ` AND c.closed_at = 0))`
}

// visible is the condition that the person of the joins sub and st (itemJoins) may see item i: they follow its
// source, opened it once, kept it, or laid it on a table.
const visible = "(sub.source_id IS NOT NULL OR coalesce(st.opened_at, 0) > 0 OR " + isKept + " OR " + onTable + ")"

// onTable is the condition that item i is on one of the person's tables.
const onTable = "EXISTS (SELECT 1 FROM table_cards tc WHERE tc.item_id = i.id AND tc.item_id > 0)"

// expected is the condition that item i has a place among what is still to read: what was only opened, of a source not
// followed any more, does not.
const expected = "(sub.source_id IS NOT NULL OR " + isKept + ")"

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
var listedNow = unreadNow + " AND NOT " + hidden

// Query says which items to list.
type Query struct {
	SourceID string // empty for every source followed
	Folder   string // only sources in this folder
	Unread   bool   // unread, and not put off until later
	Unopened bool   // never opened nor listened to: what may still be offered
	// Shelf is one of the lists of the library, empty for the others.
	Shelf string
	// Untouched leaves out what the person opened, kept, put off or collected, and what is muted already.
	Untouched bool
	Later     bool      // put off to read later, and unread
	Heard     bool      // episodes half heard
	Episodes  bool      // episodes nobody started
	Now       time.Time // for what was put off until a time
	Label     string    // only items in this collection, or below it
	Entity    int64     // only items that name this entity
	Search    string    // what to find in the title, author or text, as words.Parse reads it
	Fetched   time.Time // only items fetched since then
	// Since leaves out what was published before it.
	Since time.Time
	// The next five are for the other RSS apps (apps.go). Until lists only items fetched up to then; Followed leaves out
	// what was kept from a source not followed any more; Read is what is not among the unread; Kept and NotKept what
	// is in the memory and what is not.
	Until                         time.Time
	Followed, Read, Kept, NotKept bool
	After                         int64 // only items stored after this one (by id)
	// Once lists each piece of news once: see onceOnly, and known for the unread.
	Once bool
	// Oldest lists the oldest first, instead of the newest.
	Oldest bool
	// WithEpisodes lists podcast episodes among the articles, for the other RSS apps, which have one list (see apart).
	WithEpisodes bool
	// ByPlace lists a collection that has an order of its own (OwnOrder) in that order; Label says which one.
	ByPlace bool
	// Before lists the items that come after this one in the list, by its Cursor, for the next page.
	Before *Cursor
	Limit  int
	// IDs, when there are any, lists only these.
	IDs []int64
	// Front, when not nil, lists only what fits a front page; About are then the articles that are about its subject.
	Front *FrontDraws
	About []int64
}

// apart says that the list is of articles alone: podcasts have a place of their own (OpenSpec change podcast-area). Their
// episodes are in their source and in the lists of episodes, and where something finds them or the person put them: a
// search, a subject, a collection, what is kept.
func (q Query) apart() bool {
	return q.SourceID == "" && q.Label == "" && q.Entity == 0 && !q.Kept && !q.Heard && !q.Episodes && !q.WithEpisodes && q.Search == ""
}

// Cursor is the place of an item in a list.
type Cursor struct{ Key, ID int64 }

// Cursor is where the item is in the list Items gave it in.
func (it *Item) Cursor() Cursor { return Cursor{it.key, it.ID} }

// The lists of the library: what the person did something with, what they put off or left before its end, what they
// read, each by when they last touched it; and what they never opened, skipped or not, by when it was published.
const (
	ShelfRecent = "recent"
	ShelfToRead = "toread"
	ShelfRead   = "read"
	ShelfNew    = "new"
)

// Shelves are the lists of the library.
var Shelves = []string{ShelfRecent, ShelfToRead, ShelfRead, ShelfNew}

// wasOpened says that the person opened item i (its state is st), or listened to it.
const wasOpened = "(coalesce(st.opened_at, 0) > 0 OR coalesce(st.heard_at, 0) > 0)"

// shelves are the conditions of the lists of the library. A rule may have put off what nobody touched.
var shelves = map[string]string{
	ShelfRecent: "st.touched_at > 0",
	ShelfToRead: "st.item_id IS NOT NULL AND st.read_at = 0 AND (st.later_at > 0 OR " + wasOpened + ")",
	ShelfRead:   "st.read_at > 0 AND " + wasOpened,
	ShelfNew:    "NOT " + wasOpened + " AND NOT " + isLater,
}

// key is what a list is ordered by, with its arguments, and the way: by day of publication unless the list is of what
// was touched, or a collection has an order of its own.
func (q Query) key() (key string, args []any, way string) {
	switch {
	case q.ByPlace: // what a rule or the AI put there has no place, and comes last
		return "coalesce((SELECT o.place FROM item_labels o WHERE o.item_id = i.id AND o.label = ? AND o.place > 0), 1000000000)", []any{q.Label}, "ASC"
	case q.Shelf == ShelfToRead:
		return "max(st.touched_at, st.later_at)", nil, "DESC"
	case q.Shelf == ShelfRecent, q.Shelf == ShelfRead:
		return "st.touched_at", nil, "DESC"
	case q.Oldest:
		return "i.published", nil, "ASC"
	}
	return "i.published", nil, "DESC"
}

// sourceName is what the source of item i is called: the person's name for it, or its own. An article found on the web is
// from its site, not from the source that holds them all.
const sourceName = "iif(s.url = '" + WebSourceURL + "', " + siteOf + "(i.url), coalesce(nullif(sub.title, ''), s.title, ''))"

// itemContent is the text of item i as it is read: its page's when there is one (p), or its feed's.
const itemContent = "coalesce(nullif(p.content, ''), i.content)"

// What an item i is, with its source s and its state st: an episode, as HasAudio says; an issue of a newsletter, as
// kindOf says; put off to read later, and unread; and come from a file of the type given.
const (
	isAudio = "(i.enclosure_url != '' AND lower(i.enclosure_type) LIKE 'audio/%')"
	isLater = "(coalesce(st.read_at, 0) = 0 AND coalesce(st.later_at, 0) > 0)"
	isFile  = "EXISTS (SELECT 1 FROM item_files f WHERE f.item_id = i.id AND f.type = ?)"
)

const isMail = "(s.url LIKE '" + MailSourcePrefix + "%')"

// coveredBy is how many other sources write about the news of item i.
const coveredBy = `(SELECT count(DISTINCT o.source_id) FROM story_items a JOIN story_items b ON b.story_id = a.story_id
	JOIN items o ON o.id = b.item_id WHERE a.item_id = i.id AND o.source_id != i.source_id)`

// itemPage joins the page of item i.
const itemPage = "LEFT JOIN item_pages p ON p.item_id = i.id"

// listColumns are itemColumns without the text: a list shows the summary.
var listColumns = strings.Replace(itemColumns, itemContent, "''", 1)

var itemColumns = `i.id, i.source_id, ` + sourceName + `, i.url, i.title, i.author, ` + itemContent + `, i.summary,
	i.enclosure_url, i.enclosure_type, i.published, coalesce(st.read_at, 0), coalesce(st.touched_at, 0),
	` + collectionsOf("i.id") + `,
	coalesce((SELECT json_group_array(json_object('label', label, 'temporary', json(iif(temporary, 'true', 'false')))) FROM
	 (SELECT l.label, ` + temporary("l.label") + ` AS temporary FROM item_labels l WHERE l.item_id = i.id AND l.by_ai = 1 ORDER BY l.label)), '[]'),
	coalesce(st.later_at, 0), coalesce(st.later_until, 0), ` + readingSize(itemContent) + `,
	` + coveredBy + `,
	coalesce((SELECT l.label FROM item_labels l WHERE l.item_id = i.id
	 AND l.rule_id != '' ORDER BY l.label LIMIT 1), ''),
	coalesce((SELECT m.id FROM memory m WHERE m.item_id = i.id AND m.item_id > 0), 0),
	coalesce((SELECT m.category FROM memory m WHERE m.item_id = i.id AND m.item_id > 0), ''),
	coalesce((SELECT e.memory_id FROM memory_echoes e WHERE e.item_id = i.id
	 ORDER BY e.score DESC LIMIT 1), 0),
	coalesce((SELECT m.title FROM memory_echoes e JOIN memory m ON m.id = e.memory_id
	 WHERE e.item_id = i.id ORDER BY e.score DESC LIMIT 1), ''), coalesce(st.opened_at, 0),
	(SELECT f.more FROM pick_feedback f WHERE f.item_id = i.id),
	coalesce(p.content, '') != '', coalesce(p.said, 0), coalesce(p.said_by, ''), i.transcript_url, coalesce(p.tries, 0), coalesce(p.tried_at, 0), coalesce(p.refused, 0), iif(s.watch != '', 'never', coalesce(sub.pages, '')), coalesce(sub.proxy, 0), coalesce(sub.text_service, ''), ` + isPaid + `,
	i.enclosure_seconds, coalesce(st.heard, 0), coalesce(st.heard_at, 0), coalesce(st.place, 0), i.fetched_at,
	CASE WHEN i.picture = '' AND ` + isAudio + ` THEN (SELECT f.picture FROM sources f WHERE f.id = i.source_id) ELSE i.picture END,
	coalesce((SELECT max(e.until) FROM item_edits e WHERE e.item_id = i.id AND e.page = (coalesce(p.content, '') != '')), 0)`

// UnreadAt says whether the article is among the unread at now, as unreadNow does: not read, nor put off until later.
func (it *Item) UnreadAt(now time.Time) bool {
	off := !it.LaterAt.IsZero() && (it.LaterUntil.IsZero() || it.LaterUntil.After(now))
	return !it.Read && !off
}

// scanItem reads itemColumns, and what comes after them into more.
func scanItem(row interface{ Scan(...any) error }, more ...any) (*Item, error) {
	var it Item
	var published, readAt, touchedAt, openedAt, laterAt, laterUntil, triedAt, heardAt, fetched, editedAt int64
	var labels, byAI string
	err := row.Scan(append([]any{&it.ID, &it.SourceID, &it.SourceName, &it.URL, &it.Title, &it.Author, &it.Content, &it.Summary,
		&it.EnclosureURL, &it.EnclosureType, &published, &readAt, &touchedAt, &labels, &byAI, &laterAt, &laterUntil, &it.Size, &it.Covered, &it.ByRule, &it.Kept, &it.KeptIn, &it.Echo, &it.EchoTitle, &openedAt, &it.Said,
		&it.FromPage, &it.Page.Said, &it.Page.SaidBy, &it.TranscriptURL, &it.Page.Tries, &triedAt, &it.Page.Refused, &it.Page.When, &it.Page.Proxy, &it.Page.Service, &it.Paid,
		&it.Seconds, &it.Heard, &heardAt, &it.Place, &fetched, &it.Picture, &editedAt}, more...)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	it.Published, it.Fetched, it.Page.TriedAt = time.Unix(published, 0), time.Unix(fetched, 0), time.Unix(triedAt, 0)
	moment := func(unix int64) (at time.Time) {
		if unix > 0 {
			at = time.Unix(unix, 0)
		}
		return at
	}
	it.ReadAt, it.OpenedAt, it.TouchedAt = moment(readAt), moment(openedAt), moment(touchedAt)
	it.HeardAt, it.LaterAt, it.LaterUntil = moment(heardAt), moment(laterAt), moment(laterUntil)
	it.EditedAt = moment(editedAt)
	it.Read, it.Opened = readAt > 0, openedAt > 0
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
		where = append(where, expected, unreadNow)
		args = append(args, q.Now.Unix())
		if q.Once {
			where = append(where, "NOT "+known)
		}
	}
	if q.Unopened {
		where = append(where, "NOT "+wasOpened)
	}
	if q.Shelf != "" {
		where = append(where, shelves[q.Shelf])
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
	if !q.Since.IsZero() {
		where = append(where, "i.published >= ?")
		args = append(args, q.Since.Unix())
	}
	if !q.Until.IsZero() {
		where = append(where, "i.fetched_at <= ?")
		args = append(args, q.Until.Unix())
	}
	if q.Later {
		// isLater, said so that SQLite begins with the few that were put off: it walked every article to find them.
		where = append(where, "i.id IN (SELECT o.item_id FROM item_states o WHERE o.later_at > 0 AND o.read_at = 0)")
	}
	if q.Heard {
		where = append(where, "i.id IN (SELECT o.item_id FROM item_states o WHERE o.heard > 0 AND o.read_at = 0)")
	}
	if q.Episodes {
		where = append(where, isAudio+" AND coalesce(st.heard, 0) = 0")
	}
	if q.Label != "" {
		where = append(where, itemWithin("i.id"))
		args = append(args, itemWithinArgs(q.Label)...)
	}
	if q.Entity != 0 {
		where = append(where, "i.id IN (SELECT item_id FROM item_names WHERE name_id IN "+writingsOf+")")
		args = append(args, q.Entity, q.Entity)
	}
	if q.apart() {
		where = append(where, "NOT "+isAudio)
	}
	asked := words.Parse(q.Search)
	if q.Untouched {
		where = append(where, "NOT "+chosenByHand)
	}
	// A search and a subject ask for something by name, and find what is muted too.
	if q.Untouched || (!asked.Names() && q.Entity == 0) {
		where = append(where, "NOT "+hidden)
	}
	found, foundArgs := itemSearch.where(asked, q.Now, q.After)
	where, args = append(where, found...), append(args, foundArgs...)
	if !q.Fetched.IsZero() {
		where = append(where, "i.fetched_at >= ? AND i.archive = 0")
		args = append(args, q.Fetched.Unix())
	}
	if q.After != 0 {
		where = append(where, "i.id > ? AND i.archive = 0")
		args = append(args, q.After)
	}
	if q.Front != nil {
		cond, condArgs := q.Front.where(q.Now, q.About)
		where, args = append(where, cond...), append(args, condArgs...)
	}
	if len(q.IDs) > 0 {
		where = append(where, "i.id IN (SELECT value FROM json_each(?))")
		args = append(args, idList(q.IDs))
	}
	if q.Before != nil {
		key, keyArgs, way := q.key()
		after := "<"
		if way == "ASC" {
			after = ">"
		}
		where = append(where, "("+key+", i.id) "+after+" (?, ?)")
		args = append(append(args, keyArgs...), q.Before.Key, q.Before.ID)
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
	if q.Limit <= 0 || q.Limit > 200 {
		q.Limit = 50
	}
	if q.Once {
		return s.itemsOnce(ctx, q)
	}
	return s.items(ctx, q)
}

func (s *Store) items(ctx context.Context, q Query) ([]Item, error) {
	from, args := q.where()
	key, keyArgs, way := q.key()
	if q.Search != "" && q.SourceID == "" && q.After == 0 && key == "i.published" {
		// A search walks the articles in the list's order and keeps those that match, which stops at the page. Left to
		// itself SQLite looks up every match and sorts them: 0.2 s for a common word in a year of 200 sources. What came
		// after an article is few, and is looked up by its id.
		from = strings.Replace(from, "FROM items i ", "FROM items i INDEXED BY items_published ", 1)
	}
	args = append(slices.Concat(keyArgs, args), q.Limit)
	// The page is chosen on ids alone, and only its rows get their columns: SQLite computes every column of every
	// match before it sorts, and a column here runs five subqueries, so a search that matches thousands of articles
	// took most of a second (finding S1 of docs/review/2026-12-21-architecture-review.md).
	// #nosec G202 -- fixed columns and the filter of Query.where, whose values are parameters
	rows, err := s.rd.QueryContext(ctx, "WITH page AS MATERIALIZED (SELECT i.id, "+key+" AS key "+from+
		" ORDER BY key "+way+", i.id "+way+" LIMIT ?) SELECT "+listColumns+", page.key"+
		" FROM page JOIN items i ON i.id = page.id "+itemJoins+" ORDER BY page.key "+way+", page.id "+way, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Item
	for rows.Next() {
		var key int64
		it, err := scanItem(rows, &key)
		if err != nil {
			return nil, err
		}
		it.key = key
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

// SourcesOf are the sources of what q lists.
func (s *Store) SourcesOf(ctx context.Context, q Query) (map[string]bool, error) {
	from, args := q.where()
	all := map[string]bool{}
	// #nosec G202 -- the filter of Query.where, whose values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var id string
		err := scan(&id)
		all[id] = true
		return err
	}, "SELECT DISTINCT i.source_id "+from, args...)
	return all, err
}

// Arrived counts the articles published since then in the sources followed, read or not, and those sources; episodes
// are no articles.
func (s *Store) Arrived(ctx context.Context, since time.Time) (articles, sources int, err error) {
	err = s.rd.QueryRowContext(ctx, `SELECT count(*), count(DISTINCT i.source_id) FROM items i
		JOIN subscriptions sub ON sub.source_id = i.source_id WHERE i.published >= ? AND NOT `+isAudio, since.Unix()).Scan(&articles, &sources)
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
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at, touched_at) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET read_at = excluded.read_at, touched_at = excluded.touched_at`, id, at, now.Unix())
	return err
}

// ErrState says that a state is not one a person can give an article.
var ErrState = errors.New("not a state")

// SetState puts an article where the person says it is, whatever was done with it: new is as if they never touched it,
// started opened and to finish, read read, also when it never was opened here, and skipped set aside. Putting it off has
// a time, and is SetLater's.
func (s *Store) SetState(ctx context.Context, id int64, state string, now time.Time) error {
	if _, err := s.Item(ctx, id); err != nil {
		return err
	}
	const row = "INSERT INTO item_states (item_id, read_at, opened_at, touched_at) VALUES (?1, ?2, ?3, ?4) ON CONFLICT DO UPDATE SET read_at = ?2, "
	const forgotten = "opened_at = ?3, touched_at = ?4, heard = 0, heard_at = 0, place = 0"
	at := now.Unix()
	var err error
	switch state {
	case StateNew:
		_, err = s.db.ExecContext(ctx, row+forgotten+", later_at = 0, later_until = 0", id, 0, 0, 0)
	case StateStarted:
		_, err = s.db.ExecContext(ctx, row+"opened_at = iif(opened_at > 0, opened_at, ?3), touched_at = ?4, later_at = 0, later_until = 0", id, 0, at, at)
	case StateRead:
		_, err = s.db.ExecContext(ctx, row+"opened_at = iif(opened_at > 0, opened_at, ?3), touched_at = ?4", id, at, at, at)
	case StateSkipped:
		_, err = s.db.ExecContext(ctx, row+forgotten, id, at, 0, at)
	default:
		err = ErrState
	}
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
		_, err := tx.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at, heard, heard_at, touched_at) VALUES (?1, ?2, ?3, ?4, ?4)
			ON CONFLICT DO UPDATE SET heard = excluded.heard, heard_at = excluded.heard_at, touched_at = excluded.touched_at,
			read_at = iif(read_at > 0, read_at, excluded.read_at)`, id, readAt, at, now.Unix())
		if err == nil && finished {
			_, err = tx.ExecContext(ctx, "DELETE FROM queue WHERE item_id = ?", id)
		}
		return err
	})
}

// SetPlace keeps where the person stopped reading an article; 0 is from the start, also once they reached the end.
func (s *Store) SetPlace(ctx context.Context, id int64, place int, now time.Time) error {
	if _, err := s.Item(ctx, id); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, place, touched_at) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET place = excluded.place, touched_at = excluded.touched_at`, id, place, now.Unix())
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
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, later_at, later_until, touched_at) VALUES (?1, ?2, ?3, ?2)
		ON CONFLICT DO UPDATE SET touched_at = max(touched_at, excluded.touched_at), later_at = excluded.later_at, later_until = excluded.later_until,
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

// MarkAllRead marks read every item that q lists (without its limit) up to and including the newest one shown: the
// episodes of a podcast only when it is the source, or when q asks for them: then they are all it marks.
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
	if q.Episodes {
		where = append(where, isAudio)
	} else if q.apart() {
		where = append(where, "NOT "+isAudio)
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
