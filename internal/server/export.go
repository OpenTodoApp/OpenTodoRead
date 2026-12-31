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

	"github.com/OpenTodoApp/OpenTodoRead/internal/services"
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
	var since int64
	if q := r.URL.Query().Get("since"); q != "" {
		var err error
		if since, err = strconv.ParseInt(q, 10, 64); err != nil || since < 0 {
			return errUnclear
		}
	}
	day := s.Now().UTC().Format("2006-01-02")
	switch r.URL.Query().Get("format") {
	case "", "json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="read-memory-`+day+`.json"`)
		return s.exportJSON(r.Context(), w, since)
	case "markdown":
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="read-memory-`+day+`.zip"`)
		return s.exportMarkdown(r.Context(), w, since)
	default:
		return errExportFormat
	}
}

// exportState says where an export stops, so that the next one, asked with cursor as since, has only what changed, and
// what is no longer kept since the cursor this one was asked with.
type exportState struct {
	Cursor int64   `json:"cursor"`
	Gone   []int64 `json:"gone"`
}

func (s *Server) exportState(ctx context.Context, since int64) (st exportState, err error) {
	if st.Cursor, err = s.Store.MemoryCursor(ctx); err != nil || since == 0 {
		st.Gone = []int64{}
		return st, err
	}
	st.Gone, err = s.Store.MemoryGone(ctx, since)
	return st, err
}

// exportJSON writes {"format", "version", "exportedAt", "cursor", "gone", "kept": [...]}, one thing at a
// time.
func (s *Server) exportJSON(ctx context.Context, w http.ResponseWriter, since int64) error {
	st, err := s.exportState(ctx, since)
	if err != nil {
		return err
	}
	head, err := json.Marshal(map[string]any{"format": exportFormat, "version": 1, "exportedAt": s.Now().UTC().Format(time.RFC3339),
		"cursor": st.Cursor, "gone": st.Gone})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s,\"kept\":[", head[:len(head)-1]); err != nil {
		return nil // the reader went away; nothing can be said to them
	}
	first := true
	_, err = s.Store.ExportMemory(ctx, since, 0, 0, func(e store.Exported) error {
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
	_, _ = fmt.Fprint(w, "]}\n")
	return nil
}

// exportMarkdown writes a zip: memory/<category>/<date> <title>.md for each thing, front matter first; then
// changes.json with the exportState.
func (s *Server) exportMarkdown(ctx context.Context, w http.ResponseWriter, since int64) error {
	st, err := s.exportState(ctx, since)
	if err != nil {
		return err
	}
	z := zip.NewWriter(w)
	_, err = s.Store.ExportMemory(ctx, since, 0, 0, func(e store.Exported) error {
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
	if f, err := z.Create("changes.json"); err == nil {
		_ = json.NewEncoder(f).Encode(st) // a zip cut short says so when it is closed
	}
	if err := z.Close(); err != nil {
		s.Log.Debug("export not sent", "error", err)
	}
	return nil
}

// markdownPath is where a kept thing goes in the zip: its category, or else the first of its collections, as folders, then its date, title and id. Every
// part is made of letters, digits, spaces and a few marks, so no name can climb out of the folder.
func markdownPath(e store.Exported) string {
	parts, place := []string{"memory"}, e.Category
	if place == "" && len(e.Collections) > 0 {
		place = e.Collections[0]
	}
	for _, c := range strings.Split(place, "/") {
		if c = services.SafeName(c, 60); c != "" {
			parts = append(parts, c)
		}
	}
	if len(parts) == 1 {
		parts = append(parts, "Not placed")
	}
	title := services.SafeName(e.Title, 80)
	if title == "" {
		title = "Untitled"
	}
	return strings.Join(parts, "/") + "/" + e.KeptAt.UTC().Format("2006-01-02") + " " + title + " (" + strconv.FormatInt(e.ID, 10) + ").md"
}

// markdownOf is a kept thing as a Markdown file, its text a paragraph a line.
func markdownOf(e store.Exported) string {
	t := thingOf(e, "")
	var b strings.Builder
	for _, p := range strings.Split(e.Text, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			b.WriteString(p + "\n\n")
		}
	}
	t.Text = strings.TrimSpace(b.String())
	return services.File(t)
}
