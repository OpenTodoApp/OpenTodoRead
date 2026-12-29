package services

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// NotionAPI is where Notion answers.
const NotionAPI = "https://api.notion.com"

const (
	notionVersion = "2026-12-01"
	// notionPace is the time between two requests: Notion allows three a second.
	notionPace = 350 * time.Millisecond
	// notionText is the most bytes of an article's text in a page: a request may have 500 KB.
	notionText = 300_000
	// Workspace, in place of a page, puts the database among the person's private pages.
	Workspace = "workspace"
)

// Database is where things go in Notion: the database Read made, and its columns by what they hold.
type Database struct {
	ID     string `json:"id"`
	Source string `json:"source"` // the data source: what holds the pages
	URL    string `json:"url"`
	// Columns are the ids of the columns Read made, which a new name does not change.
	Columns map[string]string `json:"columns"`
}

// Notion is a workspace, as one token sees it.
type Notion struct {
	Out   *outbound.Client
	Base  string // NotionAPI, or a test's
	Token string
	DB    Database
	Words Words
	Pace  time.Duration // zero: notionPace

	last time.Time
	// there are the columns that still are, by id; filled by Ready.
	there map[string]bool
}

// Page is a page the database can go in.
type Page struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type richText []struct {
	Plain string `json:"plain_text"`
}

func (r richText) String() string {
	var b strings.Builder
	for _, t := range r {
		b.WriteString(t.Plain)
	}
	return strings.TrimSpace(b.String())
}

// Account is the workspace of the token, and the pages the person can choose: first, for a token of their own, their
// private pages (Workspace).
func (n *Notion) Account(ctx context.Context) (name string, pages []Page, err error) {
	var me struct {
		Bot struct {
			Workspace *string `json:"workspace_name"`
			Owner     struct {
				Type string `json:"type"`
			} `json:"owner"`
		} `json:"bot"`
	}
	if err := n.do(ctx, http.MethodGet, "/v1/users/me", nil, &me); err != nil {
		return "", nil, err
	}
	name = "Notion"
	if me.Bot.Workspace != nil && *me.Bot.Workspace != "" {
		name = *me.Bot.Workspace
	}
	pages = []Page{}
	if me.Bot.Owner.Type == "user" {
		pages = append(pages, Page{ID: Workspace})
	}
	var found struct {
		Results []struct {
			ID     string `json:"id"`
			Parent struct {
				Type string `json:"type"`
			} `json:"parent"`
			Trash      bool `json:"in_trash"`
			Properties map[string]struct {
				Type  string   `json:"type"`
				Title richText `json:"title"`
			} `json:"properties"`
		} `json:"results"`
	}
	if err := n.do(ctx, http.MethodPost, "/v1/search", map[string]any{
		"filter": map[string]string{"property": "object", "value": "page"}, "page_size": 100,
		"sort": map[string]string{"timestamp": "last_edited_time", "direction": "descending"},
	}, &found); err != nil {
		return "", nil, err
	}
	for _, p := range found.Results {
		if p.Trash || p.Parent.Type == "data_source_id" || p.Parent.Type == "database_id" { // a row of a database
			continue
		}
		page := Page{ID: p.ID}
		for _, v := range p.Properties {
			if v.Type == "title" {
				page.Title = clip(v.Title.String(), 120)
			}
		}
		if page.Title != "" {
			pages = append(pages, page)
		}
	}
	return name, pages, nil
}

// The columns, by what they hold.
const (
	colTitle, colURL, colRead, colAuthor, colSource        = "title", "url", "read", "author", "source"
	colCategory, colKept, colPublished, colMarks    string = "category", "kept", "published", "marks"
)

// Make makes the database in a page, and gives where it is.
func (n *Notion) Make(ctx context.Context, page string) (Database, error) {
	w := n.Words
	empty := map[string]any{}
	columns := []struct{ is, name, kind string }{{colTitle, w.Title, "title"}, {colSource, w.Source, "select"},
		{colAuthor, w.Author, "rich_text"}, {colCategory, w.Category, "select"}, {colMarks, w.HowManyMarks, "number"},
		{colKept, w.Kept, "date"}, {colPublished, w.Published, "date"}, {colURL, w.Address, "url"}, {colRead, w.Read, "url"}}
	properties := map[string]any{}
	for _, c := range columns {
		properties[c.name] = map[string]any{"type": c.kind, c.kind: empty}
	}
	parent := map[string]any{"type": "page_id", "page_id": page}
	if page == Workspace {
		parent = map[string]any{"type": "workspace", "workspace": true}
	}
	var made struct {
		ID      string `json:"id"`
		URL     string `json:"url"`
		Sources []struct {
			ID string `json:"id"`
		} `json:"data_sources"`
	}
	if err := n.do(ctx, http.MethodPost, "/v1/databases", map[string]any{"parent": parent,
		"title":               text(w.Name),
		"initial_data_source": map[string]any{"properties": properties}}, &made); errors.Is(err, errNone) {
		return Database{}, ErrPlace
	} else if err != nil {
		return Database{}, err
	}
	if len(made.Sources) == 0 {
		return Database{}, errors.New("no data source in the answer")
	}
	db := Database{ID: made.ID, Source: made.Sources[0].ID, URL: made.URL, Columns: map[string]string{}}
	got, err := n.columns(ctx, db.Source)
	if err != nil {
		return db, err
	}
	for _, c := range columns {
		db.Columns[c.is] = got[c.name]
	}
	return db, nil
}

// columns are the ids of a data source's columns, by name.
func (n *Notion) columns(ctx context.Context, source string) (map[string]string, error) {
	var got struct {
		Trash      bool `json:"in_trash"`
		Properties map[string]struct {
			ID string `json:"id"`
		} `json:"properties"`
	}
	err := n.do(ctx, http.MethodGet, "/v1/data_sources/"+url.PathEscape(source), nil, &got)
	if errors.Is(err, errNone) || (err == nil && got.Trash) {
		return nil, ErrPlace
	} else if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for name, p := range got.Properties {
		out[name] = p.ID
	}
	return out, nil
}

// Ready implements Service.
func (n *Notion) Ready(ctx context.Context) error {
	got, err := n.columns(ctx, n.DB.Source)
	if err != nil {
		return err
	}
	n.there = map[string]bool{}
	for _, id := range got {
		n.there[id] = true
	}
	return nil
}

// Put implements Service.
func (n *Notion) Put(ctx context.Context, t Thing, was *Sent) (Sent, error) {
	if len(t.Text) > notionText {
		cut := strings.LastIndex(t.Text[:notionText], "\n\n")
		t.Text = strings.ToValidUTF8(t.Text[:max(cut, 0)], "")
	}
	out, err := n.put(ctx, t, was)
	var no *Refused
	if errors.As(err, &no) && t.Text != "" {
		t.Text = "" // a text Notion does not take: the highlights and the link go without it
		return n.put(ctx, t, was)
	}
	return out, err
}

func (n *Notion) put(ctx context.Context, t Thing, was *Sent) (Sent, error) {
	if was != nil && was.Ref == "" { // its answer was lost
		ref, err := n.find(ctx, t)
		if err != nil {
			return Sent{}, err
		}
		if ref != "" {
			return n.stamped(ctx, ref, t)
		}
	}
	if was == nil || was.Ref == "" {
		var made struct {
			ID string `json:"id"`
		}
		if err := n.do(ctx, http.MethodPost, "/v1/pages", map[string]any{
			"parent":     map[string]any{"type": "data_source_id", "data_source_id": n.DB.Source},
			"properties": n.properties(t), "markdown": n.body(t), "markdown_version": "v2",
		}, &made); errors.Is(err, errNone) {
			return Sent{}, ErrPlace
		} else if err != nil {
			return Sent{}, err
		}
		return n.stamped(ctx, made.ID, t)
	}

	var page struct {
		Trash bool `json:"in_trash"`
	}
	at := "/v1/pages/" + url.PathEscape(was.Ref)
	if err := n.do(ctx, http.MethodGet, at, nil, &page); errors.Is(err, errNone) || (err == nil && page.Trash) {
		return *was, ErrRemoved
	} else if err != nil {
		return *was, err
	}
	stamp, err := n.stamp(ctx, was.Ref)
	if err != nil {
		return *was, err
	}
	if err := n.do(ctx, http.MethodPatch, at, map[string]any{"properties": n.properties(t)}, nil); err != nil {
		return *was, err
	}
	if stamp == was.Stamp {
		if err := n.do(ctx, http.MethodPatch, at+"/markdown", map[string]any{"type": "replace_content", "markdown_version": "v2",
			"replace_content": map[string]any{"new_str": n.body(t)}}, nil); err != nil {
			return *was, err
		}
		return n.stamped(ctx, was.Ref, t)
	}
	if more := unsent(t, *was); len(more) > 0 {
		if err := n.do(ctx, http.MethodPatch, at+"/markdown", map[string]any{"type": "insert_content", "markdown_version": "v2",
			"insert_content": map[string]any{"content": highlights(more, content.MarkdownLines), "position": map[string]string{"type": "end"}}}, nil); err != nil {
			return *was, err
		}
	}
	return Sent{Ref: was.Ref, Marks: t.marks()}, nil // the person's own from now on
}

// Forgotten implements Service: the page stays.
func (n *Notion) Forgotten(context.Context, int64) error { return nil }

func (n *Notion) body(t Thing) string {
	return strings.TrimSpace(body(t, n.Words, content.MarkdownLines))
}

// stamped is a page as Read has just left it. When it cannot be read again its stamp is empty, so that it is only added to.
func (n *Notion) stamped(ctx context.Context, ref string, t Thing) (Sent, error) {
	stamp, err := n.stamp(ctx, ref)
	if err != nil {
		select {
		case <-ctx.Done():
		case <-time.After(6 * cmp.Or(n.Pace, notionPace)):
			stamp, _ = n.stamp(ctx, ref)
		}
	}
	return Sent{Ref: ref, Stamp: stamp, Marks: t.marks()}, nil
}

// query is what follows the ? of an address: that of a file changes each time Notion is asked.
var query = regexp.MustCompile(`(https?://[^\s?)"<>]+)\?[^\s)"<>]*`)

func (n *Notion) stamp(ctx context.Context, ref string) (string, error) {
	var got struct {
		Markdown string `json:"markdown"`
	}
	if err := n.do(ctx, http.MethodGet, "/v1/pages/"+url.PathEscape(ref)+"/markdown?markdown_version=v2", nil, &got); err != nil {
		return "", err
	}
	return sum(query.ReplaceAllString(got.Markdown, "$1")), nil
}

// find is the page of a thing already in the database, by its link to Read; "" when there is none.
func (n *Notion) find(ctx context.Context, t Thing) (string, error) {
	col := n.DB.Columns[colRead]
	if !n.there[col] {
		return "", nil
	}
	var got struct {
		Results []struct {
			ID string `json:"id"`
		} `json:"results"`
	}
	if err := n.do(ctx, http.MethodPost, "/v1/data_sources/"+url.PathEscape(n.DB.Source)+"/query", map[string]any{"page_size": 1,
		"filter": map[string]any{"property": col, "url": map[string]string{"equals": t.Read}}}, &got); err != nil {
		return "", err
	}
	if len(got.Results) == 0 {
		return "", nil
	}
	return got.Results[0].ID, nil
}

// properties are the values of the columns that are still there.
func (n *Notion) properties(t Thing) map[string]any {
	link := func(s string) any {
		if s == "" || len(s) > 2000 {
			return nil
		}
		return s
	}
	choice := func(s string) any { // an option has no comma and at most 100 characters
		if s = strings.TrimSpace(clip(strings.ReplaceAll(s, ",", " "), 100)); s == "" {
			return nil
		}
		return map[string]string{"name": s}
	}
	day := func(at time.Time) any {
		if at.IsZero() {
			return nil
		}
		return map[string]string{"start": at.UTC().Format(time.RFC3339)}
	}
	title := t.Title
	if strings.TrimSpace(title) == "" {
		title = t.URL
	}
	out := map[string]any{}
	for is, v := range map[string]map[string]any{
		colTitle: {"title": text(title)}, colURL: {"url": link(t.URL)}, colRead: {"url": link(t.Read)},
		colAuthor: {"rich_text": text(t.Author)}, colSource: {"select": choice(t.Source)}, colCategory: {"select": choice(t.Category)},
		colKept: {"date": day(t.KeptAt)}, colPublished: {"date": day(t.Published)}, colMarks: {"number": len(t.Highlights)},
	} {
		if id := n.DB.Columns[is]; id != "" && n.there[id] {
			out[id] = v
		}
	}
	return out
}

func text(s string) []any {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return []any{}
	}
	return []any{map[string]any{"type": "text", "text": map[string]string{"content": clip(s, 1900)}}}
}

// errNone is Notion's 404: not there, or not for this token.
var errNone = errors.New("not found")

func (n *Notion) do(ctx context.Context, method, path string, in, out any) error {
	if wait := time.Until(n.last.Add(cmp.Or(n.Pace, notionPace))); !n.last.IsZero() && wait > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
	n.last = time.Now()
	h := http.Header{"Authorization": {"Bearer " + n.Token}, "Notion-Version": {notionVersion}, "Accept": {"application/json"}}
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
		h.Set("Content-Type", "application/json")
	}
	a, err := n.Out.Send(ctx, method, n.Base+path, h, body, 16<<20)
	if err != nil {
		return err
	}
	if a.Status >= 200 && a.Status < 300 {
		if out == nil {
			return nil
		}
		return json.Unmarshal(a.Body, out)
	}
	var said struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(a.Body, &said)
	switch a.Status {
	case http.StatusUnauthorized:
		return ErrToken
	case http.StatusForbidden:
		return ErrRights
	case http.StatusNotFound:
		return errNone
	case http.StatusTooManyRequests, http.StatusConflict, 529:
		return ErrBusy
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge:
		return &Refused{clip(strings.Join(strings.Fields(said.Message), " "), 200)}
	}
	return fmt.Errorf("Notion answered %d %s", a.Status, clip(said.Code, 60))
}
