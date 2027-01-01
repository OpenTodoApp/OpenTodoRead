package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// manyFlags name a list of articles and how to change them.
type manyFlags struct {
	source, label, show, category string
	folder, until                 *string
	except                        []string
	preview                       bool
}

const howToChange = "otr change read|new|later|skip|keep|label NAME|unlabel NAME  ID… | -source ID | -folder NAME | -label NAME | -show LIST  [-not ID] [-preview]; what is kept is kept:ID, for label, unlabel and forget"

// changeMany makes one change to many articles: those named, or everything in a list.
func changeMany(ctx context.Context, c *client, words []string, f manyFlags, asJSON bool, out io.Writer) error {
	if len(words) == 0 {
		return errors.New(howToChange)
	}
	do, words := words[0], words[1:]
	if do == "undo" {
		if len(words) != 1 {
			return errors.New("otr change undo CODE")
		}
		if err := c.call(ctx, "POST", "/api/v1/items/bulk/undo", map[string]string{"undo": words[0]}, nil); err != nil {
			return err
		}
		if !asJSON {
			fmt.Fprintln(out, "Undone.")
		}
		return nil
	}
	in := map[string]any{"do": do}
	switch do {
	case "label", "unlabel":
		if len(words) == 0 {
			return errors.New(howToChange)
		}
		in["label"], words = words[0], words[1:]
	case "keep":
		in["category"] = f.category
	case "later":
		if f.until != nil {
			when, err := laterUntil(*f.until, time.Now())
			if err != nil {
				return err
			}
			in["until"] = when
		}
	}
	var except, list, kept []int64
	for _, side := range []struct {
		words []string
		ids   *[]int64
	}{{f.except, &except}, {words, &list}} {
		for _, w := range side.words {
			w, isKept := strings.CutPrefix(w, "kept:")
			id, err := strconv.ParseInt(w, 10, 64)
			if err != nil {
				return fmt.Errorf("%q is not an article id", w)
			}
			if isKept || do == "forget" {
				kept = append(kept, id)
				continue
			}
			*side.ids = append(*side.ids, id)
		}
	}
	named := f.source != "" || f.folder != nil || f.label != "" || f.show != ""
	if named == (len(list)+len(kept) > 0) {
		return errors.New(howToChange)
	}
	if named {
		q := url.Values{}
		for name, v := range map[string]string{"source": f.source, "label": f.label, "show": f.show} {
			if v != "" {
				q.Set(name, v)
			}
		}
		if f.folder != nil {
			q.Set("folder", *f.folder)
		}
		var r struct{ IDs []int64 }
		if err := c.call(ctx, "GET", "/api/v1/items/ids?"+q.Encode(), nil, &r); err != nil {
			return err
		}
		list = r.IDs
	}
	list = slices.DeleteFunc(list, func(id int64) bool { return slices.Contains(except, id) })
	var r changed
	if f.preview {
		if asJSON {
			reach := map[string]any{"ids": list}
			if len(kept) > 0 {
				reach["kept"] = kept
			}
			return json.NewEncoder(out).Encode(reach)
		}
		_, err := fmt.Fprintf(out, "It would reach %d articles.\n", len(list)+len(kept))
		return err
	}
	if len(list)+len(kept) > 0 {
		in["ids"] = list
		if len(kept) > 0 {
			in["kept"] = kept
		}
		if err := c.call(ctx, "POST", "/api/v1/items/bulk", in, &r); err != nil {
			return err
		}
	}
	return printChanged(out, r, asJSON)
}

// changed is what a change to many articles answers.
type changed struct {
	Changed int              `json:"changed"`
	Kept    map[string]int64 `json:"kept,omitempty"`
	Undo    string           `json:"undo,omitempty"`
}

func printChanged(out io.Writer, r changed, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(out).Encode(r)
	}
	fmt.Fprintf(out, "%d changed.\n", r.Changed)
	if r.Undo != "" {
		fmt.Fprintf(out, "Take it back with: otr change undo %s\n", r.Undo)
	}
	return nil
}

// skipTheRest skips what is left of the days the person was away.
func skipTheRest(ctx context.Context, c *client, asJSON bool, out io.Writer) error {
	var r changed
	if err := c.call(ctx, "POST", "/api/v1/today/skip-rest", nil, &r); err != nil {
		return err
	}
	return printChanged(out, r, asJSON)
}
