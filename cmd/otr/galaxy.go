package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

type skyTheme struct {
	ID, Parent             int
	Names                  []string
	Articles, Unread, Kept int
}

func (t skyTheme) name() string {
	if len(t.Names) == 0 {
		return "(no name)"
	}
	return strings.Join(t.Names, ", ")
}

// showThemes prints the themes of the galaxy, the smaller ones under the one they are part of.
func showThemes(ctx context.Context, c *client, path string, out io.Writer) error {
	var v struct {
		State  string
		Themes []skyTheme
	}
	if err := c.call(ctx, "GET", path, nil, &v); err != nil {
		return err
	}
	switch v.State {
	case "making":
		fmt.Fprintln(out, "The map is being drawn: ask again in a few seconds.")
		return nil
	case "few":
		fmt.Fprintln(out, "There are not enough articles yet to find themes in them.")
		return nil
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "\tARTICLES\tUNREAD\tKEPT\tTHEME")
	for _, t := range v.Themes {
		in := ""
		if t.Parent >= 0 {
			in = "  "
		}
		fmt.Fprintf(tw, "%d\t%d\t%d\t%d\t%s%s\n", t.ID, t.Articles, t.Unread, t.Kept, in, t.name())
	}
	return tw.Flush()
}

// showTheme prints a theme and its articles.
func showTheme(ctx context.Context, c *client, path string, out io.Writer) error {
	var v struct {
		Theme    skyTheme
		Articles []skyArticle
	}
	if err := c.call(ctx, "GET", path, nil, &v); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %d articles, %d unread, %d kept\n\n", v.Theme.name(), v.Theme.Articles, v.Theme.Unread, v.Theme.Kept)
	return showStars(v.Articles, out)
}

// showClose prints the articles close to a collection that are not in it.
func showClose(ctx context.Context, c *client, path string, out io.Writer) error {
	var v struct{ Articles []skyArticle }
	if err := c.call(ctx, "GET", path, nil, &v); err != nil {
		return err
	}
	if len(v.Articles) == 0 {
		fmt.Fprintln(out, "Nothing close to it is out of it.")
		return nil
	}
	return showStars(v.Articles, out)
}

type skyArticle struct {
	ID                       int64
	Title, Source, Published string
	Read                     bool
	Kept                     int64
}

func showStars(articles []skyArticle, out io.Writer) error {
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, a := range articles {
		mark := "•"
		if a.Kept > 0 {
			mark = "kept"
		} else if a.Read {
			mark = ""
		}
		fmt.Fprintf(tw, "%d\t%s\t%.10s\t%s\t%s\n", a.ID, mark, a.Published, a.Source, a.Title)
	}
	return tw.Flush()
}
