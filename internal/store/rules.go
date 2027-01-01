package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Rule says what happens to a person's new items: one that meets every condition of When gets every action of Then.
// Rules are plain and readable; the AI may propose them, a person keeps them.
//
// The fields after Hits are the short form, all there was up to 0.6: one of Words, and none of Except, in Field of an
// item of SourceID (or of any source), then one Action. Who writes it gets the same rule as with When and Then, and a
// rule that fits it is said in both ways.
type Rule struct {
	ID     string      `json:"id"`
	When   []Condition `json:"when"`
	Then   []Action    `json:"then"`
	Paused bool        `json:"paused"`
	Hits   int         `json:"hits"`
	// Waiting is how many articles the AI has still to read for it, or Read to look at the page of.
	Waiting int `json:"waiting,omitempty"`

	SourceID string   `json:"sourceId"`
	Field    string   `json:"field"`
	Words    []string `json:"words"`
	Except   []string `json:"except"`
	Action   string   `json:"action"`
	Label    string   `json:"label,omitempty"`
}

// Condition is met by an item that has one of Values in Field, or, with Not, none of them. In title, text, author and
// any they are words: a word is found inside longer ones too; in quotes, only as it is written. In source they are ids,
// in folder names, and in kind article, podcast or newsletter. The fields longer and shorter compare Minutes with how
// long the item takes to read or to listen to; one whose length is not known meets neither. In about, the one value is what
// the item is about in the person's own words, and the AI says whether it is (OpenSpec change rules-in-your-words). The field
// paid has no values: it is met by an item that its own site says is for those who pay, with Not by one that it does not say
// so of, and neither way when its page does not open (OpenSpec change paid-articles).
type Condition struct {
	Field   string   `json:"field"`
	Not     bool     `json:"not,omitempty"`
	Values  []string `json:"values,omitempty"`
	Minutes int      `json:"minutes,omitempty"`
}

// Action is what a rule does: Do is read, keep, label (put in the collection Label) or later (put off Until tomorrow,
// weekend, or someday).
type Action struct {
	Do    string `json:"do"`
	Label string `json:"label,omitempty"`
	Until string `json:"until,omitempty"`
}

// ErrRule says that a rule is not complete, ErrShortRule that a change in the short form would lose conditions or
// actions that the short form cannot say.
var (
	ErrRule      = errors.New("rule")
	ErrShortRule = errors.New("the rule says more than the short form")
)

// Limits of one rule.
const (
	maxConditions = 12
	maxActions    = 8
	maxValues     = 20
	maxAbout      = 200 // characters of what an article is about
)

// Asks says whether the rule needs the AI: it has a condition on what an article is about.
func (r *Rule) Asks() bool {
	return slices.ContainsFunc(r.When, func(c Condition) bool { return c.Field == "about" })
}

// short says whether the rule is written in the short form.
func (r *Rule) short() bool { return len(r.When) == 0 && len(r.Then) == 0 }

// Check cleans a rule and says whether it can be kept. After it the rule is in When and Then and, when it fits, in the
// short form too.
func (r *Rule) Check() error {
	if r.short() {
		r.expand()
	}
	if len(r.When) == 0 || len(r.When) > maxConditions || len(r.Then) == 0 || len(r.Then) > maxActions {
		return ErrRule
	}
	positive := false
	for i := range r.When {
		if err := r.When[i].check(); err != nil {
			return err
		}
		positive = positive || !r.When[i].Not
	}
	if !positive { // it would take nearly everything
		return ErrRule
	}
	done := map[string]bool{}
	for i := range r.Then {
		if err := r.Then[i].check(); err != nil {
			return err
		}
		what := r.Then[i].Do + "\n" + fold(r.Then[i].Label)
		if done[what] {
			return ErrRule
		}
		done[what] = true
	}
	if done["read\n"] && done["later\n"] { // what is read is not among what waits
		return ErrRule
	}
	r.shorten()
	return nil
}

func (c *Condition) check() error {
	switch c.Field {
	case "title", "text", "author", "any":
		c.Values = cleanWords(c.Values)
	case "source", "folder", "kind":
		values := []string{}
		for _, v := range c.Values {
			if v = strings.TrimSpace(v); v != "" && len(v) <= 200 && !slices.Contains(values, v) {
				values = append(values, v)
			}
		}
		c.Values = values
		if c.Field == "kind" && slices.ContainsFunc(values, func(v string) bool { return v != "article" && v != "podcast" && v != "newsletter" }) {
			return ErrRule
		}
	case "about":
		about := strings.Join(strings.Fields(strings.Join(c.Values, " ")), " ")
		if len(c.Values) != 1 || about == "" || utf8.RuneCountInString(about) > maxAbout {
			return ErrRule
		}
		c.Values = []string{about}
	case "longer", "shorter":
		if c.Not || c.Minutes < 1 || c.Minutes > 24*60 {
			return ErrRule
		}
		c.Values = nil
		return nil
	case "paid":
		c.Values, c.Minutes = nil, 0
		return nil
	default:
		return ErrRule
	}
	c.Minutes = 0
	if len(c.Values) == 0 || len(c.Values) > maxValues {
		return ErrRule
	}
	return nil
}

func (a *Action) check() error {
	a.Label = strings.TrimSpace(a.Label)
	switch a.Do {
	case "save": // what "keep" was called up to 0.3
		a.Do = "keep"
	case "read", "keep", "queue":
	case "label":
		if a.Label == "" || utf8.RuneCountInString(a.Label) > 40 {
			return ErrRule
		}
	case "later":
		if a.Until == "" {
			a.Until = "someday"
		}
		if a.Until != "someday" && a.Until != "tomorrow" && a.Until != "weekend" {
			return ErrRule
		}
	default:
		return ErrRule
	}
	if a.Do != "label" {
		a.Label = ""
	}
	if a.Do != "later" {
		a.Until = ""
	}
	return nil
}

// expand writes the short form as conditions and an action.
func (r *Rule) expand() {
	r.When = []Condition{{Field: r.Field, Values: r.Words}}
	switch r.Field {
	case "title", "text", "author", "any":
	default: // the short form looks for words only
		r.When[0].Field = ""
	}
	if except := cleanWords(r.Except); len(except) > 0 {
		r.When = append(r.When, Condition{Field: r.Field, Not: true, Values: except})
	}
	if r.SourceID != "" {
		r.When = append(r.When, Condition{Field: "source", Values: []string{r.SourceID}})
	}
	if r.Action == "later" || r.Action == "queue" {
		r.Action = ""
	}
	r.Then = []Action{{Do: r.Action, Label: r.Label}}
}

// shorten fills the short form, or empties it when the rule says more.
func (r *Rule) shorten() {
	r.SourceID, r.Field, r.Words, r.Except, r.Action, r.Label = "", "", []string{}, []string{}, "", ""
	if len(r.Then) != 1 || r.Then[0].Do == "later" || r.Then[0].Do == "queue" {
		return
	}
	var field, source string
	var words, except []string
	for _, c := range r.When {
		switch {
		case c.Field == "source" && !c.Not && len(c.Values) == 1 && source == "":
			source = c.Values[0]
		case c.Field != "title" && c.Field != "text" && c.Field != "author" && c.Field != "any", field != "" && field != c.Field:
			return
		case c.Not && except == nil:
			field, except = c.Field, c.Values
		case !c.Not && words == nil:
			field, words = c.Field, c.Values
		default:
			return
		}
	}
	if words == nil {
		return
	}
	if except == nil {
		except = []string{}
	}
	r.SourceID, r.Field, r.Words, r.Except, r.Action, r.Label = source, field, words, except, r.Then[0].Do, r.Then[0].Label
}

// cleanWords drops the words of a rule that are empty or too long, and makes the quotes a phone types straight ones.
func cleanWords(list []string) []string {
	out := []string{}
	for _, w := range list {
		if w = strings.TrimSpace(w); strings.Trim(w, `"“”„«» `) == "" || len(w) > 100 {
			continue
		}
		if in, ok := cutQuotes(w, "“„«", "”“»"); ok {
			w = `"` + in + `"`
		}
		out = append(out, w)
	}
	return out
}

// cutQuotes is what is between one of the marks that open and one of those that close.
func cutQuotes(w, open, shut string) (string, bool) {
	r := []rune(w)
	if len(r) < 3 || !strings.ContainsRune(open, r[0]) || !strings.ContainsRune(shut, r[len(r)-1]) {
		return w, false
	}
	return string(r[1 : len(r)-1]), true
}

// fold is text without case or accents, so that "Café" matches "cafe".
func fold(s string) string { return words.Fold(s) }

// Arrival is what a rule looks at in an item.
type Arrival struct {
	SourceID, Folder    string
	Title, Text, Author string
	Kind                string // article, podcast or newsletter
	Minutes             int    // to read or to listen to; 0 is not known
	Access              string // who may read it, as its page says; empty is not looked at yet
}

// Matches says whether the rule applies to an item, as far as can be said without the AI and without its page: a rule that
// Asks applies only to those of them that the AI takes too, and one that Looks only when the page, not looked at yet, says so.
func (r *Rule) Matches(it *Arrival) bool {
	return !slices.ContainsFunc(r.When, func(c Condition) bool { return !c.met(it) })
}

func (c *Condition) met(it *Arrival) bool {
	one := func(v string) bool { return slices.Contains(c.Values, v) }
	switch c.Field {
	case "about":
		return true
	case "source":
		return one(it.SourceID) != c.Not
	case "folder":
		return one(it.Folder) != c.Not
	case "kind":
		return one(it.Kind) != c.Not
	case "paid":
		return it.Access == "" || it.Access != AccessShut && (it.Access == content.AccessPaid) != c.Not
	case "longer":
		return it.Minutes > c.Minutes
	case "shorter":
		return it.Minutes > 0 && it.Minutes < c.Minutes
	}
	var hay string
	switch c.Field {
	case "title":
		hay = it.Title
	case "text":
		hay = it.Text
	case "author":
		hay = it.Author
	default:
		hay = it.Title + "\n" + it.Author + "\n" + it.Text
	}
	hay = fold(hay)
	return slices.ContainsFunc(c.Values, func(w string) bool {
		if exact, ok := cutQuotes(w, `"`, `"`); ok {
			return words.Written(hay, exact)
		}
		return strings.Contains(hay, fold(w))
	}) != c.Not
}

// kindOf is the kind of an item of the source with this address.
func kindOf(sourceURL string, audio bool) string {
	switch {
	case audio:
		return "podcast"
	case strings.HasPrefix(sourceURL, MailSourceURL("")):
		return "newsletter"
	}
	return "article"
}

// lengthOf is how many minutes an item takes: the length of an episode, or the reading time of a text. A text shorter
// than a minute is often only the start that a feed gives, so its length is not known.
func lengthOf(audio bool, seconds, size int) int {
	if audio {
		return (seconds + 59) / 60
	}
	return ReadingMinutes(size)
}

// arrivalColumns are what scanArrival reads, of items i with their source s, subscription sub and page p. The length of
// the text is slow to read, so it is read only for a rule that looks at it.
func (r *Rule) arrivalColumns() string {
	size := "0"
	if slices.ContainsFunc(r.When, func(c Condition) bool { return c.Field == "longer" || c.Field == "shorter" }) {
		size = readingSize(itemContent)
	}
	return `i.id, i.source_id, ` + sourceName + `, sub.folder, s.url, i.title, i.summary, i.author,
	i.published, i.enclosure_url, i.enclosure_type, i.enclosure_seconds, ` + size + `, coalesce(p.access, '')`
}

func scanArrival(rows *sql.Rows, more ...any) (it Item, sub Arrival, err error) {
	var address, access string
	var published int64
	err = rows.Scan(append([]any{&it.ID, &it.SourceID, &it.SourceName, &sub.Folder, &address, &it.Title, &it.Summary, &it.Author,
		&published, &it.EnclosureURL, &it.EnclosureType, &it.Seconds, &it.Size, &access}, more...)...)
	it.Published, it.Paid = time.Unix(published, 0), access == content.AccessPaid
	audio := it.HasAudio()
	sub.SourceID, sub.Title, sub.Text, sub.Author = it.SourceID, it.Title, it.Summary, it.Author
	sub.Kind, sub.Minutes, sub.Access = kindOf(address, audio), lengthOf(audio, it.Seconds, it.Size), foundAccess(access)
	return it, sub, err
}

// ruleColumns are what scanRule reads.
const ruleColumns = "id, conditions, actions, paused, hits, (SELECT count(*) FROM rule_waiting w WHERE w.rule_id = rules.id)"

func scanRule(row interface{ Scan(...any) error }) (*Rule, error) {
	var r Rule
	var when, then string
	if err := row.Scan(&r.ID, &when, &then, &r.Paused, &r.Hits, &r.Waiting); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := errors.Join(json.Unmarshal([]byte(when), &r.When), json.Unmarshal([]byte(then), &r.Then)); err != nil {
		return nil, err
	}
	r.shorten()
	return &r, nil
}

// Rules lists a person's rules, oldest first.
func (s *Store) Rules(ctx context.Context) ([]Rule, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+ruleColumns+" FROM rules ORDER BY created_at, rowid")
	if err != nil {
		return nil, err
	}
	return allRules(rows)
}

func allRules(rows *sql.Rows) ([]Rule, error) {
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

// AddRule keeps a new rule and, unless it is paused, applies it to the person's unread items, so that it shows what it
// does at once. It returns how many items it changed.
func (s *Store) AddRule(ctx context.Context, r *Rule, now time.Time) (int, error) {
	if err := s.checkRule(ctx, r); err != nil {
		return 0, err
	}
	r.ID = NewID()
	n := 0
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO rules (id, conditions, actions, paused, created_at) VALUES (?, ?, ?, ?, ?)",
			r.ID, asJSON(r.When), asJSON(r.Then), r.Paused, now.Unix()); err != nil {
			return err
		}
		var err error
		n, err = settleRule(ctx, tx, r, now)
		return err
	})
	r.Hits = n
	return n, err
}

// ChangeRule keeps a rule's new conditions and actions, and applies it to the person's unread items unless it is
// paused. What it did before stays. In the short form, without Except (nil), the words left out stay: who does not know
// of them does not make a rule take more. A nil paused keeps that as it is; a change that names only paused changes
// nothing else and acts on what arrives from then on. It returns how many items it changed now.
func (s *Store) ChangeRule(ctx context.Context, r *Rule, paused *bool, now time.Time) (int, error) {
	old, err := scanRule(s.rd.QueryRowContext(ctx, "SELECT "+ruleColumns+" FROM rules WHERE id = ?", r.ID))
	if err != nil {
		return 0, err
	}
	r.Paused = old.Paused
	if paused != nil {
		r.Paused = *paused
	}
	if r.short() {
		if paused != nil && r.Field == "" && len(r.Words) == 0 && r.Action == "" {
			old.Paused = r.Paused
			*r = *old
			return 0, s.inTx(ctx, func(tx *sql.Tx) error {
				if _, err := tx.ExecContext(ctx, "UPDATE rules SET paused = ? WHERE id = ?", r.Paused, r.ID); err != nil || !r.Paused {
					return err
				}
				r.Waiting = 0
				_, err := tx.ExecContext(ctx, "DELETE FROM rule_waiting WHERE rule_id = ?", r.ID)
				return err
			})
		}
		if len(old.Words) == 0 {
			return 0, ErrShortRule
		}
		if r.Except == nil {
			r.Except = old.Except
		}
	}
	if err := s.checkRule(ctx, r); err != nil {
		return 0, err
	}
	n := 0
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE rules SET conditions = ?, actions = ?, paused = ? WHERE id = ?",
			asJSON(r.When), asJSON(r.Then), r.Paused, r.ID)
		if err := affected(res, err); err != nil {
			return err
		}
		if n, err = settleRule(ctx, tx, r, now); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, "SELECT hits FROM rules WHERE id = ?", r.ID).Scan(&r.Hits)
	})
	return n, err
}

func asJSON(list any) string {
	raw, _ := json.Marshal(list)
	return string(raw)
}

func (s *Store) checkRule(ctx context.Context, r *Rule) error {
	if err := r.Check(); err != nil {
		return err
	}
	for _, c := range r.When {
		if c.Field != "source" {
			continue
		}
		for _, id := range c.Values {
			if ok, err := s.Follows(ctx, id); err != nil || !ok {
				return errors.Join(ErrNotFound, err)
			}
		}
	}
	return nil
}

// settleRule makes the collections of a rule just kept the person's own and, unless it is paused, applies it to what
// is unread. What is unread and could match waits for the AI with a rule that Asks, or for its page with one that Looks.
func settleRule(ctx context.Context, tx *sql.Tx, r *Rule, now time.Time) (int, error) {
	for _, a := range r.Then {
		if a.Do == "label" {
			if err := ownLabel(ctx, tx, a.Label, now); err != nil {
				return 0, err
			}
		}
	}
	r.Waiting = 0
	if _, err := tx.ExecContext(ctx, "DELETE FROM rule_waiting WHERE rule_id = ?", r.ID); err != nil || r.Paused {
		return 0, err
	}
	return applyToUnread(ctx, tx, r, now)
}

// applyToUnread applies a kept rule to the person's unread items, counts them among its hits, and says how many.
func applyToUnread(ctx context.Context, tx *sql.Tx, r *Rule, now time.Time) (int, error) {
	// #nosec G202 -- the columns and joins are fixed SQL
	rows, err := tx.QueryContext(ctx, "SELECT "+r.arrivalColumns()+` FROM items i JOIN sources s ON s.id = i.source_id
		JOIN subscriptions sub ON sub.source_id = i.source_id `+itemPage+`
		LEFT JOIN item_states st ON st.item_id = i.id
		WHERE coalesce(st.read_at, 0) = 0`)
	if err != nil {
		return 0, err
	}
	var hits, wait []int64
	waits := map[int64]bool{}
	for rows.Next() {
		it, sub, err := scanArrival(rows)
		if err != nil {
			_ = rows.Close()
			return 0, err
		}
		if r.Matches(&sub) {
			hits = append(hits, it.ID)
			waits[it.ID] = r.waits(sub.Access)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	if hits, err = r.spare(ctx, tx, hits); err != nil {
		return 0, err
	}
	for _, id := range hits {
		if waits[id] {
			wait = append(wait, id)
		}
	}
	hits = slices.DeleteFunc(hits, func(id int64) bool { return waits[id] })
	if r.Waiting, err = askLater(ctx, tx, r.ID, wait, now); err != nil {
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

// spare leaves out the items whose whole text has a word the rule leaves out: what is stored beside an item is only the
// start of it, and a rule that says "but not these" must not act because the word comes later.
func (r *Rule) spare(ctx context.Context, db interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, ids []int64) ([]int64, error) {
	var except Rule
	for _, c := range r.When {
		if c.Not && (c.Field == "text" || c.Field == "any") {
			except.When = append(except.When, c)
		}
	}
	if len(except.When) == 0 {
		return ids, nil
	}
	var left []int64
	for _, id := range ids {
		var whole Arrival
		var html string
		err := db.QueryRowContext(ctx, "SELECT i.title, i.author, "+itemContent+" FROM items i "+itemPage+" WHERE i.id = ?", id).Scan(&whole.Title, &whole.Author, &html)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		} else if err != nil {
			return nil, err
		}
		whole.Text = content.Text(html, content.MaxText)
		if except.Matches(&whole) {
			left = append(left, id)
		}
	}
	return left, nil
}

// RulePreview is what a rule would match among the articles fetched since a day, read or not.
type RulePreview struct {
	// Matches is how many, of Total; Unread how many of them it would act on at once.
	Matches, Total, Unread int
	// Unseen are those that meet the rest of a rule that Looks and whose page nobody looked at, the newest first. They are not
	// among the matches.
	Unseen []int64
	// PerDay counts the matches by the day they were published, the last one ending now.
	PerDay []int
	// Sample is the newest few.
	Sample []Item
}

// PreviewRule says what a rule would match among the articles of the person's sources fetched in the last days, read or
// not. Nothing is kept.
func (s *Store) PreviewRule(ctx context.Context, r *Rule, now time.Time, days, most int) (*RulePreview, error) {
	if err := s.checkRule(ctx, r); err != nil {
		return nil, err
	}
	// #nosec G202 -- the columns and joins are fixed SQL
	rows, err := s.rd.QueryContext(ctx, "SELECT "+r.arrivalColumns()+`, coalesce(st.read_at, 0) = 0
		FROM items i JOIN sources s ON s.id = i.source_id JOIN subscriptions sub ON sub.source_id = i.source_id `+itemPage+`
		LEFT JOIN item_states st ON st.item_id = i.id
		WHERE i.fetched_at >= ? AND i.archive = 0 ORDER BY i.published DESC, i.id DESC`, now.AddDate(0, 0, -days).Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	seen := &RulePreview{PerDay: make([]int, days)}
	found := map[int64]Item{}
	unread, unseen := map[int64]bool{}, map[int64]bool{}
	var ids []int64
	for rows.Next() {
		var waits bool
		it, sub, err := scanArrival(rows, &waits)
		if err != nil {
			return nil, err
		}
		seen.Total++
		if r.Matches(&sub) {
			found[it.ID], unread[it.ID], ids = it, waits, append(ids, it.ID)
			unseen[it.ID] = r.Looks() && sub.Access == ""
		}
	}
	// Closed first: spare needs a connection too, and there are few.
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	if ids, err = r.spare(ctx, s.rd, ids); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if unseen[id] {
			seen.Unseen = append(seen.Unseen, id)
		}
	}
	ids = slices.DeleteFunc(ids, func(id int64) bool { return unseen[id] })
	seen.Matches = len(ids)
	for i, id := range ids {
		it := found[id]
		if i < most {
			seen.Sample = append(seen.Sample, it)
		}
		if unread[id] {
			seen.Unread++
		}
		if ago := int(now.Sub(it.Published) / (24 * time.Hour)); ago >= 0 && ago < days {
			seen.PerDay[days-1-ago]++
		}
	}
	return seen, nil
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
	for _, a := range r.Then {
		var err error
		switch a.Do {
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
				itemID, a.Label, r.ID, now.Unix())
		case "later":
			// What the person, or another rule, put off already stays as it is.
			_, err = tx.ExecContext(ctx, `INSERT INTO item_states (item_id, later_at, later_until) VALUES (?, ?, ?)
				ON CONFLICT DO UPDATE SET later_at = excluded.later_at, later_until = excluded.later_until WHERE later_at = 0`,
				itemID, now.Unix(), laterUntil(a.Until, now))
		case "queue":
			err = lineUp(ctx, tx, itemID, now)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// laterUntil is when an article a rule put off comes back, in the server's time zone and at the hours the app offers:
// tomorrow at 8, Saturday at 9, or 0 for when there is time.
func laterUntil(until string, now time.Time) int64 {
	now = now.In(time.Local)
	at := func(days, hour int) int64 {
		return time.Date(now.Year(), now.Month(), now.Day()+days, hour, 0, 0, 0, now.Location()).Unix()
	}
	switch until {
	case "tomorrow":
		return at(1, 8)
	case "weekend":
		days := (int(time.Saturday) - int(now.Weekday()) + 7) % 7
		if days == 0 && now.Hour() >= 9 {
			days = 7
		}
		return at(days, 9)
	}
	return 0
}

// applyRules runs the rules on the new items of a source, inside the fetch's transaction. A source no longer followed
// has none.
func applyRules(ctx context.Context, tx *sql.Tx, sourceID string, items []storedItem, now time.Time) error {
	if len(items) == 0 {
		return nil
	}
	var folder, address string
	err := tx.QueryRowContext(ctx, "SELECT sub.folder, s.url FROM subscriptions sub JOIN sources s ON s.id = sub.source_id WHERE s.id = ?", sourceID).Scan(&folder, &address)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+ruleColumns+" FROM rules WHERE paused = 0 ORDER BY created_at, rowid")
	if err != nil {
		return err
	}
	rules, err := allRules(rows)
	if err != nil {
		return err
	}
	for i := range rules {
		r, hits := &rules[i], 0
		var ask []int64
		for _, it := range items {
			audio := (&Item{EnclosureURL: it.EnclosureURL, EnclosureType: it.EnclosureType}).HasAudio()
			if r.Matches(&Arrival{SourceID: sourceID, Folder: folder, Title: it.Title, Text: it.Text, Author: it.Author,
				Kind: kindOf(address, audio), Minutes: lengthOf(audio, it.Seconds, utf8.RuneCountInString(it.Content))}) {
				if r.waits("") {
					ask = append(ask, it.id)
					continue
				}
				if err := applyRule(ctx, tx, r, it.id, now); err != nil {
					return err
				}
				hits++
			}
		}
		if _, err := askLater(ctx, tx, r.ID, ask, now); err != nil {
			return err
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
		WHERE st.read_at > ? AND i.archive = 0`, now.Add(-30*24*time.Hour).Unix())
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
		from := []string{""}
		var looked []string
		for _, c := range r.When {
			switch {
			case c.Not:
			case c.Field == "source":
				from = c.Values
			case c.Field == "title" || c.Field == "text" || c.Field == "any":
				looked = append(looked, c.Values...)
			}
		}
		for _, id := range from {
			for _, w := range looked {
				known[id+"|"+fold(strings.Trim(w, `"`))] = true
			}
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

// Labels lists a person's labels with how many unread items each has, in their order. One that is shared is listed when
// it is empty too, so that it can always be found and ended, and so is one the person made or shaped (shape.go).
func (s *Store) Labels(ctx context.Context) ([]LabelCount, error) {
	// #nosec G202 -- temporary and hidden are fixed SQL
	rows, err := s.rd.QueryContext(ctx, `SELECT l.label, count(l.item_id) FILTER (WHERE coalesce(st.read_at, 0) = 0 AND NOT `+hidden+`), `+temporary("l.label")+`,
		EXISTS (SELECT 1 FROM shared_labels sh WHERE sh.label = l.label)
		FROM (SELECT label, item_id FROM `+used+` UNION ALL SELECT label, NULL FROM shared_labels UNION ALL SELECT label, NULL FROM collections) l
		LEFT JOIN items i ON i.id = l.item_id
		LEFT JOIN item_states st ON st.item_id = l.item_id GROUP BY l.label`)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return s.withParents(ctx, all)
}

// withParents adds the collections above those of what is kept, and gives each the unread of what is below it too.
func (s *Store) withParents(ctx context.Context, all []LabelCount) ([]LabelCount, error) {
	var paths []string
	err := s.each(ctx, func(scan func(...any) error) error {
		var p string
		err := scan(&p)
		paths = append(paths, p)
		return err
	}, "SELECT DISTINCT category FROM memory WHERE category LIKE '%/%'")
	if err != nil {
		return nil, err
	}
	at := map[string]int{}
	for i, l := range all {
		at[l.Label] = i
	}
	for _, path := range paths {
		for _, p := range parents(path) {
			if _, ok := at[p]; !ok {
				at[p] = len(all)
				all = append(all, LabelCount{Label: p})
			}
		}
	}
	above := map[string]bool{}
	for _, l := range all {
		for _, p := range parents(l.Label) {
			if _, ok := at[p]; ok {
				above[p] = true
			}
		}
	}
	for p := range above {
		// #nosec G202 -- fixed conditions
		if err := s.rd.QueryRowContext(ctx, `SELECT count(*) FROM items i LEFT JOIN item_states st ON st.item_id = i.id
			WHERE coalesce(st.read_at, 0) = 0 AND NOT `+hidden+` AND `+itemWithin("i.id"), itemWithinArgs(p)...).Scan(&all[at[p]].Unread); err != nil {
			return nil, err
		}
	}
	ways, err := s.labelWays(ctx)
	if err != nil {
		return nil, err
	}
	for i, l := range all {
		all[i].Hue = ways[l.Label].hue
	}
	less := inTree(ways)
	slices.SortFunc(all, func(a, b LabelCount) int { return less(a.Label, b.Label) })
	return all, nil
}

// OwnOrder says whether a collection has an order of its own, given to its articles one by one.
func (s *Store) OwnOrder(ctx context.Context, label string) (own bool, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM item_labels WHERE label = ? AND place > 0)", label).Scan(&own)
	return own, err
}

// LabelCount is a label and its unread items.
type LabelCount struct {
	Label  string `json:"label"`
	Unread int    `json:"unread"`
	// Temporary says that the AI made it, and the person has not made it theirs yet.
	Temporary bool `json:"temporary,omitempty"`
	// Shared says that whoever has its address reads it as a feed.
	Shared bool `json:"shared,omitempty"`
	// Hue is the colour the person gave it, one of Hues; without one it has that of its name.
	Hue string `json:"hue,omitempty"`
	// Cover is what it shows of itself, when asked for.
	Cover *Cover `json:"cover,omitempty"`
}

// SetLabel puts an item in a collection for the person, or takes it out. A collection they use themselves is theirs,
// whoever made it.
func (s *Store) SetLabel(ctx context.Context, itemID int64, label string, on bool, now time.Time) error {
	if _, err := s.Item(ctx, itemID); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if !on {
			return takeOut(ctx, tx, []int64{itemID}, label, now)
		}
		return putLabel(ctx, tx, itemID, label, now)
	})
}

// takeOut takes items out of a collection and of those below it, also what is kept of them, which Read does not place
// again by itself.
func takeOut(ctx context.Context, tx *sql.Tx, ids []int64, label string, now time.Time) error {
	list := idList(ids)
	// #nosec G202 -- fixed conditions; the values are parameters
	if _, err := tx.ExecContext(ctx, "DELETE FROM item_labels WHERE item_id IN (SELECT value FROM json_each(?)) AND "+within("label"),
		append([]any{list}, withinArgs(label)...)...); err != nil {
		return err
	}
	// #nosec G202 -- as above
	if _, err := tx.ExecContext(ctx, "UPDATE memory SET category = '', placed_by = '', ordered_at = ? WHERE item_id > 0 AND item_id IN (SELECT value FROM json_each(?)) AND "+
		within("category"), append([]any{now.Unix(), list}, withinArgs(label)...)...); err != nil {
		return err
	}
	return refuseEmptied(ctx, tx, now)
}

// putLabel puts an item in a collection for the person.
func putLabel(ctx context.Context, tx *sql.Tx, itemID int64, label string, now time.Time) error {
	// In a collection with an order of its own, a new one comes last.
	if _, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label, added_at, place)
		SELECT ?1, ?2, ?3, coalesce((SELECT max(place) + 1 FROM item_labels WHERE label = ?2 AND place > 0), 0) WHERE true
		ON CONFLICT DO UPDATE SET by_ai = 0`, itemID, label, now.Unix()); err != nil {
		return err
	}
	if err := touched(ctx, tx, itemID, now); err != nil {
		return err
	}
	return ownLabel(ctx, tx, label, now)
}
