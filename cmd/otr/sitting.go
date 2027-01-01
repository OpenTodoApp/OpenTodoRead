package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"text/tabwriter"
)

// sittingFor is what otr sitting was asked besides the minutes.
type sittingFor struct {
	what  string
	speed float64
	voice bool
	raw   bool
}

// sitting prints what fits in the minutes given, in the order to go through it.
func sitting(ctx context.Context, c *client, words []string, in sittingFor, out io.Writer) error {
	if len(words) != 1 {
		return errors.New("otr sitting MINUTES [-for read|listen|both] [-speed 1.5] [-voice]")
	}
	q := url.Values{"minutes": {words[0]}}
	if in.what != "" {
		q.Set("for", in.what)
	}
	if in.speed != 0 {
		q.Set("speed", strconv.FormatFloat(in.speed, 'f', -1, 64))
	}
	if in.voice {
		q.Set("voice", "true")
	}
	var answer json.RawMessage
	if err := c.call(ctx, "GET", "/api/v1/sitting?"+q.Encode(), nil, &answer); err != nil {
		return err
	}
	if in.raw {
		fmt.Fprintln(out, string(answer))
		return nil
	}
	var r struct {
		Takes  int
		Pieces []struct {
			Item        article
			As          string
			Minutes, Of int
		}
	}
	if err := json.Unmarshal(answer, &r); err != nil {
		return err
	}
	if len(r.Pieces) == 0 {
		fmt.Fprintln(out, "Nothing fits in that time.")
		return nil
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, p := range r.Pieces {
		long := fmt.Sprintf("%d min", p.Minutes)
		if p.Of > 0 {
			long += fmt.Sprintf(" of %d", p.Of)
		}
		fmt.Fprintf(t, "%d\t%s\t%s\t%s\t%s\n", p.Item.ID, p.As, long, p.Item.Source, p.Item.Title)
	}
	fmt.Fprintf(t, "\t\t%d min\n", r.Takes)
	return t.Flush()
}
