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

// questionFlags are the flags of otr questions. -rm and -undo are shared with other commands.
type questionFlags struct {
	open, think, rename *string
	bond, why           *string
	add, step, kept     int64
	remove              string
	undo                bool
}

func (q *questionFlags) define(fs *flag.FlagSet) {
	for name, to := range map[string]**string{"new": &q.open, "think": &q.think, "rename": &q.rename, "bond": &q.bond, "why": &q.why} {
		fs.Func(name, "", func(v string) error { *to = &v; return nil })
	}
	fs.Int64Var(&q.add, "add", 0, "")
	fs.Int64Var(&q.step, "step", 0, "")
	fs.Int64Var(&q.kept, "kept", 0, "")
}

type question struct {
	ID               int64
	Question, Answer string
	Articles         int
	In               bool
}

type questionPage struct {
	Question question
	Steps    []struct {
		ID   int64
		Kept *struct {
			ID                   int64
			Title, Source, Quote string
		}
		Bond, Text, AddedBy string
		At                  time.Time
	}
	Next []struct {
		ID            int64
		Title, Source string
	}
}

// run lists, reads or changes the person's questions.
func (q *questionFlags) run(ctx context.Context, c *client, words []string, asJSON bool, raw func(method, path string, body any) error, out io.Writer) error {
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
		var p questionPage
		if err := c.call(ctx, method, path, body, &p); err != nil {
			return err
		}
		return p.print(out)
	}
	switch {
	case q.open != nil:
		body := map[string]string{"question": *q.open}
		if q.think != nil {
			body["answer"] = *q.think
		}
		return page("POST", "/api/v1/questions", body)
	case q.remove != "":
		id, err := strconv.ParseInt(q.remove, 10, 64)
		if err != nil {
			return fmt.Errorf("%q is not a question id", q.remove)
		}
		return change("DELETE", fmt.Sprintf("/api/v1/questions/%d", id), nil, "Question removed. What you kept stays.")
	case q.step != 0:
		path := fmt.Sprintf("/api/v1/steps/%d", q.step)
		if q.undo {
			return change("DELETE", path, nil, "Step removed.")
		}
		body := map[string]string{}
		if q.bond != nil {
			body["bond"] = *q.bond
		}
		if q.why != nil {
			body["text"] = *q.why
		}
		if len(body) == 0 {
			return errors.New("otr questions -step ID with -bond, -why or -undo")
		}
		return change("PATCH", path, body, "Step changed.")
	case q.kept != 0 || len(words) == 0:
		if q.add != 0 || q.think != nil || q.rename != nil {
			return errors.New("name the question: otr questions ID -add KEPT_ID, -think TEXT or -rename QUESTION")
		}
		path := "/api/v1/questions"
		if q.kept != 0 {
			path = fmt.Sprintf("/api/v1/memory/%d/questions", q.kept)
		}
		if asJSON {
			return raw("GET", path, nil)
		}
		return listQuestions(ctx, c, path, out)
	}
	id, err := strconv.ParseInt(words[0], 10, 64)
	if err != nil || len(words) > 1 {
		return fmt.Errorf(`%q is not a question id; to open one: otr questions -new "…"`, strings.Join(words, " "))
	}
	path := fmt.Sprintf("/api/v1/questions/%d", id)
	switch {
	case q.rename != nil:
		return change("PATCH", path, map[string]string{"question": *q.rename}, "Question reworded.")
	case q.add != 0:
		body := map[string]any{"keptId": q.add}
		if q.bond != nil {
			body["bond"] = *q.bond
		}
		if q.why != nil {
			body["text"] = *q.why
		}
		return page("POST", path+"/steps", body)
	case q.think != nil:
		return page("POST", path+"/steps", map[string]any{"text": *q.think})
	}
	return page("GET", path, nil)
}

func listQuestions(ctx context.Context, c *client, path string, out io.Writer) error {
	var r struct{ Questions []question }
	if err := c.call(ctx, "GET", path, nil, &r); err != nil {
		return err
	}
	if len(r.Questions) == 0 {
		fmt.Fprintln(out, `No questions yet. Open one: otr questions -new "…"`)
		return nil
	}
	t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, q := range r.Questions {
		in := ""
		if q.In {
			in = "already in it"
		}
		fmt.Fprintf(t, "%d\t%s\t%d articles\t%s\t%s\n", q.ID, q.Question, q.Articles, q.Answer, in)
	}
	return t.Flush()
}

func (p *questionPage) print(out io.Writer) error {
	fmt.Fprintf(out, "%d  %s\n", p.Question.ID, p.Question.Question)
	if p.Question.Answer != "" {
		fmt.Fprintf(out, "\nNow: %s\n", p.Question.Answer)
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
		fmt.Fprintf(out, "\nCould continue with (otr questions %d -add ID):\n", p.Question.ID)
		for _, k := range p.Next {
			fmt.Fprintf(out, "  %d  %s · %s\n", k.ID, k.Title, k.Source)
		}
	}
	return nil
}
