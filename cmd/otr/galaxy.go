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
	if noMap(v.State, out) {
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

// noMap says why there is no map yet, if there is none.
func noMap(state string, out io.Writer) bool {
	switch state {
	case "making":
		fmt.Fprintln(out, "The map is being drawn: ask again in a few seconds.")
	case "few":
		fmt.Fprintln(out, "There are not enough articles yet to find themes in them.")
	default:
		return false
	}
	return true
}

// showWorlds prints the sources with what they write about, then what stands out among them.
func showWorlds(ctx context.Context, c *client, out io.Writer) error {
	type ref struct {
		ID, Name string
		Articles int
	}
	var v struct {
		State   string
		Sources []struct {
			ID, Name string
			Articles int
			Recent   int
			Themes   []struct{ Names []string }
			Like     []ref
			Same     []ref
		}
		Leaning []struct {
			Names   []string
			Sources []ref
		}
		Far []ref
	}
	if err := c.call(ctx, "GET", "/api/v1/galaxy/sources", nil, &v); err != nil {
		return err
	}
	if noMap(v.State, out) {
		return nil
	}
	named := func(refs []ref, most int) string {
		var names []string
		for _, r := range refs[:min(most, len(refs))] {
			names = append(names, r.Name)
		}
		return strings.Join(names, ", ")
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "\tARTICLES\tSOURCE\tWRITES ABOUT\tMOST LIKE IT")
	for _, s := range v.Sources {
		var about []string
		for _, t := range s.Themes {
			if len(t.Names) > 0 && len(about) < 3 {
				about = append(about, t.Names[0])
			}
		}
		fmt.Fprintf(tw, "%s\t%d\t%s\t%s\t%s\n", s.ID, s.Articles, s.Name, strings.Join(about, ", "), named(s.Like, 2))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	said := ""
	part := func(title, line string) {
		if said != title {
			fmt.Fprintf(out, "\n%s\n", title)
			said = title
		}
		fmt.Fprintln(out, "  "+line)
	}
	for _, s := range v.Sources {
		for _, o := range s.Same {
			part("The same news, in the last 30 days", fmt.Sprintf("%d of %d articles of %s are in %s too", o.Articles, s.Recent, s.Name, o.Name))
		}
	}
	for _, l := range v.Leaning {
		who := "nobody for three months"
		if len(l.Sources) > 0 {
			who = named(l.Sources, 2)
		}
		part("On one or two sources", strings.Join(l.Names, ", ")+": "+who)
	}
	if len(v.Far) > 0 {
		part("They hardly write about (otr starters has sources)", named(v.Far, len(v.Far)))
	}
	return nil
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
