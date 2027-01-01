package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Front is a front page a person made: like Today, a few articles chosen every day, of what it draws from only (OpenSpec
// change front-pages).
type Front struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	FrontDraws
	// ChosenAt is when its articles were chosen, zero when they are to be chosen; ChosenBy is rules or ai.
	ChosenAt time.Time `json:"-"`
	ChosenBy string    `json:"-"`
	draws    string    // as it is stored
}

// FrontDraws is what a front page draws from. An article fits when it comes from one of the places (Sources, Folders,
// Collections) and is on the subject: it says one of Words, or is about About. What is not named asks nothing; with
// Either, one of the two is enough. None that says one of Except fits.
type FrontDraws struct {
	// About is what it is about, in the person's own words: judged by what the articles mean.
	About       string   `json:"about"`
	Words       []string `json:"words"` // each written as a search
	Except      []string `json:"except"`
	Sources     []string `json:"sources"`
	Folders     []string `json:"folders"`
	Collections []string `json:"collections"`
	Either      bool     `json:"either"`
}

// Limits of the front pages.
const (
	MaxFronts     = 30
	maxFrontName  = 60
	maxFrontAbout = 500
	maxFrontWords = 30
	maxFrontFrom  = 200
)

var (
	// ErrFront says that a front page draws from nothing, or from too much.
	ErrFront = errors.New("front page")
	// ErrFrontMost says that there are MaxFronts already.
	ErrFrontMost = errors.New("too many front pages")
)

// Check cleans what a front page draws from, and says whether that is something.
func (d *FrontDraws) Check() error {
	d.About = strings.Join(strings.Fields(d.About), " ")
	if utf8.RuneCountInString(d.About) > maxFrontAbout {
		return ErrFront
	}
	clean := func(list []string, most int) ([]string, error) {
		out := []string{}
		for _, v := range list {
			if v = strings.TrimSpace(v); v != "" && !slices.Contains(out, v) {
				out = append(out, v)
			}
			if len(v) > 200 {
				return nil, ErrFront
			}
		}
		if len(out) > most {
			return nil, ErrFront
		}
		return out, nil
	}
	var errs [5]error
	d.Words, errs[0] = clean(d.Words, maxFrontWords)
	d.Except, errs[1] = clean(d.Except, maxFrontWords)
	d.Sources, errs[2] = clean(d.Sources, maxFrontFrom)
	d.Folders, errs[3] = clean(d.Folders, maxFrontFrom)
	d.Collections, errs[4] = clean(d.Collections, maxFrontFrom)
	if err := errors.Join(errs[:]...); err != nil {
		return ErrFront
	}
	// A word that names nothing, such as one only to leave out, would find everything else.
	if slices.ContainsFunc(append(slices.Clone(d.Words), d.Except...), func(w string) bool { return !words.Parse(w).Names() }) {
		return ErrFront
	}
	if !d.hasSubject() && !d.hasPlaces() {
		return ErrFront
	}
	return nil
}

func (f *Front) check() error {
	if err := f.FrontDraws.Check(); err != nil {
		return err
	}
	f.Name = strings.Join(strings.Fields(f.Name), " ")
	if f.Name == "" {
		f.Name = f.calls()
	}
	if f.Name == "" || utf8.RuneCountInString(f.Name) > maxFrontName {
		return ErrFront
	}
	return nil
}

// calls is a name for a page without one, from the first thing it draws from; "" when that is only a source.
func (d *FrontDraws) calls() string {
	name := ""
	for _, v := range [][]string{{d.About}, d.Words, d.Folders, d.Collections} {
		if name = ""; len(v) > 0 {
			name = strings.Trim(v[0], `"“”„«»`)
		}
		if name != "" {
			break
		}
	}
	r := []rune(name)
	if len(r) == 0 {
		return ""
	}
	if len(r) > maxFrontName {
		r = append(r[:maxFrontName-1], '…')
	}
	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

func (d *FrontDraws) hasSubject() bool { return d.About != "" || len(d.Words) > 0 }
func (d *FrontDraws) hasPlaces() bool {
	return len(d.Sources)+len(d.Folders)+len(d.Collections) > 0
}

// frontWord reads one of the words of a front page. As in a search the last may be the start of a longer one, but not
// when it is short: "AI" is not "aim".
func frontWord(typed string) words.Query {
	q := words.Parse(typed)
	for i := range q {
		if w := q[i].Words; len(w) > 0 && utf8.RuneCountInString(w[len(w)-1]) < 4 {
			q[i].Start = false
		}
	}
	return q
}

// where is the conditions that item i of itemJoins fits, with their arguments; about are the articles about its About.
func (d *FrontDraws) where(now time.Time, about []int64) (conds []string, args []any) {
	oneOf := func(list []string) (string, []any) {
		var alts []string
		var anyArgs []any
		for _, w := range list {
			cond, a := itemSearch.where(frontWord(w), now, 0)
			alts, anyArgs = append(alts, "("+strings.Join(cond, " AND ")+")"), append(anyArgs, a...)
		}
		return strings.Join(alts, " OR "), anyArgs
	}
	var subject, places []string
	var subjectArgs, placesArgs []any
	if len(d.Words) > 0 {
		cond, a := oneOf(d.Words)
		subject, subjectArgs = append(subject, cond), a
	}
	if d.About != "" {
		subject, subjectArgs = append(subject, "i.id IN (SELECT value FROM json_each(?))"), append(subjectArgs, idList(about))
	}
	if len(d.Sources) > 0 {
		places, placesArgs = append(places, "i.source_id IN (SELECT value FROM json_each(?))"), append(placesArgs, asJSON(d.Sources))
	}
	if len(d.Folders) > 0 {
		places, placesArgs = append(places, "sub.folder IN (SELECT value FROM json_each(?))"), append(placesArgs, asJSON(d.Folders))
	}
	for _, c := range d.Collections {
		places, placesArgs = append(places, itemWithin("i.id")), append(placesArgs, itemWithinArgs(c)...)
	}
	how := " AND "
	if d.Either {
		how = " OR "
	}
	var both []string
	for _, p := range [][]string{subject, places} {
		if len(p) > 0 {
			both = append(both, "("+strings.Join(p, " OR ")+")")
		}
	}
	if len(both) > 0 {
		conds, args = append(conds, "("+strings.Join(both, how)+")"), append(subjectArgs, placesArgs...)
	}
	if len(d.Except) > 0 {
		cond, a := oneOf(d.Except)
		conds, args = append(conds, "NOT ("+cond+")"), append(args, a...)
	}
	return conds, args
}

// Says is the first of the words that title, or else the start of the text, says, and whether it was the title; "" when
// it is only further in the text, or said nowhere.
func (d *FrontDraws) Says(title, text string) (word string, inTitle bool) {
	for i, hay := range []string{title, text} {
		for _, w := range d.Words {
			q := frontWord(w)
			if !slices.ContainsFunc(q, func(t words.Term) bool {
				return t.Filter == nil && !t.Not && !words.Has(hay, t.Phrase(), t.Start)
			}) {
				return w, i == 0
			}
		}
	}
	return "", false
}

const frontColumns = "id, name, draws, chosen_at, chosen_by"

func scanFront(row interface{ Scan(...any) error }) (*Front, error) {
	var f Front
	var at int64
	err := row.Scan(&f.ID, &f.Name, &f.draws, &at, &f.ChosenBy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	if at > 0 {
		f.ChosenAt = time.Unix(at, 0)
	}
	return &f, json.Unmarshal([]byte(f.draws), &f.FrontDraws)
}

// Fronts are the person's front pages, oldest first.
func (s *Store) Fronts(ctx context.Context) ([]Front, error) {
	all := []Front{}
	err := s.each(ctx, func(scan func(...any) error) error {
		f, err := scanFront(scanner(scan))
		if err == nil {
			all = append(all, *f)
		}
		return err
	}, "SELECT "+frontColumns+" FROM fronts ORDER BY created_at, rowid")
	return all, err
}

// scanner gives a function that scans the shape of a row.
type scanner func(...any) error

func (s scanner) Scan(to ...any) error { return s(to...) }

// Front is one front page.
func (s *Store) Front(ctx context.Context, id string) (*Front, error) {
	return scanFront(s.rd.QueryRowContext(ctx, "SELECT "+frontColumns+" FROM fronts WHERE id = ?", id))
}

// AddFront keeps a new front page. Its articles are to be chosen.
func (s *Store) AddFront(ctx context.Context, f *Front, now time.Time) error {
	if err := f.check(); err != nil {
		return err
	}
	f.ID, f.ChosenAt, f.ChosenBy, f.draws = NewID(), time.Time{}, "", asJSON(f.FrontDraws)
	err := affected(s.db.ExecContext(ctx, `INSERT INTO fronts (id, name, draws, created_at)
		SELECT ?, ?, ?, ? WHERE (SELECT count(*) FROM fronts) < ?`, f.ID, f.Name, f.draws, now.Unix(), MaxFronts))
	if errors.Is(err, ErrNotFound) {
		return ErrFrontMost
	}
	return err
}

// ChangeFront keeps a front page's name and what it draws from. When that is another thing, its articles are to be chosen
// again.
func (s *Store) ChangeFront(ctx context.Context, f *Front) error {
	if err := f.check(); err != nil {
		return err
	}
	draws := asJSON(f.FrontDraws)
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM front_picks WHERE front_id = (SELECT id FROM fronts WHERE id = ? AND draws != ?)`, f.ID, draws); err != nil {
			return err
		}
		return affected(tx.ExecContext(ctx, `UPDATE fronts SET name = ?1, chosen_at = iif(draws = ?2, chosen_at, 0), draws = ?2 WHERE id = ?3`, f.Name, draws, f.ID))
	})
}

// RemoveFront forgets a front page. The articles stay as they are.
func (s *Store) RemoveFront(ctx context.Context, id string) error {
	return affected(s.db.ExecContext(ctx, "DELETE FROM fronts WHERE id = ?", id))
}

// MoveFrontFolder follows a folder to its new name.
func (s *Store) MoveFrontFolder(ctx context.Context, from, to string) error {
	all, err := s.Fronts(ctx)
	if err != nil {
		return err
	}
	for i := range all {
		if at := slices.Index(all[i].Folders, from); at >= 0 {
			all[i].Folders[at] = to
			if err := s.ChangeFront(ctx, &all[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// FrontPicks are the articles chosen for a front page, best first.
func (s *Store) FrontPicks(ctx context.Context, f *Front) ([]Pick, error) {
	var all []Pick
	err := s.each(ctx, func(scan func(...any) error) error {
		p := Pick{By: f.ChosenBy, PickedAt: f.ChosenAt}
		err := scan(&p.ItemID, &p.Rank, &p.Why, &p.Reason, &p.Signals)
		all = append(all, p)
		return err
	}, "SELECT item_id, rank, why, reason, signals FROM front_picks WHERE front_id = ? ORDER BY rank, item_id", f.ID)
	return all, err
}

// SetFrontPicks replaces the articles of a front page with these, in this order, unless since f was read they were
// chosen again or it draws from another thing; it says so with false. Articles of sources not followed any more are left out.
func (s *Store) SetFrontPicks(ctx context.Context, f *Front, picks []Pick, by string, now time.Time) (done bool, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		was := int64(0)
		if !f.ChosenAt.IsZero() {
			was = f.ChosenAt.Unix()
		}
		err := affected(tx.ExecContext(ctx, "UPDATE fronts SET chosen_at = ?, chosen_by = ? WHERE id = ? AND chosen_at = ? AND draws = ?",
			now.Unix(), by, f.ID, was, f.draws))
		if errors.Is(err, ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM front_picks WHERE front_id = ?", f.ID); err != nil {
			return err
		}
		for i, p := range picks {
			why := strings.TrimSpace(p.Why)
			if r := []rune(why); len(r) > 200 {
				why = string(r[:200])
			}
			if p.Signals == "" {
				p.Signals = "[]"
			}
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO front_picks (front_id, item_id, rank, why, reason, signals)
				SELECT ?, i.id, ?, ?, ?, ? FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id
				WHERE i.id = ?`, f.ID, i, why, p.Reason, p.Signals, p.ItemID); err != nil {
				return err
			}
		}
		done = true
		return nil
	})
	if done {
		f.ChosenAt, f.ChosenBy = time.Unix(now.Unix(), 0), by
	}
	return done, err
}

// DropFrontPick takes an article off every front page.
func (s *Store) DropFrontPick(ctx context.Context, itemID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM front_picks WHERE item_id = ?", itemID)
	return err
}
