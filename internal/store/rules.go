package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Rule says what happens to a person's new items: when one of Words is in Field of an item of SourceID (or of any
// source), mark it read, save it, or give it Label. Rules are plain and readable; the AI may propose them, a person
// keeps them.
type Rule struct {
	ID       string   `json:"id"`
	SourceID string   `json:"sourceId"`
	Field    string   `json:"field"`
	Words    []string `json:"words"`
	Action   string   `json:"action"`
	Label    string   `json:"label,omitempty"`
	Hits     int      `json:"hits"`
}

// ErrRule says that a rule is not complete.
var ErrRule = errors.New("rule")

// Check cleans a rule and says whether it can be kept.
func (r *Rule) Check() error {
	var words []string
	for _, w := range r.Words {
		if w = strings.TrimSpace(w); w != "" && len(w) <= 100 {
			words = append(words, w)
		}
	}
	r.Words, r.Label = words, strings.TrimSpace(r.Label)
	if r.Action == "save" { // what "keep" was called up to 0.3
		r.Action = "keep"
	}
	switch {
	case len(words) == 0 || len(words) > 20:
		return ErrRule
	case r.Field != "title" && r.Field != "text" && r.Field != "author" && r.Field != "any":
		return ErrRule
	case r.Action != "read" && r.Action != "keep" && r.Action != "label":
		return ErrRule
	case r.Action == "label" && (r.Label == "" || len(r.Label) > 40):
		return ErrRule
	case r.Action != "label":
		r.Label = ""
	}
	return nil
}

// fold is text without case or accents, so that "Café" matches "cafe".
func fold(s string) string { return words.Fold(s) }

// Matches says whether the rule applies to an item.
func (r *Rule) Matches(sourceID, title, text, author string) bool {
	if r.SourceID != "" && r.SourceID != sourceID {
		return false
	}
	var hay string
	switch r.Field {
	case "title":
		hay = title
	case "text":
		hay = text
	case "author":
		hay = author
	default:
		hay = title + "\n" + author + "\n" + text
	}
	hay = fold(hay)
	for _, w := range r.Words {
		if strings.Contains(hay, fold(w)) {
			return true
		}
	}
	return false
}

func scanRule(row interface{ Scan(...any) error }) (*Rule, error) {
	var r Rule
	var words string
	if err := row.Scan(&r.ID, &r.SourceID, &r.Field, &words, &r.Action, &r.Label, &r.Hits); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := json.Unmarshal([]byte(words), &r.Words); err != nil {
		return nil, err
	}
	return &r, nil
}

// Rules lists a person's rules, oldest first.
func (s *Store) Rules(ctx context.Context) ([]Rule, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, source_id, field, words, action, label, hits FROM rules ORDER BY created_at, rowid")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Rule
	for rows.Next() {
		r, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *r)
	}
	return all, rows.Err()
}

// AddRule keeps a new rule and applies it to the person's unread items, so that it shows what it does at once. It
// returns how many items it changed.
func (s *Store) AddRule(ctx context.Context, r *Rule, now time.Time) (int, error) {
	if err := s.checkRule(ctx, r); err != nil {
		return 0, err
	}
	r.ID = NewID()
	words, _ := json.Marshal(r.Words)
	n := 0
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO rules (id, source_id, field, words, action, label, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			r.ID, r.SourceID, r.Field, string(words), r.Action, r.Label, now.Unix()); err != nil {
			return err
		}
		if err := ownLabel(ctx, tx, r.Label, now); err != nil {
			return err
		}
		var err error
		n, err = applyToUnread(ctx, tx, r, now)
		return err
	})
	r.Hits = n
	return n, err
}

// ChangeRule keeps a rule's new words, field, source and action, and applies it to the person's unread items. What
// it did before stays. It returns how many items it changed now.
func (s *Store) ChangeRule(ctx context.Context, r *Rule, now time.Time) (int, error) {
	if err := s.checkRule(ctx, r); err != nil {
		return 0, err
	}
	words, _ := json.Marshal(r.Words)
	n := 0
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE rules SET source_id = ?, field = ?, words = ?, action = ?, label = ? WHERE id = ?",
			r.SourceID, r.Field, string(words), r.Action, r.Label, r.ID)
		if err := affected(res, err); err != nil {
			return err
		}
		if err := ownLabel(ctx, tx, r.Label, now); err != nil {
			return err
		}
		n, err = applyToUnread(ctx, tx, r, now)
		if err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, "SELECT hits FROM rules WHERE id = ?", r.ID).Scan(&r.Hits)
	})
	return n, err
}

func (s *Store) checkRule(ctx context.Context, r *Rule) error {
	if err := r.Check(); err != nil {
		return err
	}
	if r.SourceID != "" {
		if ok, err := s.Follows(ctx, r.SourceID); err != nil || !ok {
			return errors.Join(ErrNotFound, err)
		}
	}
	return nil
}

// applyToUnread applies a kept rule to the person's unread items, counts them among its hits, and says how many.
func applyToUnread(ctx context.Context, tx *sql.Tx, r *Rule, now time.Time) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT i.id, i.source_id, i.title, i.summary, i.author FROM items i
		JOIN subscriptions sub ON sub.source_id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		WHERE coalesce(st.read_at, 0) = 0`)
	if err != nil {
		return 0, err
	}
	var hits []int64
	for rows.Next() {
		var id int64
		var src, title, text, author string
		if err := rows.Scan(&id, &src, &title, &text, &author); err != nil {
			_ = rows.Close()
			return 0, err
		}
		if r.Matches(src, title, text, author) {
			hits = append(hits, id)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	for _, id := range hits {
		if err := applyRule(ctx, tx, r, id, now); err != nil {
			return 0, err
		}
	}
	_, err = tx.ExecContext(ctx, "UPDATE rules SET hits = hits + ? WHERE id = ?", len(hits), r.ID)
	return len(hits), err
}

// PreviewRule says what a rule would match among the articles of the person's sources fetched since then, read or not:
// how many, and the newest few. Nothing is kept.
func (s *Store) PreviewRule(ctx context.Context, r *Rule, since time.Time, most int) (int, []Item, error) {
	if err := s.checkRule(ctx, r); err != nil {
		return 0, nil, err
	}
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, i.source_id, coalesce(nullif(sub.title, ''), s.title, ''), i.title, i.summary, i.author, i.published
		FROM items i JOIN sources s ON s.id = i.source_id JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE i.fetched_at >= ? ORDER BY i.published DESC, i.id DESC`, since.Unix())
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = rows.Close() }()
	n := 0
	var sample []Item
	for rows.Next() {
		var it Item
		var published int64
		if err := rows.Scan(&it.ID, &it.SourceID, &it.SourceName, &it.Title, &it.Summary, &it.Author, &published); err != nil {
			return 0, nil, err
		}
		if !r.Matches(it.SourceID, it.Title, it.Summary, it.Author) {
			continue
		}
		n++
		if len(sample) < most {
			it.Published = time.Unix(published, 0)
			sample = append(sample, it)
		}
	}
	return n, sample, rows.Err()
}

// DeleteRule removes a rule. What it did stays: a person can undo each item.
func (s *Store) DeleteRule(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM rules WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func applyRule(ctx context.Context, tx *sql.Tx, r *Rule, itemID int64, now time.Time) error {
	var err error
	switch r.Action {
	case "read":
		_, err = tx.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at) VALUES (?, ?)
			ON CONFLICT DO UPDATE SET read_at = CASE WHEN read_at = 0 THEN excluded.read_at ELSE read_at END`, itemID, now.Unix())
	case "keep":
		var it *Item
		if it, err = scanItem(tx.QueryRowContext(ctx, "SELECT "+itemColumns+" FROM items i "+itemJoins+" WHERE i.id = ?", itemID)); err == nil {
			_, err = keep(ctx, tx, it, "", "", now)
		}
	case "label":
		_, err = tx.ExecContext(ctx, "INSERT INTO item_labels (item_id, label, rule_id, added_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
			itemID, r.Label, r.ID, now.Unix())
	}
	return err
}

// applyRules runs the rules on the new items of a source, inside the fetch's transaction. A source no longer followed
// has none.
func applyRules(ctx context.Context, tx *sql.Tx, sourceID string, items []storedItem, now time.Time) error {
	if len(items) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, source_id, field, words, action, label, hits FROM rules
		WHERE source_id IN ('', ?) AND EXISTS (SELECT 1 FROM subscriptions WHERE source_id = ?)`, sourceID, sourceID)
	if err != nil {
		return err
	}
	var rules []*Rule
	for rows.Next() {
		r, err := scanRule(rows)
		if err != nil {
			_ = rows.Close()
			return err
		}
		rules = append(rules, r)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, r := range rules {
		hits := 0
		for _, it := range items {
			if r.Matches(sourceID, it.Title, it.Text, it.Author) {
				if err := applyRule(ctx, tx, r, it.id, now); err != nil {
					return err
				}
				hits++
			}
		}
		if hits > 0 {
			if _, err := tx.ExecContext(ctx, "UPDATE rules SET hits = hits + ? WHERE id = ?", hits, r.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// Suggestion is a rule proposed from what a person does: items of a source with a word in the title that they mark
// read without opening them.
type Suggestion struct {
	Key        string `json:"key"`
	SourceID   string `json:"sourceId"`
	SourceName string `json:"source"`
	Word       string `json:"word"`
	Skipped    int    `json:"skipped"`
	place      int
}

// SuggestAfter is how many items with the same word, skipped and never opened, make a suggestion.
const SuggestAfter = 5

// stopwords say nothing about what a text is about.
var stopwords = words.Stop

// Suggestions looks at the last 30 days of a person's reading.
func (s *Store) Suggestions(ctx context.Context, now time.Time) ([]Suggestion, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, i.source_id, coalesce(nullif(sub.title, ''), so.title), i.title, st.opened_at > 0
		FROM item_states st JOIN items i ON i.id = st.item_id JOIN sources so ON so.id = i.source_id
		JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE st.read_at > ? `, now.Add(-30*24*time.Hour).Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	type key struct{ source, word string }
	skipped, opened := map[key]int{}, map[key]int{}
	// Words that always come together, such as the words of a fixed headline, make one suggestion: the word that comes
	// first in the titles, which is usually the one that names what they are ("Sponsor: …").
	items, place := map[key][]int64{}, map[key]int{}
	names := map[string]string{}
	for rows.Next() {
		var id int64
		var src, name, title string
		var wasOpened bool
		if err := rows.Scan(&id, &src, &name, &title, &wasOpened); err != nil {
			return nil, err
		}
		names[src] = name
		seen := map[string]bool{}
		for at, w := range strings.FieldsFunc(fold(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
			if len([]rune(w)) < 4 || stopwords[w] || seen[w] {
				continue
			}
			seen[w] = true
			k := key{src, w}
			if wasOpened {
				opened[k]++
			} else {
				skipped[k]++
				items[k] = append(items[k], id)
				place[k] += at
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	known := map[string]bool{}
	drows, err := s.rd.QueryContext(ctx, "SELECT key FROM dismissed")
	if err != nil {
		return nil, err
	}
	for drows.Next() {
		var k string
		if err := drows.Scan(&k); err != nil {
			_ = drows.Close()
			return nil, err
		}
		known[k] = true
	}
	_ = drows.Close()
	rules, err := s.Rules(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		for _, w := range r.Words {
			known[r.SourceID+"|"+fold(w)] = true
		}
	}
	var out []Suggestion
	best := map[string]int{} // same source and same items: the index in out of the word that comes first
	groupOf := func(k key) string {
		ids := items[k]
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		return fmt.Sprint(k.source, ids)
	}
	// A group with a word that is already a rule, or was declined, is answered: its other words are not proposed.
	answered := map[string]bool{}
	for k, n := range skipped {
		if n >= SuggestAfter && known[k.source+"|"+k.word] {
			answered[groupOf(k)] = true
		}
	}
	for k, n := range skipped {
		id := k.source + "|" + k.word
		if n < SuggestAfter || opened[k] > 0 || known[id] {
			continue
		}
		group := groupOf(k)
		if answered[group] {
			continue
		}
		g := Suggestion{Key: id, SourceID: k.source, SourceName: names[k.source], Word: k.word, Skipped: n, place: place[k]}
		if at, ok := best[group]; !ok {
			best[group] = len(out)
			out = append(out, g)
		} else if o := out[at]; g.place < o.place || g.place == o.place && g.Word < o.Word {
			out[at] = g
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Skipped != out[j].Skipped {
			return out[i].Skipped > out[j].Skipped
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > 3 {
		out = out[:3]
	}
	return out, nil
}

// Dismiss remembers that a person does not want a suggestion.
func (s *Store) Dismiss(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO dismissed (key) VALUES (?) ON CONFLICT DO NOTHING", key)
	return err
}

// Labels lists a person's labels with how many unread items each has. One that is shared is listed when it is empty
// too, so that it can always be found and ended.
func (s *Store) Labels(ctx context.Context) ([]LabelCount, error) {
	// #nosec G202 -- temporary is fixed SQL with a fixed column name
	rows, err := s.rd.QueryContext(ctx, `SELECT l.label, count(l.item_id) FILTER (WHERE coalesce(st.read_at, 0) = 0), `+temporary("l.label")+`,
		EXISTS (SELECT 1 FROM shared_labels sh WHERE sh.label = l.label)
		FROM (SELECT label, item_id FROM item_labels UNION ALL SELECT label, NULL FROM shared_labels) l
		LEFT JOIN item_states st ON st.item_id = l.item_id GROUP BY l.label ORDER BY l.label COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []LabelCount
	for rows.Next() {
		var l LabelCount
		if err := rows.Scan(&l.Label, &l.Unread, &l.Temporary, &l.Shared); err != nil {
			return nil, err
		}
		all = append(all, l)
	}
	return all, rows.Err()
}

// LabelCount is a label and its unread items.
type LabelCount struct {
	Label  string `json:"label"`
	Unread int    `json:"unread"`
	// Temporary says that the AI made it, and the person has not made it theirs yet.
	Temporary bool `json:"temporary,omitempty"`
	// Shared says that whoever has its address reads it as a feed.
	Shared bool `json:"shared,omitempty"`
}

// SetLabel puts an item in a collection for the person, or takes it out. A collection they use themselves is theirs,
// whoever made it.
func (s *Store) SetLabel(ctx context.Context, itemID int64, label string, on bool, now time.Time) error {
	if _, err := s.Item(ctx, itemID); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if !on {
			if _, err := tx.ExecContext(ctx, "DELETE FROM item_labels WHERE item_id = ? AND label = ?", itemID, label); err != nil {
				return err
			}
			return refuseEmptied(ctx, tx, now)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label, added_at) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET by_ai = 0`, itemID, label, now.Unix()); err != nil {
			return err
		}
		return ownLabel(ctx, tx, label, now)
	})
}
