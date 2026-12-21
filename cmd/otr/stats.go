package main

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
)

// zone is the name of this computer's time zone, such as Europe/Rome, or empty when it does not say.
func zone() string {
	if tz := strings.TrimPrefix(os.Getenv("TZ"), ":"); tz != "" && !filepath.IsAbs(tz) {
		return tz
	}
	if to, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		if _, name, ok := strings.Cut(filepath.ToSlash(to), "/zoneinfo/"); ok {
			return name
		}
	}
	return ""
}

func statsPath(period string) string {
	q := url.Values{"period": {period}}
	if z := zone(); z != "" {
		q.Set("timezone", z)
	}
	return "/api/v1/stats?" + q.Encode()
}

// pricesOf reads "model=3:15 other=0.5:2": the price of a million tokens in and out of each model.
func pricesOf(words []string) (map[string]map[string]float64, error) {
	prices := map[string]map[string]float64{}
	for _, w := range words {
		i := strings.LastIndexByte(w, '=')
		if i < 1 {
			return nil, fmt.Errorf("a price is written MODEL=IN:OUT, not %q", w)
		}
		in, out, _ := strings.Cut(w[i+1:], ":")
		a, err1 := strconv.ParseFloat(in, 64)
		b, err2 := strconv.ParseFloat(out, 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("a price is written MODEL=IN:OUT, not %q", w)
		}
		prices[w[:i]] = map[string]float64{"in": a, "out": b}
	}
	return prices, nil
}

// showStats prints the statistics: what was noticed first, then the numbers.
func showStats(ctx context.Context, c *client, period string, out io.Writer) error {
	type totals struct{ Arrived, Opened, Kept, Minutes int }
	var s struct {
		From, To, Since string
		Totals          totals
		Before          *totals
		Five            struct{ Chosen, Opened, More, Less int }
		Sources         struct {
			All, Broken, Quiet, Never, Loud int
			Top                             []struct {
				Name            string
				Arrived, Opened int
			}
		}
		Memory struct {
			All, Highlights, Notes, Echoes int
			Subjects                       []struct {
				Category     string
				Count, Fresh int
			}
		}
		Asked struct {
			Searches, Questions, Memory map[string]int
			Calls                       int
		}
		Mail     struct{ Newsletters, Letters int }
		OpenTodo struct {
			Linked     bool
			Sent, Done int
		}
		AI struct {
			Requests            int
			TokensIn, TokensOut int64
			Cost                *float64
		}
		Server struct {
			Bytes, Grew     int64
			GrewSince       string
			Fetches, Failed int
		}
		Insights []struct{ Text string }
	}
	if err := c.call(ctx, "GET", statsPath(period), nil, &s); err != nil {
		return err
	}
	was := func(before func(*totals) int) string {
		if s.Before == nil {
			return ""
		}
		return fmt.Sprintf("(%d before)", before(s.Before))
	}
	sum := func(m map[string]int) (n int) {
		for _, v := range m {
			n += v
		}
		return n
	}
	fmt.Fprintf(out, "%s to %s", s.From, s.To)
	if s.Since > s.From {
		fmt.Fprintf(out, ", counted since %s", s.Since)
	}
	fmt.Fprintln(out)
	for _, i := range s.Insights {
		fmt.Fprintf(out, "• %s\n", oneLine(i.Text))
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	row := func(name string, n any, more string) { fmt.Fprintf(t, "%s\t%v\t%s\n", name, n, more) }
	row("arrived", s.Totals.Arrived, was(func(b *totals) int { return b.Arrived }))
	row("opened", s.Totals.Opened, strings.TrimSpace(was(func(b *totals) int { return b.Opened })+fmt.Sprintf(" about %d minutes", s.Totals.Minutes)))
	row("kept", s.Totals.Kept, was(func(b *totals) int { return b.Kept }))
	row("the five", s.Five.Chosen, fmt.Sprintf("%d opened, %d more like this, %d less", s.Five.Opened, s.Five.More, s.Five.Less))
	row("sources", s.Sources.All, fmt.Sprintf("%d never opened, %d quiet, %d broken, %d loud", s.Sources.Never, s.Sources.Quiet, s.Sources.Broken, s.Sources.Loud))
	for _, x := range s.Sources.Top {
		row("  "+oneLine(x.Name), x.Opened, fmt.Sprintf("of %d", x.Arrived))
	}
	row("memory", s.Memory.All, fmt.Sprintf("%d highlights, %d notes, %d echoes", s.Memory.Highlights, s.Memory.Notes, s.Memory.Echoes))
	for _, x := range s.Memory.Subjects {
		name := x.Category
		if name == "" {
			name = "(not placed)"
		}
		row("  "+oneLine(name), x.Count, fmt.Sprintf("+%d", x.Fresh))
	}
	row("searches", sum(s.Asked.Searches), "")
	row("questions", sum(s.Asked.Questions)+sum(s.Asked.Memory), fmt.Sprintf("%d to the memory", sum(s.Asked.Memory)))
	row("agents' calls", s.Asked.Calls, "")
	row("newsletters", s.Mail.Newsletters, fmt.Sprintf("%d letters", s.Mail.Letters))
	if s.OpenTodo.Linked {
		row("to OpenTodo", s.OpenTodo.Sent, fmt.Sprintf("%d done there", s.OpenTodo.Done))
	}
	spent := fmt.Sprintf("%d tokens in, %d out", s.AI.TokensIn, s.AI.TokensOut)
	if s.AI.Cost != nil {
		spent += fmt.Sprintf(", about %.2f at your prices", *s.AI.Cost)
	}
	row("AI requests", s.AI.Requests, spent)
	size := ""
	if s.Server.GrewSince != "" {
		size = fmt.Sprintf("%+.1f MB since %s", float64(s.Server.Grew)/(1<<20), s.Server.GrewSince)
	}
	row("database", fmt.Sprintf("%.1f MB", float64(s.Server.Bytes)/(1<<20)), size)
	row("fetches", s.Server.Fetches, fmt.Sprintf("%d failed", s.Server.Failed))
	return t.Flush()
}
