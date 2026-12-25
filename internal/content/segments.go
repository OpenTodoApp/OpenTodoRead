package content

import (
	"bytes"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Segments is the HTML of an article that Clean made safe, taken apart to be translated: its runs of words, each on its
// own, and where they go. What is not words (images, code, addresses) never leaves and cannot be changed by who
// translates: in a run, an element with attributes has only its number.
type Segments struct {
	Texts []string
	body  *html.Node
	runs  []run
}

type run struct {
	parent *html.Node
	nodes  []*html.Node
	own    []*html.Node // its elements with attributes, by number from 1
}

var inline = map[string]bool{"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true, "br": true, "cite": true, "code": true, "del": true, "dfn": true,
	"em": true, "i": true, "img": true, "ins": true, "kbd": true, "mark": true, "q": true, "s": true, "samp": true, "small": true, "span": true,
	"strike": true, "strong": true, "sub": true, "sup": true, "time": true, "tt": true, "u": true, "var": true, "wbr": true}

// Split takes safe apart.
func Split(safe string) *Segments {
	s := &Segments{}
	doc, err := html.Parse(strings.NewReader("<body>" + safe))
	if err != nil {
		return s
	}
	if s.body = find(doc, "body"); s.body != nil {
		s.walk(s.body)
	}
	return s
}

func (s *Segments) walk(n *html.Node) {
	if n.Data == "pre" { // code is the same in every language
		return
	}
	var now []*html.Node
	end := func() {
		if words(now) {
			r := run{parent: n, nodes: now}
			var out bytes.Buffer
			for _, x := range now {
				_ = html.Render(&out, r.bare(x))
			}
			s.runs, s.Texts = append(s.runs, r), append(s.Texts, strings.TrimSpace(out.String()))
		}
		now = nil
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if flows(c) {
			now = append(now, c)
			continue
		}
		end()
		if c.Type == html.ElementNode {
			s.walk(c)
		}
	}
	end()
}

// flows says whether a node is part of a line of text, with all that is in it.
func flows(n *html.Node) bool {
	if n.Type == html.TextNode {
		return true
	}
	if n.Type != html.ElementNode || !inline[n.Data] {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if !flows(c) {
			return false
		}
	}
	return true
}

func words(nodes []*html.Node) bool {
	for _, n := range nodes {
		if n.Type == html.TextNode && strings.IndexFunc(n.Data, unicode.IsLetter) >= 0 {
			return true
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if words([]*html.Node{c}) {
				return true
			}
		}
	}
	return false
}

// bare is a copy of n in which an element that has attributes has its number instead.
func (r *run) bare(n *html.Node) *html.Node {
	c := &html.Node{Type: n.Type, Data: n.Data, DataAtom: n.DataAtom}
	if len(n.Attr) > 0 {
		r.own = append(r.own, n)
		c.Attr = []html.Attribute{{Key: "n", Val: strconv.Itoa(len(r.own))}}
	}
	for x := n.FirstChild; x != nil; x = x.NextSibling {
		c.AppendChild(r.bare(x))
	}
	return c
}

// Join is the HTML with the texts given in the place of theirs, by their place in Texts; one not given stays as it is.
// It can be called once.
func (s *Segments) Join(texts map[int]string) string {
	if s.body == nil {
		return ""
	}
	for i, r := range s.runs {
		text, ok := texts[i]
		if !ok || strings.TrimSpace(text) == "" {
			continue
		}
		given, err := html.ParseFragment(strings.NewReader(text), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
		if err != nil {
			continue
		}
		used := map[int]bool{}
		put := func(n *html.Node) { r.parent.InsertBefore(n, r.nodes[0]) }
		for _, g := range given {
			for _, n := range r.dressed(g, used) {
				put(n)
			}
		}
		for n, o := range r.own { // a picture, or a place that links go to, is not lost for having been forgotten
			if (o.Data == "img" || o.Data == "a" && o.FirstChild == nil) && !used[n+1] {
				put(&html.Node{Type: o.Type, Data: o.Data, DataAtom: o.DataAtom, Attr: o.Attr})
			}
		}
		for _, n := range r.nodes {
			r.parent.RemoveChild(n)
		}
	}
	var out bytes.Buffer
	for c := s.body.FirstChild; c != nil; c = c.NextSibling {
		_ = html.Render(&out, c)
	}
	return out.String()
}

// dressed is what was given as this server shows it: its words, the elements of a line of text without attributes, and
// those of the original, by number, with their own. Of anything else only the words stay.
func (r *run) dressed(n *html.Node, used map[int]bool) []*html.Node {
	switch n.Type {
	case html.TextNode:
		return []*html.Node{{Type: html.TextNode, Data: n.Data}}
	case html.ElementNode:
	default:
		return nil
	}
	if n.Data == "script" || n.Data == "style" {
		return nil
	}
	var in []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		in = append(in, r.dressed(c, used)...)
	}
	out := &html.Node{Type: html.ElementNode, Data: n.Data, DataAtom: n.DataAtom}
	of := 0
	for _, a := range n.Attr {
		if a.Key == "n" {
			of, _ = strconv.Atoi(a.Val)
		}
	}
	switch {
	case of > 0 && of <= len(r.own) && !used[of] && r.own[of-1].Data == n.Data:
		used[of], out.Attr = true, r.own[of-1].Attr
	case !inline[n.Data] || n.Data == "a" || n.Data == "img":
		return in
	}
	for _, c := range in {
		out.AppendChild(c)
	}
	return []*html.Node{out}
}
