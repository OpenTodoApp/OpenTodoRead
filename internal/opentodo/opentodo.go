// Package opentodo speaks to a person's own OpenTodo through its HTTP API (OpenTodo's docs/api.md), with an API token
// the person made there. It is a small client of the few routes Read needs: who the token is, the projects and labels
// to choose from, tasks (create, read, change, and those completed since a time) and the list of the person's apps.
package opentodo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// Provider names Read in the origin of the tasks it makes, so OpenTodo shows where they came from.
const Provider = "opentodo-read"

// Errors a person can act on.
var (
	ErrToken    = errors.New("OpenTodo refused the token")
	ErrReadOnly = errors.New("the token can only read: make one with full access, or an agent token with writes on")
	ErrAddress  = errors.New("this is not an OpenTodo address")
	ErrGone     = errors.New("the task is no longer in OpenTodo")
	ErrNoApps   = errors.New("this OpenTodo does not keep a list of apps yet")
)

// Client reaches one OpenTodo as one person.
type Client struct {
	base  string
	token string
	out   *outbound.Client
}

// New makes a client for the OpenTodo at address (its root, such as https://todo.example.com).
func New(out *outbound.Client, address, token string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return nil, ErrAddress
	}
	if err := out.Check(u); err != nil {
		return nil, err
	}
	u.Path, u.RawQuery, u.Fragment = strings.TrimRight(u.Path, "/"), "", ""
	return &Client{base: u.String(), token: strings.TrimSpace(token), out: out}, nil
}

// Base is the address as it is used.
func (c *Client) Base() string { return c.base }

// Origin says where a task came from: the article.
type Origin struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider,omitempty"`
	ID       string `json:"id,omitempty"`
	URL      string `json:"url,omitempty"`
	Title    string `json:"title,omitempty"`
}

// Due is a floating date.
type Due struct {
	Date string `json:"date"`
}

// Task is the part of an OpenTodo task Read reads or writes.
type Task struct {
	ID          string   `json:"id,omitempty"`
	Title       string   `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	ProjectID   *string  `json:"project_id,omitempty"`
	Labels      []string `json:"labels,omitempty"`
	Due         *Due     `json:"due,omitempty"`
	Origin      *Origin  `json:"origin,omitempty"`
	CompletedAt *int64   `json:"completed_at,omitempty"`
	DeletedAt   *int64   `json:"deleted_at,omitempty"`
}

// Named is a project or a label.
type Named struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Archived bool   `json:"archived,omitempty"`
	Deleted  *int64 `json:"deleted_at,omitempty"`
}

// Me says whose the token is, and refuses a token that cannot write.
func (c *Client) Me(ctx context.Context) (string, error) {
	var me struct {
		User struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"user"`
		Auth struct {
			Scope         string `json:"scope"`
			WritesAllowed *bool  `json:"writes_allowed"`
		} `json:"auth"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/me", nil, &me); err != nil {
		return "", err
	}
	if me.Auth.Scope == "read" || (me.Auth.Scope == "agent" && me.Auth.WritesAllowed != nil && !*me.Auth.WritesAllowed) {
		return "", ErrReadOnly
	}
	name := me.User.Name
	if name == "" {
		name = me.User.Email
	}
	if name == "" {
		return "", ErrAddress
	}
	return name, nil
}

// Projects lists the live projects.
func (c *Client) Projects(ctx context.Context) ([]Named, error) {
	var out struct {
		Projects []Named `json:"projects"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/projects", nil, &out)
	return live(out.Projects), err
}

// Labels lists the live labels.
func (c *Client) Labels(ctx context.Context) ([]Named, error) {
	var out struct {
		Labels []Named `json:"labels"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/labels", nil, &out)
	return live(out.Labels), err
}

func live(all []Named) []Named {
	out := []Named{}
	for _, n := range all {
		if n.Deleted == nil && !n.Archived {
			out = append(out, n)
		}
	}
	return out
}

// Create makes a task; key makes a repeated create (after a lost answer) make it once.
func (c *Client) Create(ctx context.Context, t Task, key string) (*Task, error) {
	var out Task
	return &out, c.send(ctx, http.MethodPost, "/api/v1/tasks", t, &out, key)
}

// Get reads a task; ErrGone when it was deleted.
func (c *Client) Get(ctx context.Context, id string) (*Task, error) {
	var out Task
	if err := c.do(ctx, http.MethodGet, "/api/v1/tasks/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	if out.DeletedAt != nil {
		return nil, ErrGone
	}
	return &out, nil
}

// Change writes the fields of t that are set.
func (c *Client) Change(ctx context.Context, id string, t Task) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/tasks/"+url.PathEscape(id), t, nil)
}

// Complete completes a task at a time.
func (c *Client) Complete(ctx context.Context, id string, at time.Time) error {
	ms := at.UnixMilli()
	return c.Change(ctx, id, Task{CompletedAt: &ms})
}

// CompletedSince lists the tasks completed at or after since.
func (c *Client) CompletedSince(ctx context.Context, since time.Time) ([]Task, error) {
	var out struct {
		Tasks []Task `json:"tasks"`
	}
	q := url.Values{"completed_after": {fmt.Sprint(since.UnixMilli())}}
	err := c.do(ctx, http.MethodGet, "/api/v1/tasks?"+q.Encode(), nil, &out)
	return out.Tasks, err
}

// App is one of the person's apps of the family, as OpenTodo lists them.
type App struct {
	App string `json:"app"`
	URL string `json:"url"`
}

// Apps lists the person's apps, OpenTodo first when it knows its own address. ErrNoApps from an OpenTodo that has none yet.
func (c *Client) Apps(ctx context.Context) ([]App, error) {
	var out struct {
		Apps []App `json:"apps"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/apps", nil, &out)
	return out.Apps, err
}

// PutApp puts the app this token belongs to on the person's list, or brings its address up to date, and returns the list.
func (c *Client) PutApp(ctx context.Context, a App) ([]App, error) {
	var out struct {
		Apps []App `json:"apps"`
	}
	err := c.do(ctx, http.MethodPut, "/api/v1/apps/self", a, &out)
	return out.Apps, err
}

// RemoveApp takes the app this token belongs to off the person's list.
func (c *Client) RemoveApp(ctx context.Context) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/apps/self", nil, nil)
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	return c.send(ctx, method, path, in, out, "")
}

func (c *Client) send(ctx context.Context, method, path string, in, out any, key string) error {
	h := http.Header{"Authorization": {"Bearer " + c.token}, "Accept": {"application/json"}}
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
		h.Set("Content-Type", "application/json")
	}
	if key != "" {
		h.Set("Idempotency-Key", key)
	}
	a, err := c.out.Send(ctx, method, c.base+path, h, body, 16<<20)
	if err != nil {
		return err
	}
	switch {
	case a.Status == http.StatusUnauthorized:
		return ErrToken
	case a.Status == http.StatusForbidden && bytes.Contains(a.Body, []byte("insufficient_scope")):
		return ErrReadOnly
	case a.Status == http.StatusNotFound && strings.HasPrefix(path, "/api/v1/tasks/"):
		return ErrGone
	case a.Status == http.StatusNotFound && strings.HasPrefix(path, "/api/v1/apps"):
		return ErrNoApps
	case a.Status < 200 || a.Status > 299:
		return fmt.Errorf("OpenTodo answered %d: %s", a.Status, problem(a.Body))
	}
	if out == nil || len(a.Body) == 0 {
		return nil
	}
	if err := json.Unmarshal(a.Body, out); err != nil {
		return ErrAddress
	}
	return nil
}

// problem is the message of an OpenTodo error, or the start of the answer.
func problem(body []byte) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	s := strings.TrimSpace(string(body))
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}
