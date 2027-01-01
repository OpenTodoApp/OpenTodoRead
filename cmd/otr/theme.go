package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
)

type look struct {
	Mode, Light, Dark, Accent string
	SidebarFolders            bool
	FiveAtATime, Suggestions  bool
	ReadAtEnd, FiveFirst      bool
	NewsOnce, WelcomeBack     bool
	Advance, ReadOnNext       bool
	Keys                      map[string][]string
	Themes                    []struct{ ID, Name, Author, Kind string }
}

// find gives the full id of a theme named with or without where it comes from: nord, builtin:nord.
func (l look) find(id string) (full, side string, err error) {
	for _, t := range l.Themes {
		if t.ID == id || t.ID == "builtin:"+id || t.ID == "user:"+id {
			return t.ID, t.Kind, nil
		}
	}
	return "", "", fmt.Errorf("no theme %q: otr theme lists them", id)
}

// theme shows how Read looks, or changes it: each word is a mode, a theme, or an
// accent: #rrggbb, or "accent" for the theme's own. switches are what else is shown, on or off by the name the API has;
// an empty one stays as it is.
func theme(ctx context.Context, c *client, words []string, file, rm string, switches map[string]string, keys []string, asJSON bool, out io.Writer) error {
	const path = "/api/v1/appearance"
	var raw json.RawMessage
	var err error
	change := map[string]any{}
	for name, v := range switches {
		switch v {
		case "":
		case "on", "off":
			change[name] = v == "on"
		default:
			return errors.New("otr theme: -folders, -five, -suggest, -read-at-end, -five-first, -news-once, -welcome-back, -advance and -read-on-next are on or off")
		}
	}
	switch {
	case file != "":
		var doc []byte
		if doc, err = os.ReadFile(file); err != nil { // #nosec G304 G703 -- the person names the file on their own command line
			return err
		}
		if !json.Valid(doc) {
			return fmt.Errorf("%s is not a theme file", file)
		}
		err = c.call(ctx, "POST", path+"/themes", map[string]any{"theme": json.RawMessage(doc), "use": true}, &raw)
	case rm != "":
		err = c.call(ctx, "DELETE", path+"/themes/"+strings.TrimPrefix(rm, "user:"), nil, &raw)
	default:
		err = c.call(ctx, "GET", path, nil, &raw)
	}
	if err != nil {
		return err
	}
	var l look
	if err := json.Unmarshal(raw, &l); err != nil {
		return err
	}
	if len(keys) > 0 {
		own := maps.Clone(l.Keys)
		if own == nil {
			own = map[string][]string{}
		}
		for _, k := range keys {
			action, list, ok := strings.Cut(k, "=")
			switch {
			case k == "reset":
				own = map[string][]string{}
			case !ok || action == "":
				return errors.New(`otr theme: -key NAME=KEY,KEY, such as -key next=j,↓; NAME= turns it off, and "reset" goes back to the app's own`)
			case list == "":
				own[action] = []string{}
			default:
				own[action] = strings.Split(list, ",")
			}
		}
		change["keys"] = own
	}
	if len(words) > 0 || len(change) > 0 {
		for _, w := range words {
			if slices.Contains([]string{"system", "light", "dark"}, w) {
				change["mode"] = w
				continue
			}
			if w == "accent" || strings.HasPrefix(w, "#") {
				change["accent"] = strings.TrimPrefix(w, "accent")
				continue
			}
			id, side, err := l.find(w)
			if err != nil {
				return err
			}
			change[side] = id
		}
		if err := c.call(ctx, "PATCH", path, change, &raw); err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &l); err != nil {
			return err
		}
	}
	if asJSON {
		_, err := fmt.Fprintf(out, "%s\n", raw)
		return err
	}
	onOff := map[bool]string{true: "on", false: "off"}
	fmt.Fprintf(out, "Mode: %s\nAccent: %s\nFolders in the sidebar: %s\nFive at a time: %s\nSuggestions: %s\nRead at the end: %s\nOpens on the five of today: %s\nEach news once: %s\nWelcomes you back after days away: %s\nRead, Later and Skip open the next: %s\nGoing on marks read: %s\n", l.Mode, cmp.Or(l.Accent, "the theme's"),
		onOff[l.SidebarFolders], onOff[l.FiveAtATime], onOff[l.Suggestions], onOff[l.ReadAtEnd], onOff[l.FiveFirst], onOff[l.NewsOnce], onOff[l.WelcomeBack], onOff[l.Advance], onOff[l.ReadOnNext])
	for _, action := range slices.Sorted(maps.Keys(l.Keys)) {
		fmt.Fprintf(out, "Key %s: %s\n", action, cmp.Or(strings.Join(l.Keys[action], ", "), "none"))
	}
	fmt.Fprintln(out)
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for _, t := range l.Themes {
		used := ""
		if t.ID == l.Light || t.ID == l.Dark {
			used = "in use"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", strings.TrimPrefix(strings.TrimPrefix(t.ID, "builtin:"), "user:"), t.Name, t.Kind, t.Author, used)
	}
	return w.Flush()
}
