package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"text/tabwriter"
	"time"
)

type frontDraws struct {
	About       string   `json:"about"`
	Words       []string `json:"words"`
	Except      []string `json:"except"`
	Sources     []string `json:"sources"`
	Folders     []string `json:"folders"`
	Collections []string `json:"collections"`
	Either      bool     `json:"either"`
}

type front struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	frontDraws
	Note  string `json:"note"`
	More  bool   `json:"more"`
	Picks []struct {
		article
		Why string `json:"why"`
	} `json:"picks"`
}

// frontCommand is otr front: the pages like Today that a person makes for a theme. Its flags are its own.
func frontCommand(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("front", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "")
	add := fs.Bool("add", false, "")
	change := fs.String("change", "", "")
	preview := fs.Bool("preview", false, "")
	more := fs.Bool("more", false, "")
	rm := fs.String("rm", "", "")
	draws := map[string]any{} // only what is named, so that a change leaves the rest
	fs.Func("name", "", func(v string) error { draws["name"] = v; return nil })
	fs.Func("about", "", func(v string) error { draws["about"] = v; return nil })
	fs.BoolFunc("either", "", func(v string) error { draws["either"] = v == "true"; return nil })
	for name, field := range map[string]string{"word": "words", "not": "except", "source": "sources", "folder": "folders", "collection": "collections"} {
		fs.Func(name, "", func(v string) error {
			list, _ := draws[field].([]string)
			if v != "" { // -word "" empties the list
				list = append(list, v)
			}
			if list == nil {
				list = []string{}
			}
			draws[field] = list
			return nil
		})
	}
	var said []string
	for {
		if err := fs.Parse(args); err != nil {
			return fmt.Errorf("%w\n\n%s", err, usage)
		}
		if fs.NArg() == 0 {
			break
		}
		said, args = append(said, fs.Arg(0)), fs.Args()[1:]
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	c := &client{cfg, &http.Client{Timeout: 5 * time.Minute}}
	l := "?lang=" + url.QueryEscape(language())
	name := strings.Join(said, " ")
	show := func(method, path string, body any) error {
		var raw json.RawMessage
		if err := c.call(ctx, method, path, body, &raw); err != nil {
			return err
		}
		if *asJSON {
			_, err := fmt.Fprintf(out, "%s\n", raw)
			return err
		}
		var f struct {
			front
			Fits *int `json:"fits"`
			AI   bool `json:"ai"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			return err
		}
		return printFront(out, &f.front, f.Fits, f.AI)
	}
	kept := func(method, path, done string, body any) error {
		var f front
		if err := c.call(ctx, method, path, body, &f); err != nil {
			return err
		}
		if *asJSON {
			return json.NewEncoder(out).Encode(map[string]any{"id": f.ID, "name": f.Name, "draws": f.frontDraws})
		}
		_, err := fmt.Fprintf(out, "%s %s (%s). Its articles: otr front %s\n", done, f.Name, f.ID, f.ID)
		return err
	}
	switch {
	case *preview && *change != "":
		f, err := findFront(ctx, c, *change)
		if err != nil {
			return err
		}
		body := map[string]any{"about": f.About, "words": f.Words, "except": f.Except, "sources": f.Sources, "folders": f.Folders, "collections": f.Collections, "either": f.Either}
		maps.Copy(body, draws)
		delete(body, "name")
		return show("POST", "/api/v1/fronts/preview"+l, body)
	case *preview:
		delete(draws, "name")
		return show("POST", "/api/v1/fronts/preview"+l, draws)
	case *add:
		if name != "" {
			draws["name"] = name
		}
		return kept("POST", "/api/v1/fronts", "Made", draws)
	case *change != "":
		if len(draws) == 0 {
			return errors.New("say what changes, such as: otr front -change ID -about \"…\"")
		}
		f, err := findFront(ctx, c, *change)
		if err != nil {
			return err
		}
		return kept("PATCH", "/api/v1/fronts/"+url.PathEscape(f.ID), "Changed", draws)
	case *rm != "":
		f, err := findFront(ctx, c, *rm)
		if err != nil {
			return err
		}
		if err := c.call(ctx, "DELETE", "/api/v1/fronts/"+url.PathEscape(f.ID), nil, nil); err != nil {
			return err
		}
		if !*asJSON {
			fmt.Fprintf(out, "Removed %s. Its articles stay where they are.\n", f.Name)
		}
		return nil
	case name != "":
		f, err := findFront(ctx, c, name)
		if err != nil {
			return err
		}
		if *more {
			return show("POST", "/api/v1/fronts/"+url.PathEscape(f.ID)+"/more"+l, nil)
		}
		return show("GET", "/api/v1/fronts/"+url.PathEscape(f.ID)+l, nil)
	case *more:
		return errors.New("otr front ID -more")
	}
	all, err := listFronts(ctx, c)
	if err != nil {
		return err
	}
	if *asJSON {
		out := json.NewEncoder(out)
		list := make([]map[string]any, 0, len(all))
		for _, f := range all {
			list = append(list, map[string]any{"id": f.ID, "name": f.Name, "draws": f.frontDraws})
		}
		return out.Encode(map[string]any{"fronts": list})
	}
	if len(all) == 0 {
		fmt.Fprintln(out, "None yet. Make one: otr front -add Sailing -about \"regattas, boats and the sea\"")
		return nil
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, f := range all {
		fmt.Fprintf(t, "%s\t%s\t%s\n", f.ID, f.Name, f.says())
	}
	return t.Flush()
}

// says is what a front page draws from, in a line.
func (d frontDraws) says() string {
	var parts []string
	if d.About != "" {
		parts = append(parts, "about "+d.About)
	}
	for _, p := range []struct {
		what string
		of   []string
	}{{"words", d.Words}, {"folders", d.Folders}, {"collections", d.Collections}, {"without", d.Except}} {
		if len(p.of) > 0 {
			parts = append(parts, p.what+" "+strings.Join(p.of, ", "))
		}
	}
	if n := len(d.Sources); n > 0 {
		parts = append(parts, fmt.Sprintf("%d sources", n))
	}
	return strings.Join(parts, " · ")
}

func listFronts(ctx context.Context, c *client) ([]front, error) {
	var r struct{ Fronts []front }
	err := c.call(ctx, "GET", "/api/v1/fronts", nil, &r)
	return r.Fronts, err
}

// findFront is the front page with this id, or this name.
func findFront(ctx context.Context, c *client, idOrName string) (*front, error) {
	all, err := listFronts(ctx, c)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == idOrName || strings.EqualFold(all[i].Name, idOrName) {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("there is no front page %q; otr front lists them", idOrName)
}

// printFront prints a page's articles; fits is how many fit it, for a page that is only tried.
func printFront(out io.Writer, f *front, fits *int, ai bool) error {
	if f.Name != "" {
		fmt.Fprintln(out, f.Name)
	}
	if len(f.Picks) == 0 {
		fmt.Fprintln(out, "Nothing unread fits it now.")
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, p := range f.Picks {
		mark := " "
		if p.Read {
			mark = "✓"
		}
		fmt.Fprintf(t, "%s %d\t%s\t%s\n\t\t%s\n", mark, p.ID, p.Source, p.Title, p.Why)
	}
	if err := t.Flush(); err != nil {
		return err
	}
	if f.Note != "" {
		fmt.Fprintln(out, f.Note)
	}
	switch {
	case fits != nil:
		fmt.Fprintf(out, "%d unread articles of the last 30 days fit. Nothing is saved.\n", *fits)
		if ai {
			fmt.Fprintln(out, "Your AI chooses among them once the page is made.")
		}
	case f.More:
		fmt.Fprintf(out, "More of them: otr front %s -more\n", f.ID)
	}
	return nil
}
