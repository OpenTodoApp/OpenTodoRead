package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"text/tabwriter"
)

// months prints the months a list has articles of, with how many.
func (c *client) months(ctx context.Context, out io.Writer, q url.Values, asJSON bool) error {
	var r struct {
		Months []struct {
			Month    string `json:"month"`
			Articles int    `json:"articles"`
		} `json:"months"`
	}
	if err := c.call(ctx, "GET", "/api/v1/items/months?"+q.Encode(), nil, &r); err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(r)
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, m := range r.Months {
		fmt.Fprintf(t, "%s\t%d\n", m.Month, m.Articles)
	}
	return t.Flush()
}
