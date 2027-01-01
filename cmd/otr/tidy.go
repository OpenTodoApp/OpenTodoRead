package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"text/tabwriter"
)

// mendSources tries the broken sources again, or those given, one after the other, and says what became of each.
func mendSources(ctx context.Context, c *client, ids []string, asJSON bool, out io.Writer) error {
	var r struct {
		Sources []struct{ ID, Name, Care string }
	}
	if err := c.call(ctx, "GET", "/api/v1/sources", nil, &r); err != nil {
		return err
	}
	names := map[string]string{}
	for _, s := range r.Sources {
		names[s.ID] = s.Name
	}
	if len(ids) == 0 {
		for _, s := range r.Sources {
			if s.Care == "broken" {
				ids = append(ids, s.ID)
			}
		}
	}
	type mended struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Outcome string `json:"outcome"`
		URL     string `json:"url"`
	}
	all := []mended{}
	for _, id := range ids {
		m := mended{ID: id, Name: names[id]}
		if err := c.call(ctx, "POST", "/api/v1/sources/"+url.PathEscape(id)+"/mend", nil, &m); err != nil {
			return err
		}
		all = append(all, m)
		if !asJSON {
			fmt.Fprintf(out, "%-6s %s  %s\n", m.Outcome, m.Name, m.URL)
		}
	}
	if asJSON {
		return json.NewEncoder(out).Encode(map[string]any{"sources": all})
	}
	if len(all) == 0 {
		fmt.Fprintln(out, "No source is broken.")
	}
	return nil
}

// tidySources shows a folder for each source without one that has one that fits and, with move, puts them there.
func tidySources(ctx context.Context, c *client, move, asJSON bool, out io.Writer) error {
	var r struct {
		Folders []struct {
			Folder  string `json:"folder"`
			Sources []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"sources"`
		} `json:"folders"`
	}
	if err := c.call(ctx, "GET", "/api/v1/sources/folders", nil, &r); err != nil {
		return err
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	n := 0
	for _, f := range r.Folders {
		var ids []string
		for _, s := range f.Sources {
			ids = append(ids, s.ID)
			fmt.Fprintf(t, "%s\t%s\t%s\n", s.ID, s.Name, f.Folder)
		}
		if move {
			if err := c.call(ctx, "POST", "/api/v1/sources/bulk", map[string]any{"ids": ids, "folder": f.Folder}, nil); err != nil {
				return err
			}
		}
		n += len(ids)
	}
	if asJSON {
		return json.NewEncoder(out).Encode(r)
	}
	if n == 0 {
		fmt.Fprintln(out, "No source without a folder fits one of yours.")
		return nil
	}
	if err := t.Flush(); err != nil {
		return err
	}
	if move {
		fmt.Fprintf(out, "\nMoved: %d.\n", n)
	} else {
		fmt.Fprintln(out, "\notr sources -tidy -all moves them there.")
	}
	return nil
}
