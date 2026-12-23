package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
)

// sharedFeed is where a label is shared; nil when it is not.
type sharedFeed struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Whole bool   `json:"whole"`
	Since string `json:"since"`
}

// share is otr share: the labels shared as a feed, or sharing one, giving it a new address, or ending it.
func share(ctx context.Context, c *client, words []string, whole *bool, renew, stop, asJSON bool, out io.Writer) error {
	if len(words) > 1 || (len(words) == 0 && (whole != nil || renew || stop)) || (renew && stop) || (whole != nil && (renew || stop)) {
		return errors.New("otr share, or otr share NAME [-whole=true|false | -renew | -stop]; put a name of several words in quotes")
	}
	ask := func(method, label, below string, body any) (*sharedFeed, error) {
		var r struct{ Feed *sharedFeed }
		err := c.call(ctx, method, "/api/v1/labels/"+url.PathEscape(label)+"/feed"+below, body, &r)
		if r.Feed != nil {
			r.Feed.Label = label
		}
		return r.Feed, err
	}
	list := []*sharedFeed{}
	switch {
	case stop:
		if err := c.call(ctx, "DELETE", "/api/v1/labels/"+url.PathEscape(words[0])+"/feed", nil, nil); err != nil {
			return err
		}
		if !asJSON {
			_, err := fmt.Fprintf(out, "%s is no longer shared.\n", words[0])
			return err
		}
	case len(words) == 1:
		body := map[string]any{}
		if whole != nil {
			body["whole"] = *whole
		}
		var f *sharedFeed
		var err error
		if renew {
			f, err = ask("POST", words[0], "/renew", nil)
		} else {
			f, err = ask("PUT", words[0], "", body)
		}
		if err != nil {
			return err
		}
		list = append(list, f)
	default:
		var r struct {
			Labels []struct {
				Label  string
				Shared bool
			}
		}
		if err := c.call(ctx, "GET", "/api/v1/labels", nil, &r); err != nil {
			return err
		}
		for _, l := range r.Labels {
			if !l.Shared {
				continue
			}
			if f, err := ask("GET", l.Label, "", nil); err != nil {
				return err
			} else if f != nil {
				list = append(list, f)
			}
		}
	}
	if asJSON {
		raw, err := json.MarshalIndent(map[string]any{"feeds": list}, "", "  ")
		if err == nil {
			_, err = fmt.Fprintln(out, string(raw))
		}
		return err
	}
	if len(list) == 0 {
		_, err := fmt.Fprintln(out, "You share no label.")
		return err
	}
	for _, f := range list {
		has := "excerpts"
		if f.Whole {
			has = "whole articles"
		}
		if _, err := fmt.Fprintf(out, "%s (%s)\n  %s\n", f.Label, has, f.URL); err != nil {
			return err
		}
	}
	return nil
}
