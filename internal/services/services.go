// Package services brings what a person keeps to the other services they connect: Notion, a folder of files on a WebDAV
// server, an address of their own. Each is reached only with what the person gave for it, and none is told more than the
// thing sent. Read adds and brings up to date what it wrote; it never writes over what the person changed there, and
// deletes nothing.
package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// The names of the services.
const (
	NotionName = "notion"
	FolderName = "folder"
	HookName   = "hook"
)

// Names lists them, in the order they are shown.
var Names = []string{NotionName, FolderName, HookName}

// What can go wrong with a whole service. Anything else is that it could not be reached.
var (
	ErrToken   = errors.New("the service refused the token or the password")
	ErrRights  = errors.New("the token may not write there")
	ErrAddress = errors.New("this is not an address of that service")
	ErrPlace   = errors.New("the place where things went is no longer there")
	ErrBusy    = errors.New("the service asks to wait")
)

// What can happen to one thing.
var (
	// ErrRemoved says that the person deleted it there.
	ErrRemoved = errors.New("deleted in the service")
)

// Refused is one thing the service does not take, and why, in its own words: the others may go.
type Refused struct{ Why string }

func (r *Refused) Error() string { return "refused: " + r.Why }

// Failed says that the service answered with an error of its own: it is down, or it trips on that one thing.
type Failed struct{ Status int }

func (f *Failed) Error() string { return fmt.Sprintf("answered %d", f.Status) }

// Highlight is a passage and the note beside it.
type Highlight struct {
	ID    int64  `json:"id"`
	Quote string `json:"quote"`
	Note  string `json:"note,omitempty"`
}

// Thing is what goes: something kept.
type Thing struct {
	ID         int64       `json:"id"`
	Title      string      `json:"title"`
	URL        string      `json:"url,omitempty"`
	Read       string      `json:"readUrl"` // its address in Read, which no other thing has
	Author     string      `json:"author,omitempty"`
	Source     string      `json:"source,omitempty"`
	Category   string      `json:"category,omitempty"`
	Published  time.Time   `json:"published,omitzero"`
	KeptAt     time.Time   `json:"keptAt"`
	Note       string      `json:"note,omitempty"`
	Highlights []Highlight `json:"highlights"`
	Text       string      `json:"text,omitempty"` // Markdown; empty when the person chose without
}

// Sum changes when what would be sent does.
func (t Thing) Sum() string {
	raw, _ := json.Marshal(t)
	return sum(string(raw))
}

func (t Thing) marks() []int64 {
	ids := []int64{}
	for _, h := range t.Highlights {
		ids = append(ids, h.ID)
	}
	return ids
}

// Sent is where a thing went, as Read remembers it.
type Sent struct {
	Ref string // the page's id, or the file's name; empty when its sending began and no answer came
	// Stamp is the hash of what was there after Read wrote it; empty once the person changed it.
	Stamp string
	Marks []int64 // the highlights that are there
}

// Service is one connected service.
type Service interface {
	// Ready says whether the place where things go is still there. A pass asks it first.
	Ready(ctx context.Context) error
	// Put sends a thing for the first time, or brings it up to date where it went. was is nil the first time.
	Put(ctx context.Context, t Thing, was *Sent) (Sent, error)
	// Forgotten tells that a thing is no longer kept.
	Forgotten(ctx context.Context, id int64) error
}

// Words are those Read writes there, in the person's language.
type Words struct {
	Name, Note, Highlights, Text                                                  string
	Title, Address, Read, Author, Source, Category, Kept, Published, HowManyMarks string
}

// WordsIn are the words of a language: en, it or uk.
func WordsIn(lang string) Words {
	switch lang {
	case "it":
		return Words{"OpenTodo Read", "Nota", "Evidenziazioni", "Testo", "Titolo", "Indirizzo", "Apri in Read", "Autore", "Fonte", "Categoria",
			"Conservato", "Pubblicato", "Evidenziazioni"}
	case "uk":
		return Words{"OpenTodo Read", "Нотатка", "Виділення", "Текст", "Назва", "Адреса", "Відкрити в Read", "Автор", "Джерело", "Категорія",
			"Збережено", "Опубліковано", "Виділення"}
	}
	return Words{"OpenTodo Read", "Note", "Highlights", "Text", "Title", "Address", "Open in Read", "Author", "Source", "Category", "Kept",
		"Published", "Highlights"}
}

// body is the note, the highlights and the text as Markdown. esc writes what a person or an article said.
func body(t Thing, w Words, esc func(string) string) string {
	var b strings.Builder
	if t.Note != "" {
		b.WriteString(quoteBlock(esc(t.Note), "**"+w.Note+":** ") + "\n\n")
	}
	if len(t.Highlights) > 0 {
		b.WriteString("## " + w.Highlights + "\n\n" + highlights(t.Highlights, esc))
	}
	if t.Text != "" {
		b.WriteString("## " + w.Text + "\n\n" + t.Text + "\n\n")
	}
	return b.String()
}

func highlights(list []Highlight, esc func(string) string) string {
	var b strings.Builder
	for _, h := range list {
		b.WriteString(quoteBlock(esc(h.Quote), "") + "\n")
		if h.Note != "" {
			b.WriteString("\n" + esc(h.Note) + "\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// unsent are the highlights that did not go yet.
func unsent(t Thing, was Sent) (out []Highlight) {
	there := map[int64]bool{}
	for _, id := range was.Marks {
		there[id] = true
	}
	for _, h := range t.Highlights {
		if !there[h.ID] {
			out = append(out, h)
		}
	}
	return out
}

// File is a thing as a Markdown file: front matter (strings quoted as JSON, which YAML reads), then its body. The export
// writes the same.
func File(t Thing) string {
	var b strings.Builder
	q := func(s string) string { raw, _ := json.Marshal(s); return string(raw) }
	b.WriteString("---\n")
	fmt.Fprintf(&b, "title: %s\nurl: %s\n", q(t.Title), q(t.URL))
	if t.Author != "" {
		fmt.Fprintf(&b, "author: %s\n", q(t.Author))
	}
	fmt.Fprintf(&b, "source: %s\n", q(t.Source))
	if !t.Published.IsZero() {
		fmt.Fprintf(&b, "published: %s\n", t.Published.UTC().Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "kept: %s\n", t.KeptAt.UTC().Format(time.RFC3339))
	if t.Category != "" {
		fmt.Fprintf(&b, "category: %s\n", q(t.Category))
	}
	fmt.Fprintf(&b, "id: %d\n---\n\n# %s\n\n", t.ID, strings.Join(strings.Fields(t.Title), " "))
	b.WriteString(body(t, WordsIn("en"), func(s string) string { return s }))
	return b.String()
}

// FileName is the name of a thing's file: its day, title and id, in letters, digits, spaces and a few marks, so that no
// title can name another folder.
func FileName(t Thing) string {
	title := SafeName(t.Title, 80)
	if title == "" {
		title = "Untitled"
	}
	return fmt.Sprintf("%s %s (%d).md", t.KeptAt.UTC().Format(time.DateOnly), title, t.ID)
}

// SafeName is s as part of a file's name, at most most characters.
func SafeName(s string, most int) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == ' ', r == '-', r == '_', r == ',', r == '\'':
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if r := []rune(out); len(r) > most {
		out = strings.TrimSpace(string(r[:most]))
	}
	return out
}

func quoteBlock(s, lead string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i, l := range lines {
		if i == 0 {
			l = lead + l
		}
		lines[i] = "> " + strings.TrimSpace(l)
	}
	return strings.Join(lines, "\n")
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func clip(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most])
	}
	return s
}
