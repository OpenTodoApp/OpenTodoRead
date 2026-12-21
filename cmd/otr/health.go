package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
)

// showHealth prints how the server is, what is wrong first.
func showHealth(ctx context.Context, c *client, out io.Writer) error {
	var h struct {
		Version       string
		UptimeSeconds int64
		Ready         bool
		Checks        map[string]string
		Requests      struct {
			Count, Failed uint64
			MedianMS      float64
			P95MS         float64
		}
		Database struct {
			Bytes, WALBytes int64
			Articles, Kept  int
		}
		DiskFreeBytes *uint64
		Sources       struct {
			All, Failing, Due int
			LagSeconds        int64
			Troubled          []struct {
				ID, Name, Error string
				Failures        int
			}
		}
		Search []struct {
			Index          string
			Items, Vectors int
			Bytes          int64
		}
		Jobs []struct {
			Name        string
			Runs        int
			Failures    int
			LastRun     *time.Time
			LastSeconds float64
			LastError   string
		}
		MemoryBytes int64
	}
	if err := c.call(ctx, "GET", "/api/v1/health", nil, &h); err != nil {
		return err
	}
	state := "ready"
	if !h.Ready {
		state = "NOT READY"
		for part, is := range h.Checks {
			if is != "ok" {
				state += ", " + part + " " + is
			}
		}
	}
	mb := func(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }
	fmt.Fprintf(out, "%s: version %s, up %s, %s of memory\n", state, h.Version, (time.Duration(h.UptimeSeconds) * time.Second).String(), mb(h.MemoryBytes))
	fmt.Fprintf(out, "requests: %d, %d failed; half within %.0f ms, 95%% within %.0f ms\n", h.Requests.Count, h.Requests.Failed, h.Requests.MedianMS, h.Requests.P95MS)
	fmt.Fprintf(out, "database: %s (log %s), %d articles, %d kept", mb(h.Database.Bytes), mb(h.Database.WALBytes), h.Database.Articles, h.Database.Kept)
	if h.DiskFreeBytes != nil {
		fmt.Fprintf(out, "; %.1f GB free on the disk", float64(*h.DiskFreeBytes)/(1<<30))
	}
	fmt.Fprintf(out, "\nsources: %d, %d failing, %d due", h.Sources.All, h.Sources.Failing, h.Sources.Due)
	if h.Sources.LagSeconds > 60 {
		fmt.Fprintf(out, ", the first for %s", time.Duration(h.Sources.LagSeconds)*time.Second)
	}
	fmt.Fprintln(out)
	for _, s := range h.Sources.Troubled {
		fmt.Fprintf(out, "  %s  %s: %s (%d times)\n", s.ID, oneLine(s.Name), oneLine(s.Error), s.Failures)
	}
	for _, i := range h.Search {
		fmt.Fprintf(out, "search, %s: %d in %d vectors, %s\n", i.Index, i.Items, i.Vectors, mb(i.Bytes))
	}
	fmt.Fprintln(out, "jobs:")
	for _, j := range h.Jobs {
		last := "not yet"
		if j.LastRun != nil {
			last = fmt.Sprintf("%s in %.2f s", j.LastRun.Local().Format("2006-01-02 15:04:05"), j.LastSeconds)
		}
		fmt.Fprintf(out, "  %-9s %s", j.Name, last)
		if j.Failures > 0 {
			fmt.Fprintf(out, "; FAILED %d times: %s", j.Failures, oneLine(j.LastError))
		}
		fmt.Fprintln(out)
	}
	return nil
}

// oneLine keeps a source's own words on one line of the terminal, without control characters.
func oneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
}
