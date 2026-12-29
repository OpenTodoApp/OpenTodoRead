package main

import (
	"context"
	"fmt"
	"io"

	"github.com/OpenTodoApp/OpenTodoRead/internal/diff"
)

// changes is otr read ID -changes: what changed in an article since it came out.
func (c *client) changes(ctx context.Context, out io.Writer, path string) error {
	var r struct {
		Title      []diff.Part
		Paragraphs []diff.Paragraph
	}
	if err := c.call(ctx, "GET", path, nil, &r); err != nil {
		return err
	}
	if len(r.Title)+len(r.Paragraphs) == 0 {
		fmt.Fprintln(out, "Nothing changed since it came out, as far as Read saw.")
		return nil
	}
	if len(r.Title) > 0 {
		fmt.Fprintf(out, "%s\n\n", diff.Marked(r.Title))
	}
	for _, p := range r.Paragraphs {
		if p.Same > 0 {
			fmt.Fprint(out, "…\n")
		}
		fmt.Fprintln(out, diff.Marked(p.Parts))
	}
	return nil
}
