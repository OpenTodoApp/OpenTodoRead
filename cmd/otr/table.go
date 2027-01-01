package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

type tableCard struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Words  string `json:"words"`
	Item   int64  `json:"itemId"`
	Kept   int64  `json:"keptId"`
	Mark   int64  `json:"markId"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

type table struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	About   string          `json:"about"` // in a list, what is on one without a name
	Cards   json.RawMessage `json:"cards"` // how many in a list, and which in one
	Written bool            `json:"written"`
	Groups  [][]string      `json:"groups"`
}

// tableCommand is otr table: the free spaces where a person lays out articles, highlights and notes. Its flags are its own.
func tableCommand(ctx context.Context, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("table", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "")
	fresh := fs.Bool("new", false, "")
	rm := fs.String("rm", "", "")
	text := fs.Bool("text", false, "")
	offers := fs.Bool("offers", false, "")
	q := fs.String("q", "", "")
	arrange := fs.String("arrange", "", "")
	lay, change, cards := map[string]any{}, map[string]any{}, []map[string]any{}
	for name, field := range map[string]string{"lay": "items", "kept": "kept", "mark": "marks"} {
		fs.Func(name, "", func(v string) error {
			list, _ := lay[field].([]int64)
			for _, one := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }) {
				id, err := strconv.ParseInt(one, 10, 64)
				if err != nil {
					return fmt.Errorf("%q is no id", one)
				}
				list = append(list, id)
			}
			lay[field] = list
			return nil
		})
	}
	fs.Func("collection", "", func(v string) error { lay["collection"] = v; return nil })
	fs.BoolFunc("highlights", "", func(v string) error { lay["highlights"] = v == "true"; return nil })
	fs.Func("name", "", func(v string) error { change["name"] = v; return nil })
	for _, kind := range []string{"note", "heading"} {
		fs.Func(kind, "", func(v string) error {
			cards = append(cards, map[string]any{"id": fmt.Sprintf("otr-%d-%d", time.Now().UnixMilli(), len(cards)), "kind": kind, "words": v})
			return nil
		})
	}
	fs.Func("off", "", func(v string) error { cards = append(cards, map[string]any{"id": v, "off": true}); return nil })
	var said []string
	for {
		if err := fs.Parse(args); err != nil {
			return fmt.Errorf("%w\n\n%s", err, usage)
		}
		if fs.NArg() == 0 {
			break
		}
		said, args = append(said, fs.Arg(0)), fs.Args()[1:]
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	c := &client{cfg, &http.Client{Timeout: 5 * time.Minute}}
	name := strings.Join(said, " ")
	show := func(id string) error {
		var raw json.RawMessage
		if err := c.call(ctx, "GET", "/api/v1/tables/"+url.PathEscape(id), nil, &raw); err != nil {
			return err
		}
		if *asJSON {
			_, err := fmt.Fprintf(out, "%s\n", raw)
			return err
		}
		return printTable(out, raw)
	}
	switch {
	case *fresh:
		if name != "" {
			lay["name"] = name
		}
		var t table
		if err := c.call(ctx, "POST", "/api/v1/tables", lay, &t); err != nil {
			return err
		}
		delete(lay, "name")
		if err := tableChanges(ctx, c, t.ID, nil, change, cards, *arrange); err != nil {
			return err
		}
		return show(t.ID)
	case *rm != "":
		t, err := findTable(ctx, c, *rm)
		if err != nil {
			return err
		}
		if err := c.call(ctx, "DELETE", "/api/v1/tables/"+url.PathEscape(t.ID), nil, nil); err != nil {
			return err
		}
		if !*asJSON {
			fmt.Fprintf(out, "Removed %s. Its articles and highlights stay where they are.\n", t.called())
		}
		return nil
	case name != "":
		t, err := findTable(ctx, c, name)
		if err != nil {
			return err
		}
		at := "/api/v1/tables/" + url.PathEscape(t.ID)
		switch {
		case *text:
			var raw json.RawMessage
			if err := c.call(ctx, "GET", at+"/text?lang="+url.QueryEscape(language()), nil, &raw); err != nil {
				return err
			}
			_, err = out.Write(raw)
			return err
		case *offers || *q != "":
			var r struct{ Cards []tableCard }
			if err := c.call(ctx, "GET", at+"/offers?q="+url.QueryEscape(*q), nil, &r); err != nil {
				return err
			}
			if *asJSON {
				return json.NewEncoder(out).Encode(map[string]any{"cards": r.Cards})
			}
			if len(r.Cards) == 0 {
				fmt.Fprintln(out, "Nothing else of yours is close to it.")
			}
			return printCards(out, r.Cards)
		}
		if err := tableChanges(ctx, c, t.ID, lay, change, cards, *arrange); err != nil {
			return err
		}
		return show(t.ID)
	case len(lay)+len(change)+len(cards) > 0 || *text || *offers || *arrange != "":
		return errors.New("say which table: otr table ID …, or otr table -new NAME …")
	}
	all, err := listTables(ctx, c)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(out).Encode(map[string]any{"tables": all})
	}
	if len(all) == 0 {
		fmt.Fprintln(out, "None yet. Make one: otr table -new \"Why cities grow\" -collection Cities -highlights")
		return nil
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, t := range all {
		more := ""
		if t.Written {
			more = "with a text"
		}
		fmt.Fprintf(w, "%s\t%s\t%s cards\t%s\n", t.ID, t.called(), t.Cards, more)
	}
	return w.Flush()
}

func tableChanges(ctx context.Context, c *client, id string, lay, change map[string]any, cards []map[string]any, arrange string) error {
	at := "/api/v1/tables/" + url.PathEscape(id)
	if len(lay) > 0 {
		if err := c.call(ctx, "POST", at+"/cards", lay, nil); err != nil {
			return err
		}
	}
	if len(cards) > 0 {
		// A note goes under what is on the table, at its left edge.
		var t struct {
			Cards []struct{ X, Y int }
		}
		if err := c.call(ctx, "GET", at, nil, &t); err != nil {
			return err
		}
		x, y := 0, 0
		for i, on := range t.Cards {
			if i == 0 || on.X < x {
				x = on.X
			}
			if on.Y+260 > y {
				y = on.Y + 260
			}
		}
		n := 0
		for _, card := range cards {
			if card["kind"] != nil {
				card["x"], card["y"] = x+n*256, y
				n++
			}
		}
		change["cards"] = cards
	}
	if len(change) > 0 {
		if err := c.call(ctx, "PATCH", at, change, nil); err != nil {
			return err
		}
	}
	if arrange != "" {
		return c.call(ctx, "POST", at+"/arrange", map[string]any{"by": arrange}, nil)
	}
	return nil
}

func (t *table) called() string {
	if t.Name == "" && t.About != "" {
		return "Untitled: " + t.About
	}
	if t.Name == "" {
		return "Untitled table"
	}
	return t.Name
}

func listTables(ctx context.Context, c *client) ([]table, error) {
	var r struct{ Tables []table }
	err := c.call(ctx, "GET", "/api/v1/tables", nil, &r)
	return r.Tables, err
}

// findTable is the table with this id, or this name.
func findTable(ctx context.Context, c *client, idOrName string) (*table, error) {
	all, err := listTables(ctx, c)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].ID == idOrName || strings.EqualFold(all[i].Name, idOrName) {
			return &all[i], nil
		}
	}
	return nil, fmt.Errorf("there is no table %q; otr table lists them", idOrName)
}

func printTable(out io.Writer, raw json.RawMessage) error {
	var t table
	var cards []tableCard
	if err := json.Unmarshal(raw, &t); err != nil {
		return err
	}
	if err := json.Unmarshal(t.Cards, &cards); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s (%s)\n", t.called(), t.ID)
	if len(t.Groups) == 0 {
		fmt.Fprintf(out, "Nothing on it yet. What you have: otr table %s -offers\n", t.ID)
	}
	by := map[string]tableCard{}
	for _, c := range cards {
		by[c.ID] = c
	}
	for _, g := range t.Groups {
		fmt.Fprintln(out)
		of := []tableCard{}
		for _, id := range g {
			of = append(of, by[id])
		}
		if err := printCards(out, of); err != nil {
			return err
		}
	}
	return nil
}

func printCards(out io.Writer, cards []tableCard) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	for _, c := range cards {
		id := c.ID
		if id == "" { // it is offered: what to lay it with
			switch {
			case c.Kind == "quote":
				id = fmt.Sprintf("-mark %d", c.Mark)
			case c.Item > 0:
				id = fmt.Sprintf("-lay %d", c.Item)
			default:
				id = fmt.Sprintf("-kept %d", c.Kept)
			}
		}
		says := strings.Join(strings.Fields(c.Words), " ")
		switch c.Kind {
		case "quote":
			says = "“" + says + "” " + c.Title
		case "article":
			says = c.Title + " · " + c.Source
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", id, c.Kind, says)
	}
	return w.Flush()
}
