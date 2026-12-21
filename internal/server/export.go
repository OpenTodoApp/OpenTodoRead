package server

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Exporting the memory (OpenSpec: memory, "Exporting the memory"): everything a person kept, with its text,
// highlights and notes, as one JSON file or as Markdown files in a zip, one per thing, in folders by category. The
// project's principle is "full export, no lock-in"; OPML covers the sources, this the memory.

// exportFormat names the JSON export, for a program that reads it back.
const exportFormat = "opentodoread-memory"

var errExportFormat = &failure{http.StatusBadRequest, "format", "Choose format json or markdown."}

func (s *Server) exportRoutes() {
	s.handle("GET /api/v1/memory/export", signedIn, s.exportMemory)
}

func (s *Server) exportMemory(w http.ResponseWriter, r *http.Request, v *visitor) error {
	day := s.Now().UTC().Format("2006-01-02")
	switch r.URL.Query().Get("format") {
	case "", "json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="read-memory-`+day+`.json"`)
		return s.exportJSON(r.Context(), w)
	case "markdown":
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="read-memory-`+day+`.zip"`)
		return s.exportMarkdown(r.Context(), w)
	default:
		return errExportFormat
	}
}

// exportedQuestion is a question as an export gives it, with its steps.
type exportedQuestion struct {
	store.Question
	Steps []store.Step `json:"steps"`
}

func (s *Server) exportedQuestions(ctx context.Context) ([]exportedQuestion, error) {
	all, err := s.Store.Questions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]exportedQuestion, len(all))
	for i, q := range all {
		_, steps, err := s.Store.QuestionOne(ctx, q.ID)
		if err != nil {
			return nil, err
		}
		out[i] = exportedQuestion{q, steps}
	}
	return out, nil
}

// questionMarkdown is a question as Markdown: what the person thinks now, then how they got there.
func questionMarkdown(q exportedQuestion) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", oneLine(q.Question.Question))
	if q.Answer != "" {
		fmt.Fprintf(&b, "%s\n\n", q.Answer)
	}
	for _, st := range q.Steps {
		day := st.At.UTC().Format("2006-01-02")
		if st.Kept == nil {
			fmt.Fprintf(&b, "## %s\n\n%s\n\n", day, st.Text)
			continue
		}
		fmt.Fprintf(&b, "## %s: %s\n\n%s (%d)", day, oneLine(st.Kept.Title), st.Kept.Source, st.Kept.ID)
		if st.Bond != "" {
			fmt.Fprintf(&b, ", %s", st.Bond)
		}
		b.WriteString("\n\n")
		if st.Kept.Quote != "" {
			b.WriteString(quoteBlock(st.Kept.Quote, "") + "\n\n")
		}
		if st.Text != "" {
			b.WriteString(st.Text + "\n\n")
		}
	}
	return b.String()
}

// exportJSON writes {"format", "version", "exportedAt", "kept": [...], "questions": [...]}, one thing at a time.
func (s *Server) exportJSON(ctx context.Context, w http.ResponseWriter) error {
	head, err := json.Marshal(map[string]any{"format": exportFormat, "version": 1, "exportedAt": s.Now().UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s,\"kept\":[", head[:len(head)-1]); err != nil {
		return nil // the reader went away; nothing can be said to them
	}
	first := true
	_, err = s.Store.ExportMemory(ctx, 0, 0, func(e store.Exported) error {
		raw, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if !first {
			if _, err := w.Write([]byte(",")); err != nil {
				return err
			}
		}
		first = false
		_, err = w.Write(raw)
		return err
	})
	if err != nil {
		s.Log.Error("exporting the memory", "error", err) // the answer has started: it ends unfinished, as invalid JSON
		return nil
	}
	questions, err := s.exportedQuestions(ctx)
	if err != nil {
		s.Log.Error("exporting the questions", "error", err)
		return nil
	}
	raw, err := json.Marshal(questions)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "],\"questions\":%s}\n", raw)
	return nil
}

// exportMarkdown writes a zip: memory/<category>/<date> <title>.md for each thing, front matter first.
func (s *Server) exportMarkdown(ctx context.Context, w http.ResponseWriter) error {
	z := zip.NewWriter(w)
	_, err := s.Store.ExportMemory(ctx, 0, 0, func(e store.Exported) error {
		f, err := z.CreateHeader(&zip.FileHeader{Name: markdownPath(e), Method: zip.Deflate, Modified: e.KeptAt})
		if err != nil {
			return err
		}
		_, err = f.Write([]byte(markdownOf(e)))
		return err
	})
	if err != nil {
		s.Log.Error("exporting the memory", "error", err)
		return nil
	}
	questions, err := s.exportedQuestions(ctx)
	if err != nil {
		s.Log.Error("exporting the questions", "error", err)
		return nil
	}
	for _, q := range questions {
		f, err := z.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("questions/%s (%d).md", safeName(q.Question.Question, 80), q.ID),
			Method: zip.Deflate, Modified: q.ChangedAt})
		if err == nil {
			_, err = f.Write([]byte(questionMarkdown(q)))
		}
		if err != nil {
			s.Log.Debug("export not sent", "error", err)
			return nil
		}
	}
	if err := z.Close(); err != nil {
		s.Log.Debug("export not sent", "error", err)
	}
	return nil
}

// markdownPath is where a kept thing goes in the zip: its category as folders, then its date, title and id. Every
// part is made of letters, digits, spaces and a few marks, so no name can climb out of the folder.
func markdownPath(e store.Exported) string {
	parts := []string{"memory"}
	for _, c := range strings.Split(e.Category, "/") {
		if c = safeName(c, 60); c != "" {
			parts = append(parts, c)
		}
	}
	if len(parts) == 1 {
		parts = append(parts, "Not placed")
	}
	title := safeName(e.Title, 80)
	if title == "" {
		title = "Untitled"
	}
	return strings.Join(parts, "/") + "/" + e.KeptAt.UTC().Format("2006-01-02") + " " + title + " (" + strconv.FormatInt(e.ID, 10) + ").md"
}

func safeName(s string, most int) string {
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

// markdownOf is a kept thing as Markdown: front matter (strings quoted as JSON, which YAML reads), the note, the
// highlights with their notes, then the text.
func markdownOf(e store.Exported) string {
	var b strings.Builder
	q := func(s string) string { raw, _ := json.Marshal(s); return string(raw) }
	b.WriteString("---\n")
	fmt.Fprintf(&b, "title: %s\nurl: %s\n", q(e.Title), q(e.URL))
	if e.Author != "" {
		fmt.Fprintf(&b, "author: %s\n", q(e.Author))
	}
	fmt.Fprintf(&b, "source: %s\npublished: %s\nkept: %s\n", q(e.Source), e.Published.UTC().Format(time.RFC3339), e.KeptAt.UTC().Format(time.RFC3339))
	if e.Category != "" {
		fmt.Fprintf(&b, "category: %s\n", q(e.Category))
	}
	fmt.Fprintf(&b, "id: %d\n---\n\n# %s\n\n", e.ID, oneLine(e.Title))
	if e.Note != "" {
		fmt.Fprintf(&b, "%s\n\n", quoteBlock(e.Note, "**Note:** "))
	}
	if len(e.Marks) > 0 {
		b.WriteString("## Highlights\n\n")
		for _, m := range e.Marks {
			b.WriteString(quoteBlock(m.Quote, "") + "\n")
			if m.Note != "" {
				fmt.Fprintf(&b, "\n%s\n", m.Note)
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("## Text\n\n")
	for _, p := range strings.Split(e.Text, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			b.WriteString(p + "\n\n")
		}
	}
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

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
