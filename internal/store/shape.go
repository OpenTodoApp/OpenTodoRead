package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Shaping the collections (OpenSpec change shape-collections): making one before anything is in it, giving it another
// name, place or colour, putting two together and taking one away. A collection is a name on what is filed (filed.go);
// one the person shaped also has a row in collections, and is there when it is empty.

// Hues are the colours a collection can have, as the web app names them (web/src/ui/Chip.tsx).
var Hues = []string{"red", "orange", "yellow", "lime", "green", "teal", "cyan", "blue", "indigo", "violet", "pink", "slate"}

const (
	// LabelLevels is how deep a collection can be, and LabelMost how long its whole name.
	LabelLevels, LabelMost = 4, 200
)

var (
	// ErrLabel says that a name cannot be a collection's, or that one cannot go inside itself.
	ErrLabel = errors.New("label")
	// ErrLabelThere says that there is a collection with that name already.
	ErrLabelThere = errors.New("there is a collection with that name")
)

// CleanLabel is the name of a collection as it is kept: the spaces around each level gone, and no empty level.
func CleanLabel(name string) (string, error) {
	var levels []string
	for _, l := range strings.Split(name, "/") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			levels = append(levels, l)
		}
	}
	name = strings.Join(levels, "/")
	if name == "" || len(levels) > LabelLevels || utf8.RuneCountInString(name) > LabelMost {
		return "", ErrLabel
	}
	return name, nil
}

// labelTables are the tables that name collections besides memory, each in a column label.
var labelTables = []string{"collections", "item_labels", "ai_labels", "shared_labels"}

// allNames are all the names there are: what is filed somewhere, and what the person shaped or shares.
const allNames = `(SELECT label FROM item_labels UNION SELECT category FROM memory WHERE category != '' UNION SELECT label FROM collections
	UNION SELECT label FROM shared_labels)`

// meantLabel is the collection a name means: each level as it is written already, whatever its capitals. there says that
// there is such a collection, perhaps only because something is below it.
func meantLabel(ctx context.Context, tx *sql.Tx, name string) (label string, there bool, err error) {
	for _, level := range strings.Split(name, "/") {
		if label != "" {
			label += "/"
		}
		label += level
		was := ""
		// #nosec G202 -- a fixed list of names
		err := tx.QueryRowContext(ctx, `SELECT was FROM (SELECT substr(label, 1, length(?1)) AS was FROM `+allNames+`
			WHERE label = ?1 COLLATE NOCASE OR substr(label, 1, length(?1) + 1) = ?1 || '/' COLLATE NOCASE) ORDER BY was != ?1, was LIMIT 1`, label).Scan(&was)
		if there = err == nil; there {
			label = was
		} else if !errors.Is(err, sql.ErrNoRows) {
			return "", false, err
		}
	}
	return label, there, nil
}

// madeLabel gives a collection, and those above it, a row of its own.
func madeLabel(ctx context.Context, tx *sql.Tx, label string, now time.Time) error {
	for _, l := range append(parents(label), label) {
		if _, err := tx.ExecContext(ctx, "INSERT INTO collections (label, made_at) VALUES (?, ?) ON CONFLICT DO NOTHING", l, now.Unix()); err != nil {
			return err
		}
	}
	return nil
}

// MakeLabel makes an empty collection, and says what it is called.
func (s *Store) MakeLabel(ctx context.Context, name string, now time.Time) (label string, err error) {
	if label, err = CleanLabel(name); err != nil {
		return "", err
	}
	return label, s.inTx(ctx, func(tx *sql.Tx) error {
		var there bool
		if label, there, err = meantLabel(ctx, tx, label); err != nil {
			return err
		} else if there {
			return ErrLabelThere
		}
		if err := madeLabel(ctx, tx, label, now); err != nil {
			return err
		}
		return ownLabel(ctx, tx, label, now)
	})
}

// ColorLabel gives a collection a colour of Hues, or with none the one of its name again.
func (s *Store) ColorLabel(ctx context.Context, label, hue string, now time.Time) error {
	if hue != "" && !slices.Contains(Hues, hue) {
		return ErrLabel
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if was, there, err := meantLabel(ctx, tx, label); err != nil {
			return err
		} else if !there || was != label {
			return ErrNotFound
		}
		if err := madeLabel(ctx, tx, label, now); err != nil {
			return err
		}
		if err := ownLabel(ctx, tx, label, now); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE collections SET hue = ? WHERE label = ?", hue, label)
		return err
	})
}

// OrderLabels puts the collections in the order given, each among those beside it; what is not named comes after, by
// name. With none, all are by name again.
func (s *Store) OrderLabels(ctx context.Context, labels []string, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE collections SET place = NULL"); err != nil {
			return err
		}
		for i, l := range labels {
			if was, there, err := meantLabel(ctx, tx, l); err != nil {
				return err
			} else if !there || was != l {
				return ErrNotFound
			}
			// One the AI made has no place until the person keeps it: it goes by itself once it is empty.
			// #nosec G202 -- a fixed condition
			if _, err := tx.ExecContext(ctx, `INSERT INTO collections (label, place, made_at) SELECT ?1, ?2, ?3 WHERE NOT `+temporary("?1")+`
				ON CONFLICT DO UPDATE SET place = excluded.place`, l, i+1, now.Unix()); err != nil {
				return err
			}
		}
		return nil
	})
}

// Shaped is a change to collections that can be taken back.
type Shaped struct {
	// Label is what the collection is called now.
	Label string
	// Changed is how many things moved with it or were let go.
	Changed int
	before  shape
	after   shape
}

// shape is everything that names some collections.
type shape struct {
	tables map[string][][]any // by table, whole rows in the order of columns
	placed []place            // what is kept in them
	rules  map[string]ruleActs
	pins   string
	fronts map[string]string // what the front pages draw from, by page (fronts.go)
}

type ruleActs struct {
	acts   string
	paused bool
}

// labelColumns are the columns of the tables that name collections, the keys first.
var labelColumns = map[string][]string{
	"collections":   {"label", "place", "hue", "made_at"},
	"item_labels":   {"item_id", "label", "rule_id", "by_ai", "added_at", "place"},
	"ai_labels":     {"label", "made_at", "kept_at", "refused_at"},
	"shared_labels": {"label", "id", "whole", "shared_at", "all_in"},
}

// keysOf is how many of the first columns tell a row of a table.
func keysOf(table string) int {
	if table == "item_labels" {
		return 2
	}
	return 1
}

// shapeOf reads everything that names one of these collections or one below them.
func shapeOf(ctx context.Context, tx *sql.Tx, labels ...string) (sh shape, err error) {
	slices.SortFunc(labels, func(a, b string) int { return len(a) - len(b) })
	sh = shape{tables: map[string][][]any{}, rules: map[string]ruleActs{}, fronts: map[string]string{}}
	for i, label := range labels {
		if i > 0 && slices.ContainsFunc(labels[:i], func(o string) bool { return isWithin(label, o) }) {
			continue // read with the one above it
		}
		for _, t := range labelTables {
			cols := labelColumns[t]
			// #nosec G202 -- the names of tables and columns above
			rows, err := rowsWhere(ctx, tx, len(cols), "SELECT "+strings.Join(cols, ", ")+" FROM "+t+" WHERE "+within("label"), withinArgs(label)...)
			if err != nil {
				return sh, err
			}
			sh.tables[t] = append(sh.tables[t], rows...)
		}
		// #nosec G202 -- a fixed condition
		rows, err := rowsWhere(ctx, tx, 3, "SELECT id, category, placed_by FROM memory WHERE "+within("category"), withinArgs(label)...)
		if err != nil {
			return sh, err
		}
		for _, r := range rows {
			sh.placed = append(sh.placed, place{r[0].(int64), r[1].(string), r[2].(string)})
		}
	}
	rows, err := rowsWhere(ctx, tx, 3, "SELECT id, actions, paused FROM rules")
	if err != nil {
		return sh, err
	}
	for _, r := range rows {
		sh.rules[r[0].(string)] = ruleActs{r[1].(string), r[2].(int64) != 0}
	}
	if rows, err = rowsWhere(ctx, tx, 2, "SELECT id, draws FROM fronts"); err != nil {
		return sh, err
	}
	for _, r := range rows {
		sh.fronts[r[0].(string)] = r[1].(string)
	}
	err = tx.QueryRowContext(ctx, "SELECT CAST(value AS TEXT) FROM settings WHERE name = 'pins'").Scan(&sh.pins)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return sh, err
}

func rowsWhere(ctx context.Context, tx *sql.Tx, columns int, query string, args ...any) (all [][]any, err error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		row, into := make([]any, columns), make([]any, columns)
		for i := range row {
			into[i] = &row[i]
		}
		if err := rows.Scan(into...); err != nil {
			return nil, err
		}
		all = append(all, row)
	}
	return all, rows.Err()
}

// above is the collection one is in, or "".
func above(label string) string { return label[:max(0, strings.LastIndex(label, "/"))] }

func isWithin(label, of string) bool { return label == of || strings.HasPrefix(label, of+"/") }

// RenameLabel gives a collection, with those below it, another whole name: that is also how one goes inside another or
// comes out. When there is one with the new name already the two become one, if merge says so; else it is ErrLabelThere.
// Rules, pins and the address of a shared feed follow. Of two shared, or when the other is not shared, the one that went
// into it is shared no more: its address would give away more than the person chose to.
func (s *Store) RenameLabel(ctx context.Context, from, to string, merge bool, now time.Time) (done *Shaped, err error) {
	if to, err = CleanLabel(to); err != nil {
		return nil, err
	}
	done = &Shaped{}
	return done, s.inTx(ctx, func(tx *sql.Tx) error {
		if was, there, err := meantLabel(ctx, tx, from); err != nil {
			return err
		} else if !there || was != from {
			return ErrNotFound
		}
		meant, there, err := meantLabel(ctx, tx, to)
		if err != nil {
			return err
		}
		if meant == from { // the same one, perhaps with other capitals
			if there = false; above(from) != "" {
				to = above(from) + to[strings.LastIndex(to, "/"):]
			}
		} else {
			to = meant
		}
		done.Label = to
		if to == from {
			return nil
		}
		if isWithin(to, from) {
			return ErrLabel
		}
		if there && !merge {
			return ErrLabelThere
		}
		if done.before, err = shapeOf(ctx, tx, from, to); err != nil {
			return err
		}
		if err := done.before.rename(ctx, tx, from, to, now); err != nil {
			return err
		}
		for _, r := range done.before.tables["item_labels"] {
			if isWithin(r[1].(string), from) {
				done.Changed++
			}
		}
		for _, p := range done.before.placed {
			if isWithin(p.category, from) {
				done.Changed++
			}
		}
		// What it was in stays, though nothing may be left in it.
		for _, l := range append(parents(from), to) {
			if err := madeLabel(ctx, tx, l, now); err != nil {
				return err
			}
		}
		if err := ownLabel(ctx, tx, to, now); err != nil {
			return err
		}
		done.after, err = shapeOf(ctx, tx, from, to)
		return err
	})
}

// rename writes the new name over the old one wherever this shape has it.
func (sh *shape) rename(ctx context.Context, tx *sql.Tx, from, to string, now time.Time) error {
	named := func(label string) string { return to + label[len(from):] }
	// What is there under the new names, by table and key.
	there := map[string][]any{}
	key := func(t, label string, item any) string { return rowKey([]any{t, label, item}) }
	last := map[string]int64{} // the last place in a collection that has an order of its own
	for _, t := range labelTables {
		for _, r := range sh.tables[t] {
			label, item := r[0], any(nil)
			if t == "item_labels" {
				label, item = r[1], r[0]
			}
			if name := label.(string); !isWithin(name, from) {
				there[key(t, name, item)] = r
				if t == "item_labels" {
					last[name] = max(last[name], r[5].(int64))
				}
			}
		}
	}
	merging := len(there) > 0 || slices.ContainsFunc(sh.placed, func(p place) bool { return isWithin(p.category, to) && !isWithin(p.category, from) })
	for _, t := range labelTables {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+t+" WHERE "+within("label"), withinArgs(from)...); err != nil { // #nosec G202 -- fixed names
			return err
		}
		rows := slices.Clone(sh.tables[t])
		if t == "item_labels" { // in their order, after those there
			slices.SortStableFunc(rows, func(a, b []any) int { return int(a[5].(int64) - b[5].(int64)) })
		}
		for _, r := range rows {
			at := 0
			if t == "item_labels" {
				at = 1
			}
			label := r[at].(string)
			if !isWithin(label, from) {
				continue
			}
			r = slices.Clone(r)
			name := named(label)
			if utf8.RuneCountInString(name) > LabelMost || strings.Count(name, "/") >= max(LabelLevels, strings.Count(label, "/")+1) {
				return ErrLabel
			}
			r[at] = name
			switch t {
			case "item_labels":
				if is := there[key(t, name, r[0])]; is != nil {
					// Whichever the person did by hand is what counts.
					if byHand(r) && !byHand(is) {
						if _, err := tx.ExecContext(ctx, "UPDATE item_labels SET rule_id = '', by_ai = 0 WHERE item_id = ? AND label = ?", r[0], name); err != nil {
							return err
						}
					}
					continue
				}
				if merging {
					if p := last[name]; p > 0 {
						last[name], r[5] = p+1, p+1
					} else {
						r[5] = int64(0)
					}
				}
			case "shared_labels":
				if merging {
					continue // nothing tells which of its readers should have the rest
				}
			case "collections":
				if there[key(t, name, nil)] != nil || merging && name == to {
					continue // it looks as the one it went into
				}
				if label == from && above(from) != above(to) {
					r[1] = nil // its place was among others
				}
			default:
				if there[key(t, name, nil)] != nil {
					continue
				}
			}
			if err := insertRow(ctx, tx, t, r); err != nil {
				return err
			}
		}
	}
	for _, p := range sh.placed {
		if isWithin(p.category, from) {
			if err := rePlace(ctx, tx, p.kept, named(p.category), p.by); err != nil {
				return err
			}
		}
	}
	err := sh.changeRules(ctx, tx, func(acts []Action) ([]Action, bool) {
		var next []Action
		for _, a := range acts {
			if a.Do == "label" && isWithin(a.Label, from) {
				a.Label = named(a.Label)
			}
			if !slices.Contains(next, a) {
				next = append(next, a)
			}
		}
		return next, false
	})
	if err != nil {
		return err
	}
	follow := func(label string) (string, bool) {
		if isWithin(label, from) {
			return named(label), true
		}
		return label, true
	}
	if err := sh.changeFronts(ctx, tx, follow); err != nil {
		return err
	}
	return sh.changePins(ctx, tx, follow)
}

// byHand says whether the person put this row of item_labels there themselves.
func byHand(r []any) bool { return r[2] == "" && r[3] == int64(0) }

func insertRow(ctx context.Context, tx *sql.Tx, table string, row []any) error {
	query := "INSERT INTO " + table + " (" + strings.Join(labelColumns[table], ", ") + ") SELECT ?" + strings.Repeat(", ?", len(row)-1)
	args := slices.Clone(row)
	if table == "item_labels" { // not of an article that is gone meanwhile
		query, args = query+" WHERE EXISTS (SELECT 1 FROM items WHERE id = ?)", append(args, row[0])
	} else {
		query += " WHERE true"
	}
	_, err := tx.ExecContext(ctx, query+" ON CONFLICT DO NOTHING", args...)
	return err
}

// rePlace files something kept elsewhere.
func rePlace(ctx context.Context, tx *sql.Tx, id int64, category, by string) error {
	_, err := tx.ExecContext(ctx, "UPDATE memory SET category = ?, placed_by = ? WHERE id = ?", category, by, id)
	return err
}

// changeRules rewrites what the rules do; stop pauses a rule.
func (sh *shape) changeRules(ctx context.Context, tx *sql.Tx, change func([]Action) (next []Action, stop bool)) error {
	for id, r := range sh.rules {
		var acts []Action
		if err := json.Unmarshal([]byte(r.acts), &acts); err != nil {
			return err
		}
		next, stop := change(acts)
		if reflect.DeepEqual(next, acts) && !stop {
			continue
		}
		raw, err := json.Marshal(next)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE rules SET actions = ?, paused = ? WHERE id = ?", string(raw), r.paused || stop, id); err != nil {
			return err
		}
	}
	return nil
}

// changeFronts renames or drops the collections front pages draw from. A page that would draw from nothing keeps the one
// it had, and finds nothing until the person changes it. The articles of today stay.
func (sh *shape) changeFronts(ctx context.Context, tx *sql.Tx, change func(label string) (string, bool)) error {
	for id, was := range sh.fronts {
		var d FrontDraws
		if err := json.Unmarshal([]byte(was), &d); err != nil {
			return err
		}
		next := []string{}
		for _, c := range d.Collections {
			if name, stays := change(c); stays && !slices.Contains(next, name) {
				next = append(next, name)
			}
		}
		if slices.Equal(next, d.Collections) {
			continue
		}
		if d.Collections = next; !d.hasSubject() && !d.hasPlaces() {
			continue
		}
		raw, err := json.Marshal(d)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE fronts SET draws = ? WHERE id = ?", string(raw), id); err != nil {
			return err
		}
	}
	return nil
}

// changePins renames or drops what the person pinned.
func (sh *shape) changePins(ctx context.Context, tx *sql.Tx, change func(label string) (string, bool)) error {
	if sh.pins == "" {
		return nil
	}
	var pins, next []map[string]string
	if err := json.Unmarshal([]byte(sh.pins), &pins); err != nil {
		return err
	}
	for _, p := range pins {
		if p["kind"] == "label" {
			name, stays := change(p["ref"])
			if !stays {
				continue
			}
			p["ref"] = name
		}
		if !slices.ContainsFunc(next, func(o map[string]string) bool { return o["kind"] == p["kind"] && o["ref"] == p["ref"] }) {
			next = append(next, p)
		}
	}
	if next == nil {
		next = []map[string]string{}
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	return setPins(ctx, tx, string(raw))
}

func setPins(ctx context.Context, tx *sql.Tx, pins string) error {
	_, err := tx.ExecContext(ctx, "UPDATE settings SET value = ? WHERE name = 'pins'", []byte(pins))
	return err
}

// RemoveLabel takes a collection away with those below it. What was in it stays where it is otherwise, and what is
// kept stays kept. A rule no longer puts anything there; one that did nothing else is paused. The AI does not make it
// again.
func (s *Store) RemoveLabel(ctx context.Context, label string, now time.Time) (done *Shaped, err error) {
	done = &Shaped{Label: label}
	return done, s.inTx(ctx, func(tx *sql.Tx) error {
		if was, there, err := meantLabel(ctx, tx, label); err != nil {
			return err
		} else if !there || was != label {
			return ErrNotFound
		}
		if done.before, err = shapeOf(ctx, tx, label); err != nil {
			return err
		}
		done.Changed = len(done.before.tables["item_labels"]) + len(done.before.placed)
		names := map[string]bool{label: true}
		for _, t := range labelTables {
			at := 0
			if t == "item_labels" {
				at = 1
			}
			for _, r := range done.before.tables[t] {
				names[r[at].(string)] = true
			}
			if t == "ai_labels" {
				continue
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+t+" WHERE "+within("label"), withinArgs(label)...); err != nil { // #nosec G202 -- fixed names
				return err
			}
		}
		for _, p := range done.before.placed {
			names[p.category] = true
		}
		for name := range names {
			if _, err := tx.ExecContext(ctx, `INSERT INTO ai_labels (label, made_at, refused_at) VALUES (?1, 0, ?2)
				ON CONFLICT DO UPDATE SET kept_at = 0, refused_at = ?2`, name, now.Unix()); err != nil {
				return err
			}
		}
		// #nosec G202 -- a fixed condition
		if _, err := tx.ExecContext(ctx, "UPDATE memory SET category = '', placed_by = '', ordered_at = ? WHERE "+within("category"),
			append([]any{now.Unix()}, withinArgs(label)...)...); err != nil {
			return err
		}
		err := done.before.changeRules(ctx, tx, func(acts []Action) ([]Action, bool) {
			next := slices.DeleteFunc(slices.Clone(acts), func(a Action) bool { return a.Do == "label" && isWithin(a.Label, label) })
			if len(next) == 0 {
				return acts, true
			}
			return next, false
		})
		if err != nil {
			return err
		}
		stays := func(l string) (string, bool) { return l, !isWithin(l, label) }
		if err := done.before.changeFronts(ctx, tx, stays); err != nil {
			return err
		}
		if err := done.before.changePins(ctx, tx, stays); err != nil {
			return err
		}
		done.after, err = shapeOf(ctx, tx, label)
		return err
	})
}

// Reshape takes a change to collections back. What was filed in them since stays as it is now.
func (s *Store) Reshape(ctx context.Context, was *Shaped) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, t := range labelTables {
			before, after := was.before.tables[t], was.after.tables[t]
			cols := labelColumns[t][:keysOf(t)]
			had, has := rowSet(before), rowSet(after)
			for _, r := range after {
				if had[rowKey(r)] {
					continue
				}
				// #nosec G202 -- the names of tables and columns above
				if _, err := tx.ExecContext(ctx, "DELETE FROM "+t+" WHERE "+strings.Join(cols, " = ? AND ")+" = ?", r[:len(cols)]...); err != nil {
					return err
				}
			}
			for _, r := range before {
				if has[rowKey(r)] {
					continue
				}
				if err := insertRow(ctx, tx, t, r); err != nil {
					return err
				}
			}
		}
		now := map[int64]string{}
		for _, p := range was.after.placed {
			now[p.kept] = p.category
		}
		for _, p := range was.before.placed {
			if at := now[p.kept]; at != p.category {
				// Not one the person placed elsewhere meanwhile.
				if _, err := tx.ExecContext(ctx, "UPDATE memory SET category = ?, placed_by = ? WHERE id = ? AND category = ?", p.category, p.by, p.kept, at); err != nil {
					return err
				}
			}
		}
		for id, r := range was.before.rules {
			if now, ok := was.after.rules[id]; ok && now != r {
				if _, err := tx.ExecContext(ctx, "UPDATE rules SET actions = ?, paused = ? WHERE id = ? AND actions = ?", r.acts, r.paused, id, now.acts); err != nil {
					return err
				}
			}
		}
		for id, draws := range was.before.fronts {
			if now, ok := was.after.fronts[id]; ok && now != draws {
				if _, err := tx.ExecContext(ctx, "UPDATE fronts SET draws = ? WHERE id = ? AND draws = ?", draws, id, now); err != nil {
					return err
				}
			}
		}
		if was.before.pins != was.after.pins {
			return setPins(ctx, tx, was.before.pins)
		}
		return nil
	})
}

func rowKey(r []any) string {
	k, _ := json.Marshal(r) // texts and numbers only
	return string(k)
}

func rowSet(rows [][]any) map[string]bool {
	set := make(map[string]bool, len(rows))
	for _, r := range rows {
		set[rowKey(r)] = true
	}
	return set
}

// labelWays are the place and the colour the person gave their collections.
func (s *Store) labelWays(ctx context.Context) (map[string]labelWay, error) {
	ways := map[string]labelWay{}
	return ways, s.each(ctx, func(scan func(...any) error) error {
		var l string
		var w labelWay
		err := scan(&l, &w.place, &w.hue)
		ways[l] = w
		return err
	}, "SELECT label, coalesce(place, 0), hue FROM collections")
}

type labelWay struct {
	place int
	hue   string
}

// inTree compares names of collections as a list shows them: what is below one comes right after it, and those beside
// each other in the person's order, then by name.
func inTree(ways map[string]labelWay) func(a, b string) int {
	return func(a, b string) int {
		x, y := append(parents(a), a), append(parents(b), b)
		for i := range min(len(x), len(y)) {
			if x[i] == y[i] {
				continue
			}
			p, q := ways[x[i]].place, ways[y[i]].place
			switch {
			case p == q:
				return byName(x[i], y[i])
			case p == 0:
				return 1
			case q == 0:
				return -1
			}
			return p - q
		}
		return len(x) - len(y)
	}
}

// Cover is what a collection shows of itself: the pictures and the titles of the last things in it, and how many it
// holds.
type Cover struct {
	Pictures []string `json:"pictures"`
	Titles   []string `json:"titles"`
	Holds    int      `json:"holds"`
}

const (
	coverPictures, coverTitles = 3, 3
	// coverLooks is how many of the last things in a collection are looked through for a picture.
	coverLooks = 12
)

// Cover reads the cover of a collection.
func (s *Store) Cover(ctx context.Context, label string) (Cover, error) {
	c := Cover{Pictures: []string{}, Titles: []string{}}
	in := "SELECT item_id, 0 AS kept, added_at AS at FROM item_labels WHERE " + within("label") +
		" UNION ALL SELECT item_id, id, kept_at FROM memory WHERE " + within("category")
	args := append(withinArgs(label), withinArgs(label)...)
	// An article that is filed in it twice, by hand and as kept, is one.
	one := "SELECT max(at) AS at, item_id, max(kept) AS kept FROM (" + in + ") GROUP BY iif(item_id > 0, item_id, -kept)"
	// #nosec G202 -- fixed conditions
	if err := s.rd.QueryRowContext(ctx, "SELECT count(*) FROM ("+one+")", args...).Scan(&c.Holds); err != nil {
		return c, err
	}
	// #nosec G202 -- as above
	err := s.each(ctx, func(scan func(...any) error) error {
		var title, picture string
		if err := scan(&title, &picture); err != nil {
			return err
		}
		if len(c.Titles) < coverTitles && title != "" {
			c.Titles = append(c.Titles, title)
		}
		if picture != "" && len(c.Pictures) < coverPictures && !slices.Contains(c.Pictures, picture) {
			c.Pictures = append(c.Pictures, picture)
		}
		return nil
	}, `SELECT coalesce(nullif(i.title, ''), m.title, ''), coalesce(i.picture, '') FROM (`+one+` ORDER BY at DESC, item_id DESC, kept DESC LIMIT ?) n
		LEFT JOIN items i ON i.id = n.item_id LEFT JOIN memory m ON m.id = n.kept ORDER BY n.at DESC, n.item_id DESC, n.kept DESC`, append(args, coverLooks)...)
	return c, err
}
