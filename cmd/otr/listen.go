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

// listening prints episodes: those half heard with where each continues and how much is left, new ones with how long
// they last.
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
		fmt.Fprintln(out, "Nothing to hear.")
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
		if a.Position == 0 {
			fmt.Fprintf(t, "%d\t%s\t%s\t%s\n", a.ID, strings.TrimSuffix(left, " left"), a.Source, a.Title)
			continue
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

// written says how the writing of an episode's words goes.
func written(ctx context.Context, c *client, out io.Writer, method, path string, id int64) error {
	var v struct {
		State, By, Host, Problem string
		Seconds, Done            int
	}
	if err := c.call(ctx, method, path, nil, &v); err != nil {
		return err
	}
	long := "an episode of unknown length"
	if v.Seconds > 0 {
		long = fmt.Sprintf("an episode of %d min", max(1, (v.Seconds+30)/60))
	}
	switch v.State {
	case "written":
		fmt.Fprintf(out, "Written: otr read %d\n", id)
	case "writing":
		fmt.Fprintf(out, "%s is writing it: %d min so far of %s.\n", v.By, v.Done/60, long)
	case "failed":
		fmt.Fprintf(out, "It stopped after %d min: %s. otr transcript %d -write goes on from there.\n", v.Done/60, v.Problem, id)
	default:
		if v.By == "" {
			fmt.Fprintln(out, "Not written, and no speech-to-text model is set up: choose one in the app, Settings › Listening.")
			return nil
		}
		fmt.Fprintf(out, "Not written. otr transcript %d -write sends the sound of %s to %s (%s).\n", id, long, v.Host, v.By)
	}
	return nil
}

// spoken says how the making of an article's sound goes.
func spoken(ctx context.Context, c *client, out io.Writer, method, path string, id int64) error {
	var v struct {
		State, By, Voice, Host, Problem string
		Seconds, Done, Characters       int
	}
	if err := c.call(ctx, method, path, nil, &v); err != nil {
		return err
	}
	minutes := max(1, (v.Seconds+30)/60)
	switch v.State {
	case "made":
		fmt.Fprintf(out, "Made by %s (%s), %d min: hear it in the app.\n", v.Voice, v.By, minutes)
	case "making":
		fmt.Fprintf(out, "%s is saying it: %d of about %d min.\n", v.Voice, v.Done/60, minutes)
	case "failed":
		fmt.Fprintf(out, "It stopped after %d min: %s. otr sound %d -make goes on from there.\n", v.Done/60, v.Problem, id)
	default:
		if v.By == "" {
			fmt.Fprintln(out, "Not made, and no voice is set up: choose one in the app, Settings › Listening.")
			return nil
		}
		fmt.Fprintf(out, "Not made. otr sound %d -make sends its %d characters to %s (%s), for about %d min of sound.\n", id, v.Characters, v.Host, v.Voice, minutes)
	}
	return nil
}
