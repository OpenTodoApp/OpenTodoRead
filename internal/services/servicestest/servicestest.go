// Package servicestest has a Notion and a WebDAV folder for tests: they answer as their documentation says, and hold what
// they were given.
package servicestest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Page is a page of the pretend Notion.
type Page struct {
	ID         string
	Properties map[string]map[string]any // by column id
	Markdown   string
	Trash      bool
}

// Notion is a workspace called "Ada's notes" with the token "ntn_good" and a page "Reading" (p-reading).
type Notion struct {
	mu      sync.Mutex
	Pages   []*Page
	Columns map[string]string // name to id
	Gone    bool              // the database is in the trash
	// Lose drops the answer to the next page made; Say answers the next request to make a page with this status.
	Lose bool
	Say  int
	// NoText refuses any page with this in its Markdown.
	NoText string
	Calls  []string
	Parent map[string]any
	URL    string
}

// NewNotion starts one.
func NewNotion(t *testing.T) *Notion {
	n := &Notion{}
	srv := httptest.NewServer(http.HandlerFunc(n.serve))
	t.Cleanup(srv.Close)
	n.URL = srv.URL
	return n
}

// Do changes it, or reads it, while no request is answered.
func (n *Notion) Do(f func()) {
	n.mu.Lock()
	defer n.mu.Unlock()
	f()
}

func (n *Notion) serve(w http.ResponseWriter, r *http.Request) {
	n.mu.Lock()
	defer n.mu.Unlock()
	answer := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	no := func(status int, code, message string) {
		answer(status, map[string]any{"object": "error", "status": status, "code": code, "message": message})
	}
	n.Calls = append(n.Calls, r.Method+" "+r.URL.Path)
	switch {
	case r.Header.Get("Authorization") != "Bearer ntn_good":
		no(401, "unauthorized", "API token is invalid.")
		return
	case r.Header.Get("Notion-Version") != "2026-12-01":
		no(400, "missing_version", "Notion-Version")
		return
	}
	var in struct {
		Parent     map[string]any            `json:"parent"`
		Properties map[string]map[string]any `json:"properties"`
		Markdown   *string                   `json:"markdown"`
		Version    string                    `json:"markdown_version"`
		Initial    struct {
			Properties map[string]map[string]any `json:"properties"`
		} `json:"initial_data_source"`
		Type    string `json:"type"`
		Replace struct {
			New string `json:"new_str"`
		} `json:"replace_content"`
		Insert struct {
			Content string `json:"content"`
		} `json:"insert_content"`
		Filter struct {
			Property any               `json:"property"`
			URL      map[string]string `json:"url"`
		} `json:"filter"`
	}
	if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
		if len(raw) > 500_000 {
			no(400, "validation_error", "body too large")
			return
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			no(400, "invalid_json", err.Error())
			return
		}
	}
	unknown := func() bool {
		for id := range in.Properties {
			known := false
			for _, c := range n.Columns {
				known = known || c == id
			}
			if !known {
				no(400, "validation_error", id+" is not a property that exists.")
				return true
			}
		}
		return false
	}
	path := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch at := r.Method + " " + path[1]; {
	case at == "GET users":
		answer(200, map[string]any{"object": "user", "bot": map[string]any{"workspace_name": "Ada's notes", "owner": map[string]string{"type": "user"}}})
	case at == "POST search":
		title := func(s string) any {
			return map[string]any{"title": map[string]any{"id": "title", "type": "title", "title": []any{map[string]string{"plain_text": s}}}}
		}
		answer(200, map[string]any{"results": []any{
			map[string]any{"object": "page", "id": "p-reading", "parent": map[string]string{"type": "workspace"}, "properties": title("Reading")},
			map[string]any{"object": "page", "id": "p-row", "parent": map[string]string{"type": "data_source_id"}, "properties": title("A row")},
		}})
	case at == "POST databases":
		if in.Parent["type"] == "page_id" && in.Parent["page_id"] != "p-reading" {
			no(404, "object_not_found", "Could not find page.")
			return
		}
		n.Parent, n.Columns, n.Gone, n.Pages = in.Parent, map[string]string{}, false, nil
		i := 0
		for name, p := range in.Initial.Properties {
			if i++; p["type"] == "title" {
				n.Columns[name] = "title"
			} else {
				n.Columns[name] = fmt.Sprintf("c%%3%d", i)
			}
		}
		answer(200, map[string]any{"object": "database", "id": "d1", "url": "https://www.notion.so/d1", "data_sources": []any{map[string]string{"id": "s1", "name": "OpenTodo Read"}}})
	case at == "GET data_sources":
		if path[2] != "s1" || n.Columns == nil {
			no(404, "object_not_found", "Could not find data source.")
			return
		}
		properties := map[string]any{}
		for name, id := range n.Columns {
			properties[name] = map[string]string{"id": id, "name": name}
		}
		answer(200, map[string]any{"object": "data_source", "id": "s1", "in_trash": n.Gone, "properties": properties})
	case at == "POST data_sources": // query
		out := []any{}
		for _, p := range n.Pages {
			if id, _ := in.Filter.Property.(string); !p.Trash && p.Properties[id]["url"] == in.Filter.URL["equals"] {
				out = append(out, map[string]string{"object": "page", "id": p.ID})
			}
		}
		answer(200, map[string]any{"results": out})
	case at == "POST pages":
		if n.Say != 0 {
			no(n.Say, "said", "Not now.")
			n.Say = 0
			return
		}
		if unknown() {
			return
		}
		if in.Version != "v2" || in.Markdown == nil || (n.NoText != "" && strings.Contains(*in.Markdown, n.NoText)) {
			no(400, "validation_error", "The markdown could not be parsed.")
			return
		}
		p := &Page{ID: fmt.Sprintf("page%d", len(n.Pages)+1), Properties: in.Properties, Markdown: *in.Markdown}
		n.Pages = append(n.Pages, p)
		if n.Lose {
			n.Lose = false
			no(503, "service_unavailable", "The change was saved, but the response could not be built in time.")
			return
		}
		answer(200, map[string]string{"object": "page", "id": p.ID})
	case path[1] == "pages":
		var p *Page
		for _, x := range n.Pages {
			if x.ID == path[2] {
				p = x
			}
		}
		if p == nil {
			no(404, "object_not_found", "Could not find page.")
			return
		}
		if r.Method == "PATCH" && len(path) == 3 {
			if unknown() {
				return
			}
			for id, v := range in.Properties {
				p.Properties[id] = v
			}
		}
		if r.Method == "PATCH" && len(path) == 4 {
			switch in.Type {
			case "replace_content":
				p.Markdown = in.Replace.New
			case "insert_content":
				p.Markdown += "\n\n" + in.Insert.Content
			}
		}
		if len(path) == 4 {
			answer(200, map[string]any{"object": "page_markdown", "id": p.ID, "markdown": strings.TrimSpace(p.Markdown)})
			return
		}
		answer(200, map[string]any{"object": "page", "id": p.ID, "in_trash": p.Trash})
	default:
		no(400, "invalid_request_url", "Invalid request URL")
	}
}

// Folder is a WebDAV server with the name "ada" and the password "app-pass", whose folder is at URL + "/dav/Read".
type Folder struct {
	mu    sync.Mutex
	Files map[string]string
	Dirs  map[string]bool
	Lose  bool // drops the answer to the next file written
	URL   string
}

// NewFolder starts one, with the folder /dav.
func NewFolder(t *testing.T) *Folder {
	f := &Folder{Files: map[string]string{}, Dirs: map[string]bool{"/dav/": true}}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	f.URL = srv.URL
	return f
}

// Do changes it, or reads it, while no request is answered.
func (f *Folder) Do(do func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	do()
}

func (f *Folder) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if name, password, _ := r.BasicAuth(); name != "ada" || password != "app-pass" {
		w.WriteHeader(401)
		return
	}
	path := r.URL.Path
	text, there := f.Files[path]
	tag := func() string {
		return fmt.Sprintf("%q", fmt.Sprintf("%x-%d", len(f.Files[path]), strings.Count(f.Files[path], "e")))
	}
	switch r.Method {
	case "PROPFIND":
		if !f.Dirs[path] {
			w.WriteHeader(404)
			return
		}
		w.WriteHeader(207)
	case "MKCOL":
		if !f.Dirs[path[:strings.LastIndex(strings.TrimRight(path, "/"), "/")+1]] {
			w.WriteHeader(409)
			return
		}
		f.Dirs[path] = true
		w.WriteHeader(201)
	case "GET":
		if !there {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("ETag", tag())
		_, _ = io.WriteString(w, text)
	case "PUT":
		if (there && r.Header.Get("If-None-Match") == "*") || (r.Header.Get("If-Match") != "" && r.Header.Get("If-Match") != tag()) {
			w.WriteHeader(412)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		f.Files[path] = string(raw)
		if f.Lose {
			f.Lose = false
			w.WriteHeader(504)
			return
		}
		w.WriteHeader(201)
	default:
		w.WriteHeader(405)
	}
}
