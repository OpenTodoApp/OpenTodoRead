package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"text/tabwriter"
)

type atlasName struct {
	ID         int64
	Kind, Name string
	Count      int
}

// kindOf is what a name is, with a dash when nothing says so.
func kindOf(kind string) string { return cmp.Or(kind, "–") }

// naming is what otr atlas says of a name.
type naming struct {
	kind         string // -is, "none" for nothing
	same         int64  // -same
	apart        bool   // -apart
	hides, shows bool   // -hide, -unhide
}

func (n naming) any() bool { return n.kind != "" || n.same != 0 || n.apart || n.hides || n.shows }

func (n naming) body() map[string]any {
	body := map[string]any{}
	if n.kind != "" {
		body["kind"] = strings.TrimPrefix(n.kind, "none")
	}
	if n.same != 0 || n.apart {
		body["sameAs"] = n.same
	}
	if n.hides || n.shows {
		body["hidden"] = n.hides
	}
	return body
}

// atlas lists the names in the articles, shows everything on one, or corrects it.
func atlas(ctx context.Context, c *client, words []string, kind string, say naming, raw func(method, path string, body any) error, out io.Writer) error {
	typed := strings.Join(words, " ")
	id, err := strconv.ParseInt(typed, 10, 64)
	if say.any() {
		if err != nil {
			return errors.New("a name is corrected by its number in otr atlas: otr atlas 12 -is person")
		}
		path := fmt.Sprintf("/api/v1/atlas/%d", id)
		if raw != nil {
			return raw("PATCH", path, say.body())
		}
		if err := c.call(ctx, "PATCH", path, say.body(), nil); err != nil {
			return err
		}
		fmt.Fprintln(out, "Done.")
		return nil
	}
	if err != nil { // not a number: names
		q := url.Values{}
		if typed != "" {
			q.Set("q", typed)
		}
		if kind != "" {
			q.Set("kind", kind)
		}
		path := "/api/v1/atlas"
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
		if typed == "" && raw != nil {
			return raw("GET", path, nil)
		}
		var v struct {
			Names   []atlasName
			Reading bool
		}
		if err := c.call(ctx, "GET", path, nil, &v); err != nil {
			return err
		}
		// The one whose whole name was typed is the one that is meant.
		for _, n := range v.Names {
			if typed != "" && strings.EqualFold(n.Name, typed) {
				id = n.ID
				break
			}
		}
		if typed != "" && len(v.Names) == 1 {
			id = v.Names[0].ID
		}
		if id == 0 {
			if raw != nil {
				return raw("GET", path, nil)
			}
			tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, n := range v.Names {
				fmt.Fprintf(tw, "%d\t%d\t%s\t%s\n", n.ID, n.Count, kindOf(n.Kind), n.Name)
			}
			if len(v.Names) == 0 {
				fmt.Fprintln(tw, "No names.")
			}
			if v.Reading {
				fmt.Fprintln(tw, "Some articles are still to be read for names.")
			}
			return tw.Flush()
		}
	}
	path := fmt.Sprintf("/api/v1/atlas/%d", id)
	if raw != nil {
		return raw("GET", path, nil)
	}
	return showName(ctx, c, path, out)
}

func showName(ctx context.Context, c *client, path string, out io.Writer) error {
	var v struct {
		Name struct {
			atlasName
			Articles, Kept int
			Intro          *struct{ Text, Source string }
			Beside, Like   []atlasName
			Marks          []struct{ Quote, Note, Title string }
			Items          []struct {
				ID                               int64
				Title, Source, Published, Saying string
			}
			Sources []struct {
				Title string
				Count int
			}
		}
	}
	if err := c.call(ctx, "GET", path, nil, &v); err != nil {
		return err
	}
	n := v.Name
	fmt.Fprintf(out, "%s (%s, %d): %d articles, %d kept\n", n.Name, kindOf(n.Kind), n.ID, n.Articles, n.Kept)
	if n.Intro != nil {
		fmt.Fprintf(out, "\n“%s”\n  %s\n", n.Intro.Text, n.Intro.Source)
	}
	list := func(title string, all []atlasName) {
		if len(all) == 0 {
			return
		}
		names := make([]string, len(all))
		for i, o := range all {
			names[i] = fmt.Sprintf("%s (%d)", o.Name, o.ID)
		}
		fmt.Fprintf(out, "\n%s: %s\n", title, strings.Join(names, ", "))
	}
	list("With", n.Beside)
	if len(n.Marks) > 0 {
		fmt.Fprintln(out, "\nYour highlights:")
		for _, m := range n.Marks {
			fmt.Fprintf(out, "  “%s” (%s)\n", m.Quote, m.Title)
			if m.Note != "" {
				fmt.Fprintf(out, "    %s\n", m.Note)
			}
		}
	}
	if len(n.Items) > 0 {
		fmt.Fprintln(out, "\nNewest articles:")
		for _, it := range n.Items {
			fmt.Fprintf(out, "  %d  %.10s  %s  %s\n", it.ID, it.Published, it.Source, it.Title)
			if it.Saying != "" {
				fmt.Fprintf(out, "      %s\n", it.Saying)
			}
		}
	}
	if len(n.Sources) > 0 {
		names := make([]string, len(n.Sources))
		for i, s := range n.Sources {
			names[i] = fmt.Sprintf("%s (%d)", s.Title, s.Count)
		}
		fmt.Fprintf(out, "\nSources: %s\n", strings.Join(names, ", "))
	}
	list("Not to be confused with", n.Like)
	return nil
}
