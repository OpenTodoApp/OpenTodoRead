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

	"github.com/OpenTodoApp/OpenTodoRead/internal/readlater"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// Links saved in another app come into the memory all at once (OpenSpec: memory, "Bringing in saved links"). Those that
// come without a text wait in kept_waiting until their page is read; their highlights wait with them, as a highlight is
// words of the text.

// Imported is a link saved elsewhere, to keep.
type Imported struct {
	Page
	Category string
	Note     string
	Quotes   []readlater.Quote
	SavedAt  time.Time // zero when it is not known
	Said     bool      // the text is what is said in a video, with its times
}

// Better says whether its text is to take the place of the one something has: the longer of the two stays, and of what is
// said in a video the one with times.
func (in Imported) Better(safe, text string) bool {
	own, has := utf8.RuneCountInString(in.plain()), utf8.RuneCountInString(strings.Join(strings.Fields(text), " "))
	return own > has || own == has && in.timesFor(safe)
}

func (in Imported) timesFor(safe string) bool { return in.Said && !transcript.Timed(safe) }

// ImportTries is how many times the page of an imported link is tried before only the link is left.
const ImportTries = 3

// Import keeps what is not in the memory yet, and says which were: the others only get what they lack, a text and
// highlights, so that the same file twice changes nothing. A link to an article that is here already keeps that article.
func (s *Store) Import(ctx context.Context, list []Imported, now time.Time) (added int, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		for _, in := range list {
			known, err := sameAddress(ctx, tx, "memory", in.URL)
			if err != nil {
				return err
			}
			var it *Item
			if len(known) == 0 {
				if it, err = articleAt(ctx, tx, in.URL); err != nil {
					return err
				}
				if it != nil && it.Kept > 0 { // kept when its address was another
					known = []int64{it.Kept}
				}
			}
			switch {
			case len(known) > 0:
				if err := importAgain(ctx, tx, known[0], in, now); err != nil {
					return err
				}
				continue
			case it != nil:
				err = importArticle(ctx, tx, it, in, now)
			default:
				err = importNew(ctx, tx, in, now)
			}
			if err != nil {
				return err
			}
			added++
		}
		return nil
	})
	return added, err
}

// articleAt is the article the person may see whose page is at address; nil when there is none.
func articleAt(ctx context.Context, tx *sql.Tx, address string) (*Item, error) {
	ids, err := sameAddress(ctx, tx, "items", address)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		it, err := itemIn(ctx, tx, id)
		if errors.Is(err, ErrNotFound) { // of a source not followed any more
			continue
		}
		return it, err
	}
	return nil, nil
}

// ImportItem keeps an article made of something brought in, as Import does a link, and says whether it was not in the
// memory. read marks it read: it was made just now, and only to be kept.
func (s *Store) ImportItem(ctx context.Context, item int64, in Imported, read bool, now time.Time) (added bool, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		it, err := itemIn(ctx, tx, item)
		if err != nil {
			return err
		}
		if it.Kept > 0 {
			return importAgain(ctx, tx, it.Kept, in, now)
		}
		if read {
			if _, err := tx.ExecContext(ctx, "INSERT INTO item_states (item_id, read_at) VALUES (?, ?) ON CONFLICT DO NOTHING", item, now.Unix()); err != nil {
				return err
			}
		}
		added = true
		return importArticle(ctx, tx, it, in, now)
	})
	return added, err
}

// ImportLater puts an article off to read later since a day, unless the person did something with it already: what they
// read here, or took off the list, stays so. Its labels are for one that has none. fresh says that it was made just now, so
// that only a rule or a muted word can have touched it.
func (s *Store) ImportLater(ctx context.Context, item int64, labels []string, saved time.Time, fresh bool, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_states (item_id, later_at) VALUES (?, ?)
			ON CONFLICT DO UPDATE SET later_at = excluded.later_at, read_at = 0 WHERE ?`,
			item, Imported{SavedAt: saved}.savedBy(now).Unix(), fresh); err != nil {
			return err
		}
		var has bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM item_labels WHERE item_id = ? AND by_ai = 0)", item).Scan(&has); err != nil || (has && !fresh) {
			return err
		}
		for _, label := range labels {
			if _, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label, added_at) VALUES (?, ?, ?)
				ON CONFLICT DO UPDATE SET by_ai = 0`, item, label, now.Unix()); err != nil {
				return err
			}
			if err := ownLabel(ctx, tx, label, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// importArticle keeps an article for a link that leads to it, with what the person put on the link. The longer of the
// two texts stays. from_saved: what was saved elsewhere is not sent to OpenTodo.
func importArticle(ctx context.Context, tx *sql.Tx, it *Item, in Imported, now time.Time) error {
	category, err := CleanCategory(in.Category)
	if err != nil {
		return err
	}
	id, err := keep(ctx, tx, it, category, "", in.savedBy(now))
	if err != nil {
		return err
	}
	var safe, text string
	if err := tx.QueryRowContext(ctx, `UPDATE memory SET note = ?, imported_at = ?, from_saved = 1 WHERE id = ? RETURNING content, text`,
		addNote("", in.Note), now.Unix(), id).Scan(&safe, &text); err != nil {
		return err
	}
	if in.Better(safe, text) {
		if err := retextKept(ctx, tx, id, in.Content, in.plain()); err != nil {
			return err
		}
	}
	return placeQuotes(ctx, tx, id, in.Quotes, now)
}

// savedBy is the day a link was saved, or now when that is not known.
func (in Imported) savedBy(now time.Time) time.Time {
	if in.SavedAt.IsZero() || in.SavedAt.After(now) {
		return now
	}
	return in.SavedAt
}

func importNew(ctx context.Context, tx *sql.Tx, in Imported, now time.Time) error {
	category, err := CleanCategory(in.Category)
	if err != nil {
		return err
	}
	text, saved := in.plain(), in.savedBy(now)
	res, err := tx.ExecContext(ctx, `INSERT INTO memory (url, title, author, source, published, content, text, category, note,
		kept_at, imported_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, in.URL, in.Title, in.Author, in.Source,
		secondsOf(in.Published), in.Content, text, category, addNote("", in.Note), saved.Unix(), now.Unix())
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if text == "" {
		quotes, err := json.Marshal(in.Quotes)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO kept_waiting (memory_id, quotes) VALUES (?, ?)", id, string(quotes)); err != nil {
			return err
		}
		return reindexKept(ctx, tx, id)
	}
	return placeQuotes(ctx, tx, id, in.Quotes, now)
}

// importAgain gives something kept already what it lacks of the same link.
func importAgain(ctx context.Context, tx *sql.Tx, id int64, in Imported, now time.Time) error {
	if in.Text != "" {
		if err := fillKept(ctx, tx, id, in.Page, now); err != nil {
			return err
		}
	}
	if in.Said { // it may have come before Read kept the times
		var safe, text string
		if err := tx.QueryRowContext(ctx, "SELECT content, text FROM memory WHERE id = ?", id).Scan(&safe, &text); err != nil {
			return err
		}
		if in.timesFor(safe) && in.Better(safe, text) {
			if err := retextKept(ctx, tx, id, in.Content, in.plain()); err != nil {
				return err
			}
		}
	}
	var waits bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM kept_waiting WHERE memory_id = ?)", id).Scan(&waits); err != nil {
		return err
	}
	if len(in.Quotes) == 0 {
		return nil
	}
	if !waits {
		return placeQuotes(ctx, tx, id, in.Quotes, now)
	}
	quotes, err := waitingQuotes(ctx, tx, id)
	if err != nil {
		return err
	}
	for _, q := range in.Quotes {
		if !slices.ContainsFunc(quotes, func(o readlater.Quote) bool { return o.Text == q.Text }) {
			quotes = append(quotes, q)
		}
	}
	raw, err := json.Marshal(quotes)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE kept_waiting SET quotes = ? WHERE memory_id = ?", string(raw), id)
	return err
}

func secondsOf(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

// FillKept gives its text to a page kept as a link, and puts in it the highlights that waited for it. One that has a text
// stays as it is. Without a text to give, nothing changes.
func (s *Store) FillKept(ctx context.Context, id int64, p Page, now time.Time) error {
	if p.Text == "" {
		return nil
	}
	return s.inTx(ctx, func(tx *sql.Tx) error { return fillKept(ctx, tx, id, p, now) })
}

func fillKept(ctx context.Context, tx *sql.Tx, id int64, p Page, now time.Time) error {
	var address, title, text string
	var item int64
	var imported bool
	err := tx.QueryRowContext(ctx, "SELECT url, title, text, item_id, imported_at > 0 FROM memory WHERE id = ?", id).
		Scan(&address, &title, &text, &item, &imported)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // forgotten meanwhile
	} else if err != nil {
		return err
	}
	if text == "" && item == 0 {
		// What a person saved keeps the title they know it by.
		if !imported || title == AddressTitle(address) {
			title = p.Title
		}
		if _, err := tx.ExecContext(ctx, `UPDATE memory SET title = ?, author = coalesce(nullif(?, ''), author), source = ?,
			published = coalesce(nullif(?, 0), published) WHERE id = ?`, title, p.Author, p.Source, secondsOf(p.Published), id); err != nil {
			return err
		}
		if err := retextKept(ctx, tx, id, p.Content, p.plain()); err != nil {
			return err
		}
	}
	return stopWaiting(ctx, tx, id, now)
}

func waitingQuotes(ctx context.Context, tx *sql.Tx, id int64) ([]readlater.Quote, error) {
	var raw string
	var quotes []readlater.Quote
	err := tx.QueryRowContext(ctx, "SELECT quotes FROM kept_waiting WHERE memory_id = ?", id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return quotes, json.Unmarshal([]byte(raw), &quotes)
}

// stopWaiting ends the wait of a kept thing, with or without a text, and puts its highlights where they can go.
func stopWaiting(ctx context.Context, tx *sql.Tx, id int64, now time.Time) error {
	quotes, err := waitingQuotes(ctx, tx, id)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM kept_waiting WHERE memory_id = ?", id); err != nil {
		return err
	}
	return placeQuotes(ctx, tx, id, quotes, now)
}

// placeQuotes highlights quotes in the text of something kept. One whose words are not there, as when the page changed
// since, goes in the note, so that nothing a person marked is lost.
func placeQuotes(ctx context.Context, tx *sql.Tx, id int64, quotes []readlater.Quote, now time.Time) error {
	var text, note string
	if err := tx.QueryRowContext(ctx, "SELECT text, note FROM memory WHERE id = ?", id).Scan(&text, &note); err != nil {
		return err
	}
	var in finder
	for _, q := range quotes {
		quote, beside := strings.Join(strings.Fields(q.Text), " "), strings.TrimSpace(q.Note)
		if quote == "" {
			note = addNote(note, beside)
			continue
		}
		found := in.find(text, quote)
		if found == "" || len(found) > MaxQuote || len(beside) > MaxNote {
			note = addNote(note, strings.TrimSpace("“"+quote+"”\n"+beside))
			continue
		}
		at := q.At
		if at.IsZero() || at.After(now) {
			at = now
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO marks (memory_id, quote, at, note, created_at) SELECT ?1, ?2, ?3, ?4, ?5
			WHERE NOT EXISTS (SELECT 1 FROM marks WHERE memory_id = ?1 AND quote = ?2)`, id, found, nearest(text, found, 0), beside, at.Unix()); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE memory SET note = ? WHERE id = ?", note, id); err != nil {
		return err
	}
	return reindexKept(ctx, tx, id)
}

// addNote puts more under a note, once, as far as a note goes.
func addNote(note, more string) string {
	more = strings.TrimSpace(more)
	if more == "" || strings.Contains(note, more) {
		return note
	}
	all := strings.TrimSpace(note + "\n\n" + more)
	if len(all) <= MaxNote {
		return all
	}
	if note != "" {
		return note
	}
	for cut := MaxNote - len("…"); ; cut-- {
		if utf8.RuneStart(all[cut]) {
			return all[:cut] + "…"
		}
	}
}

// finder looks for quotes in one text. Apps differ in the spaces, marks and punctuation they copy, so a quote that is
// not there as it is written is looked for by its letters and digits.
type finder struct {
	letters string
	at      []int // of each byte of letters, where its character starts in the text
}

func (f *finder) find(text, quote string) string {
	if strings.Contains(text, quote) {
		return quote
	}
	if f.at == nil {
		f.letters, f.at = lettersOf(text)
	}
	q, _ := lettersOf(quote)
	if len(q) < 8 { // too little to tell a place by
		return ""
	}
	i := strings.Index(f.letters, q)
	if i < 0 {
		return ""
	}
	last := f.at[i+len(q)-1]
	_, size := utf8.DecodeRuneInString(text[last:])
	return text[f.at[i] : last+size]
}

func lettersOf(s string) (string, []int) {
	var b strings.Builder
	at := make([]int, 0, len(s))
	for i, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		was := b.Len()
		b.WriteRune(unicode.ToLower(r))
		for ; was < b.Len(); was++ {
			at = append(at, i)
		}
	}
	return b.String(), at
}

// NotKept counts the addresses that are not in the memory, each page once.
func (s *Store) NotKept(ctx context.Context, addresses []string) (int, error) {
	seen, n := map[string]bool{}, 0
	for _, a := range addresses {
		key := AddressKey(a)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		ids, err := sameAddress(ctx, s.rd, "memory", a)
		if err != nil {
			return 0, err
		}
		if len(ids) == 0 {
			n++
		}
	}
	return n, nil
}

// Waiting is something kept whose text is to be read from its page.
type Waiting struct {
	ID         int64
	URL, Title string
	// Has says that it got a text another way.
	Has bool
}

// WaitingKept lists what may be read at now, last saved first.
func (s *Store) WaitingKept(ctx context.Context, now time.Time, limit int) ([]Waiting, error) {
	var all []Waiting
	err := s.each(ctx, func(scan func(...any) error) error {
		var w Waiting
		err := scan(&w.ID, &w.URL, &w.Title, &w.Has)
		all = append(all, w)
		return err
	}, `SELECT m.id, m.url, m.title, m.text != '' OR m.item_id > 0 FROM kept_waiting w JOIN memory m ON m.id = w.memory_id
		WHERE w.try_at <= ? ORDER BY m.kept_at DESC, m.id DESC LIMIT ?`, now.Unix(), limit)
	return all, err
}

// CountWaiting is how many kept things wait for their text.
func (s *Store) CountWaiting(ctx context.Context) (n int, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT count(*) FROM kept_waiting").Scan(&n)
	return n, err
}

// KeptTried notes that a page gave no text. When that is settled, or it was the last try, the wait ends; otherwise it is
// tried an hour later, then four.
func (s *Store) KeptTried(ctx context.Context, id int64, settled bool, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var tries int
		err := tx.QueryRowContext(ctx, "UPDATE kept_waiting SET tries = tries + 1 WHERE memory_id = ? RETURNING tries", id).Scan(&tries)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		} else if err != nil {
			return err
		}
		if settled || tries >= ImportTries {
			return stopWaiting(ctx, tx, id, now)
		}
		_, err = tx.ExecContext(ctx, "UPDATE kept_waiting SET try_at = ? WHERE memory_id = ?",
			now.Add(time.Hour<<(2*(tries-1))).Unix(), id)
		return err
	})
}

// PutOffKept leaves some alone until a time: their site asked for fewer requests, or does not answer.
func (s *Store) PutOffKept(ctx context.Context, ids []int64, until time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx, "UPDATE kept_waiting SET try_at = ? WHERE memory_id = ?", until.Unix(), id); err != nil {
				return err
			}
		}
		return nil
	})
}
