package main

import (
	"context"
	"fmt"
	"io"
	"strings"
)

// previewWatched says what can be watched of a page for changes, and how to follow each part.
func previewWatched(ctx context.Context, c *client, body map[string]any, out io.Writer) error {
	var r struct {
		Preview struct {
			URL, Title, Followed string
			Parts                []struct{ Watch, Text string }
		}
	}
	if err := c.call(ctx, "POST", "/api/v1/sources/preview", body, &r); err != nil {
		return err
	}
	p := r.Preview
	fmt.Fprintf(out, "%s\n%s\n", p.Title, p.URL)
	for _, part := range p.Parts {
		now := ""
		if part.Watch == p.Followed {
			now = "  (watched now)"
		}
		fmt.Fprintf(out, "\n%s%s\n", part.Watch, now)
		for l := range strings.SplitSeq(part.Text, "\n") {
			fmt.Fprintf(out, "  %s\n", l)
		}
	}
	fmt.Fprintf(out, "\nWatch one with: otr add %s -watch %s\n", shellWord(p.URL), shellWord(p.Parts[0].Watch))
	return nil
}
