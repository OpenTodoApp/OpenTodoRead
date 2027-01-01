package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
)

// shaping is what otr labels does to the collections themselves.
type shaping struct {
	makes, arranges, renames, merges, removes bool
	hue                                       *string
}

func (sh shaping) any() bool {
	return sh.makes || sh.arranges || sh.renames || sh.merges || sh.removes || sh.hue != nil
}

var errShaping = errors.New("otr labels -make NAME [-hue COLOR] | -rename NAME NEW | -merge NAME INTO | -hue COLOR NAME | -arrange [NAME]… | -remove NAME")

// shapeLabels makes, renames, joins, colours, orders or removes a collection. raw prints the answer as it is, when that
// is what is asked for.
func shapeLabels(ctx context.Context, c *client, words []string, sh shaping, raw func(method, path string, body any) error, out io.Writer) error {
	need := 1
	if sh.renames || sh.merges {
		need = 2
	}
	if !sh.arranges && len(words) != need {
		return errShaping
	}
	method, path, body := "PATCH", "/api/v1/labels", map[string]any{}
	var send any = body
	if sh.hue != nil {
		body["hue"] = *sh.hue
	}
	switch {
	case sh.arranges:
		method, body["labels"] = "PUT", append([]string{}, words...)
	case sh.makes:
		method, body["label"] = "POST", words[0]
	default:
		path += "/" + url.PathEscape(words[0])
		if sh.removes {
			method, send = "DELETE", nil
		} else if need == 2 {
			body["to"], body["merge"] = words[1], sh.merges
		}
	}
	if raw != nil {
		return raw(method, path, send)
	}
	var done struct {
		Label   string
		Changed int
		Undo    string
	}
	if err := c.call(ctx, method, path, send, &done); err != nil {
		return err
	}
	switch {
	case sh.arranges:
		fmt.Fprintln(out, "In your order.")
	case sh.removes:
		fmt.Fprintf(out, "%s is gone; %d filed there stay in Read.\n", done.Label, done.Changed)
	case need == 2:
		fmt.Fprintf(out, "%s is now %s, with %d in it.\n", words[0], done.Label, done.Changed)
	default:
		fmt.Fprintln(out, done.Label)
	}
	if done.Undo != "" {
		fmt.Fprintf(out, "To take it back: otr change undo %s\n", done.Undo)
	}
	return nil
}
