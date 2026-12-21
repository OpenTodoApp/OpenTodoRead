package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func TestExportMemory(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/memory/export", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	first := items[0].(map[string]any)
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": first["id"], "category": "Tecnologia/Database"})["kept"].(map[string]any)
	b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": items[1].(map[string]any)["id"]})
	quote := strings.Join(strings.Fields(first["summary"].(string))[:3], " ")
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept["id"]), map[string]any{"quote": quote, "at": 0, "note": "why it matters"})
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/memory/%v", kept["id"]), map[string]any{"note": "read again in spring"})

	// JSON: one file, every thing with its text, note and highlights.
	w, _ := b.call("GET", "/api/v1/memory/export", nil)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), "read-memory-") {
		t.Fatalf("json: %d %v", w.Code, w.Header())
	}
	var out struct {
		Format string
		Kept   []store.Exported
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("json: %v: %s", err, w.Body)
	}
	if out.Format != exportFormat || len(out.Kept) != 2 || out.Kept[0].Text == "" || out.Kept[0].Content == "" ||
		len(out.Kept[0].Marks) != 1 || out.Kept[0].Marks[0].Note != "why it matters" || out.Kept[0].Note != "read again in spring" {
		t.Fatalf("json export: %+v", out)
	}

	// Markdown: a zip of files by category, each with front matter, the note, the highlights and the text.
	w, _ = b.call("GET", "/api/v1/memory/export?format=markdown", nil)
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil || len(z.File) != 2 {
		t.Fatalf("zip: %v %d", err, len(z.File))
	}
	names := map[string]string{}
	for _, f := range z.File {
		r, _ := f.Open()
		body, _ := io.ReadAll(r)
		names[f.Name] = string(body)
		if strings.Contains(f.Name, "..") || !strings.HasPrefix(f.Name, "memory/") || !strings.HasSuffix(f.Name, ".md") {
			t.Fatalf("a name out of place: %q", f.Name)
		}
	}
	var md string
	for name, body := range names {
		if strings.HasPrefix(name, "memory/Tecnologia/Database/") {
			md = body
		}
	}
	for _, want := range []string{"---\ntitle: ", "category: \"Tecnologia/Database\"", "> **Note:** read again in spring", "## Highlights", "> " + quote, "why it matters", "## Text"} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown lacks %q:\n%s\n(files %v)", want, md, func() []string {
				var n []string
				for k := range names {
					n = append(n, k)
				}
				return n
			}())
		}
	}
	b.must(400, "GET", "/api/v1/memory/export?format=pdf", nil)

	// An agent pages through it; another person's export is their own.
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)
	agent := &browser{t: t, s: s, token: secret}
	page, isErr := tool(t, agent, "export_memory", map[string]any{"limit": 1})
	if isErr || len(page["kept"].([]any)) != 1 || page["next"] == nil {
		t.Fatalf("first page: %v", page)
	}
	rest, _ := tool(t, agent, "export_memory", map[string]any{"after": page["next"], "limit": 1})
	if len(rest["kept"].([]any)) != 1 || rest["kept"].([]any)[0].(map[string]any)["id"] == page["kept"].([]any)[0].(map[string]any)["id"] {
		t.Fatalf("second page: %v", rest)
	}
	link := b.must(201, "POST", "/api/v1/invites", nil)["link"].(string)
	other := &browser{t: t, s: s}
	other.must(200, "POST", "/api/v1/join", map[string]string{"invite": link[strings.LastIndex(link, "/")+1:], "email": "b@example.com", "name": "B", "password": "a long password"})
	w, _ = other.call("GET", "/api/v1/memory/export", nil)
	if !strings.Contains(w.Body.String(), `"kept":[]`) {
		t.Fatalf("another person's export: %s", w.Body)
	}
}

func TestMarkdownPathsStayInTheirFolder(t *testing.T) {
	for _, c := range []struct{ category, title string }{{"../../etc", "passwd"}, {"a/..", ".."}, {"", "/abs"}, {"C:\\x", "a\x00b"}} {
		p := markdownPath(store.Exported{Kept: store.Kept{ID: 1, Category: c.category, Title: c.title}})
		if strings.Contains(p, "..") || strings.ContainsAny(p, "\\\x00:") || !strings.HasPrefix(p, "memory/") {
			t.Errorf("%q %q: %q", c.category, c.title, p)
		}
	}
}
