package transcript

import (
	"math"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
)

// readerStart is what Readwise Reader puts on each piece of a video's transcript: the second it is said at.
const readerStart = "data-rw-start"

// FromReader reads the text of a video as a Readwise Reader library has it; nil when it says no times. The words are all
// kept as they are, so that what a person highlighted in them is still there. Reader may have a second version of them,
// written again by a machine, in a script: it is left out.
func FromReader(page string) []Line {
	if !strings.Contains(page, readerStart) {
		return nil
	}
	doc, err := xhtml.Parse(strings.NewReader(page))
	if err != nil {
		return nil
	}
	var out []Line
	size, timed := 0, false
	add := func(at int, text string) {
		text = oneLine(text)
		size += len(text)
		if text == "" || size > maxText {
			return
		}
		if n := len(out) - 1; at < 0 && n >= 0 { // words outside the pieces go on from the last
			out[n].Text += " " + text
			return
		}
		out, timed = append(out, Line{At: at, Text: text}), timed || at >= 0
	}
	var walk func(n *xhtml.Node)
	walk = func(n *xhtml.Node) {
		switch {
		case n.Type == xhtml.TextNode:
			add(-1, n.Data)
			return
		case n.Type == xhtml.ElementNode && (n.Data == "head" || n.Data == "script" || n.Data == "style"):
			return
		}
		for _, a := range n.Attr {
			if a.Key == readerStart {
				if at, err := strconv.ParseFloat(a.Val, 64); err == nil && !math.IsNaN(at) {
					add(whole(at), textOf(n))
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if !timed {
		return nil
	}
	return out
}
