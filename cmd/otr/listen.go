package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

// listening prints the episodes half heard, with where each continues and how much is left.
func listening(ctx context.Context, c *client, out io.Writer, path string, most int) error {
	var r struct {
		Items []struct {
			article
			Position int `json:"position"`
			Duration int `json:"duration"`
		}
	}
	if err := c.call(ctx, "GET", path, nil, &r); err != nil {
		return err
	}
	if len(r.Items) == 0 {
		fmt.Fprintln(out, "Nothing half heard.")
		return nil
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for i, a := range r.Items {
		if i == most {
			break
		}
		left := ""
		if a.Duration > a.Position {
			left = fmt.Sprintf("%d min left", (a.Duration-a.Position+59)/60)
		}
		fmt.Fprintf(t, "%d\t%s\t%s\t%s\t%s\n", a.ID, clock(a.Position), left, a.Source, a.Title)
	}
	return t.Flush()
}

// clock writes seconds as a player does: 31:20, or 1:02:03.
func clock(s int) string {
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// secondsOf reads what clock writes, or a number of seconds.
func secondsOf(v string) (int, error) {
	parts, n := strings.Split(v, ":"), 0
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 || len(parts) > 3 || (i > 0 && x > 59) {
			return 0, errors.New("-at is a time in the episode, such as 31:20, 1:02:03 or 0")
		}
		n = n*60 + x
	}
	return n, nil
}
