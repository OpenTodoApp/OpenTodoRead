package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
)

// foundSource is an address looked at among many, and the source there, or why there is none.
type foundSource struct {
	Address   string `json:"address"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	SiteURL   string `json:"siteUrl"`
	Folder    string `json:"folder"`
	List      string `json:"list"`
	Watch     string `json:"watch"`
	Proxy     bool   `json:"proxy"`
	Following bool   `json:"following"`
	Problem   string `json:"problem"`
	Network   string `json:"network"`
}

// whyNot says the problems of an address in words.
var whyNot = map[string]string{"no_feed": "no feed, and no list of articles", "unreachable": "could not be reached", "twice": "the same source as another here",
	"login_wanted": "asks for a name and a password: add it alone, with -login", "private_address": "on a private network", "address": "not an address Read can ask"}

// many looks at the addresses given or in a file and, with add, follows all that can be.
func many(ctx context.Context, c *client, words []string, file string, folder *string, add, asJSON bool, out io.Writer) error {
	text := strings.Join(words, "\n")
	if file != "" {
		if len(words) > 0 {
			return errors.New("give addresses or -file, not both")
		}
		body, err := readFile(file)
		if err != nil {
			return err
		}
		text = string(body)
	}
	var r struct {
		Sources []foundSource `json:"sources"`
		Left    int           `json:"left"`
	}
	if err := c.call(ctx, "POST", "/api/v1/sources/look", map[string]string{"text": text}, &r); err != nil {
		return err
	}
	type wanted struct {
		URL     string `json:"url"`
		Title   string `json:"title,omitempty"`
		SiteURL string `json:"siteUrl,omitempty"`
		Folder  string `json:"folder,omitempty"`
		List    string `json:"list,omitempty"`
		Watch   string `json:"watch,omitempty"`
		Proxy   bool   `json:"proxy,omitempty"`
	}
	follow := []wanted{}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for i, x := range r.Sources {
		if folder != nil {
			x.Folder, r.Sources[i].Folder = *folder, *folder
		}
		switch {
		case x.Problem == "closed_site":
			fmt.Fprintf(t, "-\t%s\t%s gives no feed to other apps\n", x.Address, x.Network)
		case x.Problem != "":
			why := whyNot[x.Problem]
			if why == "" {
				why = x.Problem
			}
			fmt.Fprintf(t, "-\t%s\t%s\n", x.Address, why)
		case x.Following:
			fmt.Fprintf(t, "=\t%s\tfollowed already\n", x.Title)
		default:
			fmt.Fprintf(t, "+\t%s\t%s\t%s\n", x.Title, x.URL, x.Folder)
			follow = append(follow, wanted{x.URL, x.Title, x.SiteURL, x.Folder, x.List, x.Watch, x.Proxy})
		}
	}
	if !asJSON {
		if err := t.Flush(); err != nil {
			return err
		}
		if r.Left > 0 {
			fmt.Fprintf(out, "%d more addresses were not looked at: give them in another go.\n", r.Left)
		}
	}
	if !add || len(follow) == 0 {
		if asJSON {
			return printJSON(out, r)
		}
		return nil
	}
	var done struct {
		Added   int    `json:"added"`
		Skipped int    `json:"skipped"`
		Full    bool   `json:"full"`
		Message string `json:"message"`
	}
	if err := c.call(ctx, "POST", "/api/v1/sources/many", map[string]any{"sources": follow}, &done); err != nil {
		return err
	}
	if asJSON {
		return printJSON(out, done)
	}
	fmt.Fprintln(out, done.Message+".")
	return nil
}

func printJSON(out io.Writer, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(raw))
	return err
}

func readFile(name string) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(io.LimitReader(stdin, 2<<20))
	}
	return os.ReadFile(name) // #nosec G304 G703 -- the person names the file on their own command line
}

// starters shows the selections to start from or the sources of one, and with all follows all of them.
func starters(ctx context.Context, c *client, words []string, lang string, every, asJSON bool, out io.Writer) error {
	if len(words) > 1 || every && len(words) == 0 {
		return errors.New("otr starters [SUBJECT] [-in LANGUAGE] [-all]")
	}
	type source struct {
		Title     string `json:"title"`
		URL       string `json:"url"`
		SiteURL   string `json:"siteUrl"`
		Lang      string `json:"lang"`
		Following bool   `json:"following"`
	}
	type subject struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Sources []source `json:"sources"`
	}
	var r struct {
		Subjects []subject `json:"subjects"`
	}
	if err := c.call(ctx, "GET", "/api/v1/sources/starters?lang="+url.QueryEscape(lang), nil, &r); err != nil {
		return err
	}
	if len(words) == 0 {
		if asJSON {
			return printJSON(out, r)
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, s := range r.Subjects {
			fmt.Fprintf(t, "%s\t%s\t%d sources\n", s.ID, s.Name, len(s.Sources))
		}
		return t.Flush()
	}
	i := slices.IndexFunc(r.Subjects, func(s subject) bool { return s.ID == words[0] })
	if i < 0 {
		return fmt.Errorf("no subject %q: otr starters lists them", words[0])
	}
	s := r.Subjects[i]
	if !every {
		if asJSON {
			return printJSON(out, s)
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, x := range s.Sources {
			mark := "+"
			if x.Following {
				mark = "="
			}
			fmt.Fprintf(t, "%s\t%s\t%s\t%s\n", mark, x.Title, x.Lang, x.URL)
		}
		return t.Flush()
	}
	all := []map[string]string{}
	for _, x := range s.Sources {
		if !x.Following {
			all = append(all, map[string]string{"url": x.URL, "title": x.Title, "siteUrl": x.SiteURL, "folder": s.Name})
		}
	}
	if len(all) == 0 {
		fmt.Fprintln(out, "You follow them all already.")
		return nil
	}
	var done struct {
		Added   int    `json:"added"`
		Skipped int    `json:"skipped"`
		Message string `json:"message"`
	}
	if err := c.call(ctx, "POST", "/api/v1/sources/many", map[string]any{"sources": all}, &done); err != nil {
		return err
	}
	if asJSON {
		return printJSON(out, done)
	}
	fmt.Fprintln(out, done.Message+".")
	return nil
}
