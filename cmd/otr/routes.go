package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

// routeFlags are the flags of otr routes. -rm and -undo are shared with other commands.
type routeFlags struct {
	open, think, rename *string
	bond, why           *string
	add, step, kept     int64
	place, turn         int
	remove              string
	undo                bool
}

func (q *routeFlags) define(fs *flag.FlagSet) {
	for name, to := range map[string]**string{"new": &q.open, "think": &q.think, "rename": &q.rename, "bond": &q.bond, "why": &q.why} {
		fs.Func(name, "", func(v string) error { *to = &v; return nil })
	}
	fs.Int64Var(&q.add, "add", 0, "")
	fs.Int64Var(&q.step, "step", 0, "")
	fs.Int64Var(&q.kept, "kept", 0, "")
	fs.IntVar(&q.place, "place", 0, "")
	fs.IntVar(&q.turn, "turn", 0, "")
}

type route struct {
	ID            int64
	Title, Answer string
	Articles      int
	In            bool
}

type routePage struct {
	Route route
	Steps []struct {
		ID   int64
		Kept *struct {
			ID                   int64
			Title, Source, Quote string
		}
		Bond, Text, AddedBy string
		At                  time.Time
	}
	Next []struct {
		Kind string
		Kept struct {
			ID            int64
			Title, Source string
		}
	}
}

// run lists, reads or changes the person's routes.
func (q *routeFlags) run(ctx context.Context, c *client, words []string, asJSON bool, raw func(method, path string, body any) error, out io.Writer) error {
	// A change without an answer to show: rewording, removing, a step.
	change := func(method, path string, body any, done string) error {
		if err := c.call(ctx, method, path, body, nil); err != nil {
			return err
		}
		if !asJSON {
			fmt.Fprintln(out, done)
		}
		return nil
	}
	page := func(method, path string, body any) error {
		if asJSON {
			return raw(method, path, body)
		}
		var p routePage
		if err := c.call(ctx, method, path, body, &p); err != nil {
			return err
		}
		return p.print(out)
	}
	switch {
	case q.open != nil:
		body := map[string]string{"title": *q.open}
		if q.think != nil {
			body["answer"] = *q.think
		}
		return page("POST", "/api/v1/routes", body)
	case q.remove != "":
		id, err := strconv.ParseInt(q.remove, 10, 64)
		if err != nil {
			return fmt.Errorf("%q is not a route id", q.remove)
		}
		return change("DELETE", fmt.Sprintf("/api/v1/routes/%d", id), nil, "Route removed. What you kept stays.")
	case q.step != 0:
		path := fmt.Sprintf("/api/v1/steps/%d", q.step)
		if q.undo {
			return change("DELETE", path, nil, "Step removed.")
		}
		body := map[string]any{}
		if q.place > 0 {
			body["place"] = q.place - 1
		}
		if q.bond != nil {
			body["bond"] = *q.bond
		}
		if q.why != nil {
			body["text"] = *q.why
		}
		if len(body) == 0 {
			return errors.New("otr routes -step ID with -bond, -why, -place or -undo")
		}
		return change("PATCH", path, body, "Step changed.")
	case q.kept != 0 || len(words) == 0:
		if q.add != 0 || q.think != nil || q.rename != nil {
			return errors.New("name the route: otr routes ID -add KEPT_ID, -think TEXT or -rename TITLE")
		}
		path := "/api/v1/routes"
		if q.kept != 0 {
			path = fmt.Sprintf("/api/v1/memory/%d/routes", q.kept)
		}
		if asJSON {
			return raw("GET", path, nil)
		}
		return listRoutes(ctx, c, path, out)
	}
	id, err := strconv.ParseInt(words[0], 10, 64)
	if err != nil || len(words) > 1 {
		return fmt.Errorf(`%q is not a route id; to open one: otr routes -new "…"`, strings.Join(words, " "))
	}
	path := fmt.Sprintf("/api/v1/routes/%d", id)
	switch {
	case q.rename != nil:
		return change("PATCH", path, map[string]string{"title": *q.rename}, "Route reworded.")
	case q.add != 0:
		body := map[string]any{"keptId": q.add}
		if q.bond != nil {
			body["bond"] = *q.bond
		}
		if q.why != nil {
			body["text"] = *q.why
		}
		if q.place > 0 {
			body["place"] = q.place - 1
		}
		return page("POST", path+"/steps", body)
	case q.think != nil:
		return page("POST", path+"/steps", map[string]any{"text": *q.think})
	}
	if q.turn > 0 {
		path += fmt.Sprintf("?turn=%d", q.turn)
	}
	return page("GET", path, nil)
}

func listRoutes(ctx context.Context, c *client, path string, out io.Writer) error {
	var r struct{ Routes []route }
	if err := c.call(ctx, "GET", path, nil, &r); err != nil {
		return err
	}
	if len(r.Routes) == 0 {
		fmt.Fprintln(out, `No routes yet. Open one: otr routes -new "…"`)
		return nil
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, q := range r.Routes {
		in := ""
		if q.In {
			in = "already in it"
		}
		fmt.Fprintf(t, "%d\t%s\t%d articles\t%s\t%s\n", q.ID, q.Title, q.Articles, q.Answer, in)
	}
	return t.Flush()
}

func (p *routePage) print(out io.Writer) error {
	fmt.Fprintf(out, "%d  %s\n", p.Route.ID, p.Route.Title)
	if p.Route.Answer != "" {
		fmt.Fprintf(out, "\nNow: %s\n", p.Route.Answer)
	}
	for _, s := range p.Steps {
		by := ""
		if s.AddedBy == "ai" {
			by = " (added by an AI)"
		}
		day := s.At.Local().Format("2 Jan 2006")
		if s.Kept == nil {
			fmt.Fprintf(out, "\n[%d] %s, thought%s: %s\n", s.ID, day, by, s.Text)
			continue
		}
		fmt.Fprintf(out, "\n[%d] %s, %s · %s (otr kept %d)%s\n", s.ID, day, s.Kept.Title, s.Kept.Source, s.Kept.ID, by)
		if s.Kept.Quote != "" {
			fmt.Fprintf(out, "    “%s”\n", s.Kept.Quote)
		}
		if why := strings.TrimSpace(s.Bond + " " + s.Text); s.Bond != "" && s.Text != "" {
			fmt.Fprintf(out, "    %s: %s\n", s.Bond, s.Text)
		} else if why != "" {
			fmt.Fprintf(out, "    %s\n", why)
		}
	}
	if len(p.Next) > 0 {
		fmt.Fprintf(out, "\nCould continue with (otr routes %d -add ID):\n", p.Route.ID)
		for _, k := range p.Next {
			fmt.Fprintf(out, "  %-4s  %d  %s · %s\n", k.Kind, k.Kept.ID, k.Kept.Title, k.Kept.Source)
		}
	}
	return nil
}
