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

	"github.com/OpenTodoApp/OpenTodoRead/internal/themes"
)

// MaxThemes is how many themes of their own a person keeps.
const MaxThemes = 20

// Modes are the ways to choose between light and dark: the device's own, or always one.
var Modes = []string{"system", "light", "dark"}

var (
	// ErrTheme is a mode or a theme that does not exist, or a theme of the other side.
	ErrTheme = errors.New("store: no such mode or theme for that side")
	// ErrAccent is an accent that is not a colour.
	ErrAccent = errors.New("store: not a colour")
	// ErrThemes says that there is no room for another theme.
	ErrThemes = errors.New("store: too many themes")
)

// Appearance is how the app looks. Light and Dark are builtin:ID, user:ID, or empty for OpenTodo's own look. Accent is
// #rrggbb, or empty for each theme's own.
type Appearance struct{ Mode, Light, Dark, Accent string }

var anAccent = regexp.MustCompile(`^(#[0-9a-f]{6})?$`)

// OwnTheme is a theme the person added: its document as OpenTodo writes one, with its id here.
type OwnTheme struct {
	themes.Theme
	Doc json.RawMessage
}

// Appearance reads the mode, the theme of each side, and the person's own themes, oldest first.
func (s *Store) Appearance(ctx context.Context) (a Appearance, own []OwnTheme, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT theme_mode, theme_light, theme_dark, theme_accent FROM owner").Scan(&a.Mode, &a.Light, &a.Dark, &a.Accent)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	if err != nil {
		return a, nil, err
	}
	rows, err := s.rd.QueryContext(ctx, "SELECT id, doc FROM themes ORDER BY created_at, rowid")
	if err != nil {
		return a, nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return a, nil, err
		}
		t, err := ownTheme(id, []byte(raw))
		if err != nil {
			return a, nil, err
		}
		own = append(own, t)
	}
	return a, own, rows.Err()
}

func ownTheme(id string, raw []byte) (t OwnTheme, err error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return t, err
	}
	fields["id"], _ = json.Marshal(id)
	if t.Doc, err = json.Marshal(fields); err != nil {
		return t, err
	}
	return t, json.Unmarshal(t.Doc, &t.Theme)
}

// SetAppearance changes the mode, the theme of each side and the accent.
func (s *Store) SetAppearance(ctx context.Context, a Appearance) error {
	_, own, err := s.Appearance(ctx)
	if err != nil {
		return err
	}
	fits := func(choice *string, side string) bool {
		if *choice == "builtin:opentodo-"+side {
			*choice = ""
		}
		from, id, _ := strings.Cut(*choice, ":")
		is := func(t themes.Theme) bool { return t.ID == id && t.Kind == side }
		return *choice == "" || from == "builtin" && slices.ContainsFunc(themes.Builtin, is) ||
			from == "user" && slices.ContainsFunc(own, func(t OwnTheme) bool { return is(t.Theme) })
	}
	if !slices.Contains(Modes, a.Mode) || !fits(&a.Light, "light") || !fits(&a.Dark, "dark") {
		return ErrTheme
	}
	if a.Accent = strings.ToLower(a.Accent); !anAccent.MatchString(a.Accent) {
		return ErrAccent
	}
	return one(s.db.ExecContext(ctx, "UPDATE owner SET theme_mode = ?, theme_light = ?, theme_dark = ?, theme_accent = ?", a.Mode, a.Light, a.Dark, a.Accent))
}

// AddTheme keeps a theme document and returns its id here: the one it has already, when it is the same theme. The error
// is a *themes.Error when it is not a theme.
func (s *Store) AddTheme(ctx context.Context, doc []byte, now time.Time) (id string, err error) {
	if err := themes.Validate(doc); err != nil {
		return "", err
	}
	var fields map[string]any
	if err := json.Unmarshal(doc, &fields); err != nil {
		return "", err
	}
	delete(fields, "id") // it has the one given here
	delete(fields, "$schema")
	raw, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "SELECT id FROM themes WHERE doc = ?", string(raw)).Scan(&id)
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM themes").Scan(&n); err != nil {
			return err
		}
		if n >= MaxThemes {
			return ErrThemes
		}
		// Letters and digits only, as OpenTodo's ids.
		id = strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(NewID()))
		_, err = tx.ExecContext(ctx, "INSERT INTO themes (id, doc, created_at) VALUES (?, ?, ?)", id, string(raw), now.Unix())
		return err
	})
	return id, err
}

// RemoveTheme forgets a theme of the person's own; a side that used it goes back to OpenTodo's look.
func (s *Store) RemoveTheme(ctx context.Context, id string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := one(tx.ExecContext(ctx, "DELETE FROM themes WHERE id = ?", id)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE owner SET theme_light = CASE theme_light WHEN ?1 THEN '' ELSE theme_light END,
			theme_dark = CASE theme_dark WHEN ?1 THEN '' ELSE theme_dark END`, "user:"+id)
		return err
	})
}
