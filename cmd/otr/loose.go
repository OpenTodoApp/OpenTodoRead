package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

// tidyUp says what was never filed and where it belongs, or where the things named do. It files nothing: what it prints
// for a group is the command that does.
func tidyUp(ctx context.Context, c *client, words []string, asJSON bool, raw func(method, path string, body any) error, out io.Writer) error {
	if len(words) > 0 {
		var ids, kept []string
		for _, w := range words {
			id, isKept := strings.CutPrefix(w, "kept:")
			if _, err := strconv.ParseInt(id, 10, 64); err != nil {
				return fmt.Errorf("%q is not an article id", w)
			}
			if isKept {
				kept = append(kept, id)
			} else {
				ids = append(ids, id)
			}
		}
		path := "/api/v1/labels/suggested?" + url.Values{"ids": {strings.Join(ids, ",")}, "kept": {strings.Join(kept, ",")}}.Encode()
		if asJSON {
			return raw("GET", path, nil)
		}
		var r struct{ Labels []string }
		if err := c.call(ctx, "GET", path, nil, &r); err != nil {
			return err
		}
		if len(r.Labels) == 0 {
			fmt.Fprintln(out, "No collection of yours is about the same.")
		}
		for _, l := range r.Labels {
			fmt.Fprintln(out, l)
		}
		return nil
	}
	if asJSON {
		return raw("GET", "/api/v1/tidy", nil)
	}
	type thing struct {
		ID, Kept int64
		Title    string
	}
	var r struct {
		Groups []struct {
			Label  string
			New    bool
			Things []thing
		}
		Rest []thing
	}
	if err := c.call(ctx, "GET", "/api/v1/tidy", nil, &r); err != nil {
		return err
	}
	name := func(t thing) string {
		if t.ID > 0 {
			return strconv.FormatInt(t.ID, 10)
		}
		return fmt.Sprintf("kept:%d", t.Kept)
	}
	print := func(things []thing) (ids []string) {
		for _, t := range things {
			ids = append(ids, name(t))
			fmt.Fprintf(out, "  %s  %s\n", name(t), t.Title)
		}
		return ids
	}
	if len(r.Groups)+len(r.Rest) == 0 {
		fmt.Fprintln(out, "Everything you kept or put off is in a collection.")
	}
	for _, g := range r.Groups {
		label := g.Label
		switch {
		case label == "":
			label = "NAME"
			fmt.Fprintln(out, "A new collection")
		case g.New:
			fmt.Fprintf(out, "%s (new)\n", label)
		default:
			fmt.Fprintln(out, label)
		}
		ids := print(g.Things)
		fmt.Fprintf(out, "  otr change label %q %s\n\n", label, strings.Join(ids, " "))
	}
	if len(r.Rest) > 0 {
		fmt.Fprintln(out, "Nothing like them yet")
		print(r.Rest)
	}
	return nil
}
