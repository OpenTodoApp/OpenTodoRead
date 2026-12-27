package content

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// InFile is the address of something inside a file the person brought: its host, which is nowhere, names the file.
var InFile = regexp.MustCompile(`^https://([0-9a-f]{64})\.file\.invalid/`)

var imageInFile = regexp.MustCompile(`<img [^>]*file\.invalid[^>]*>`)

// Piece is a part of a file the person brought, as HTML. Name is its own inside the file, which its addresses are
// relative to. One that is Aside is out of the file's order: it is read, at the end, when another links to it.
type Piece struct {
	Name, HTML string
	Aside      bool
}

// CleanFile is Clean of the pieces of a file with this hash, as one text. A link to a place in the file goes there
// (#in-1, an id only this function gives); of one to anything else in it only the words stay. Its images do when the file
// has them inside (images). Of the chapters it gives those that lead to a place in the text, with its id.
func CleanFile(pieces []Piece, chapters []Chapter, hash string, images bool, signer Signer) (safe, plain string, contents []Chapter) {
	in := placesOf(pieces, hash)
	chapters = in.lead(chapters)
	var parts, texts []string
	starts := ""
	for _, i := range in.order {
		if id := in.ids[place{i, ""}]; id != "" {
			starts += `<a id="` + id + `"></a>`
		}
		doc, err := html.Parse(strings.NewReader("<body>" + pieces[i].HTML))
		if err != nil {
			continue
		}
		in.write(doc, i)
		h, t := clean(doc, in.base(i), signer)
		if !images {
			h = imageInFile.ReplaceAllString(h, "")
		}
		if h == "" { // a link to it goes to what comes next
			continue
		}
		parts, texts, starts = append(parts, starts+h), append(texts, t), ""
	}
	safe = strings.Join(parts, "\n<hr>\n")
	return safe, Shorten(strings.TrimSpace(strings.Join(texts, " ")), MaxText), inText(chapters, safe)
}

// place is a place in a file: an element of a piece by its id, or where the piece starts.
type place struct {
	piece int
	id    string
}

// places are those the links of a file go to.
type places struct {
	pieces []Piece
	host   string
	named  map[string]int   // a piece by its name
	has    map[place]bool   // the elements with an id
	ids    map[place]string // the id that each place linked to has in the text
	put    map[place]bool   // those already in the text: an id is of one element
	order  []int            // the pieces read
}

func placesOf(pieces []Piece, hash string) *places {
	in := &places{pieces: pieces, host: hash + ".file.invalid", named: map[string]int{}, has: map[place]bool{}, ids: map[place]string{}, put: map[place]bool{}}
	links := make([][]string, len(pieces))
	for i, p := range pieces {
		if _, twice := in.named[p.Name]; !twice {
			in.named[p.Name] = i
		}
		if !p.Aside {
			in.order = append(in.order, i)
		}
		z := html.NewTokenizer(strings.NewReader(p.HTML))
		for k := z.Next(); k != html.ErrorToken; k = z.Next() {
			if k != html.StartTagToken && k != html.SelfClosingTagToken {
				continue
			}
			t := z.Token()
			for _, a := range t.Attr {
				if a.Key == "href" {
					links[i] = append(links[i], a.Val)
				} else if names(t.Data, a) {
					in.has[place{i, a.Val}] = true
				}
			}
		}
	}
	read := map[int]bool{}
	for n := 0; n < len(in.order); n++ { // it grows by the pieces aside that are linked to
		for _, href := range links[in.order[n]] {
			to, inside, found := in.find(in.order[n], href)
			if !inside || !found {
				continue
			}
			in.id(to)
			if pieces[to.piece].Aside && !read[to.piece] {
				read[to.piece], in.order = true, append(in.order, to.piece)
			}
		}
	}
	return in
}

// id is the id of a place in the text, a new one when nothing led to it yet.
func (in *places) id(to place) string {
	if in.ids[to] == "" {
		in.ids[to] = "in-" + strconv.Itoa(len(in.ids)+1)
	}
	return in.ids[to]
}

// names says whether an attribute names its element as a place to go to; older books do it with <a name>.
func names(tag string, a html.Attribute) bool {
	return a.Val != "" && (a.Key == "id" || a.Key == "name" && tag == "a")
}

func (in *places) base(piece int) *url.URL {
	return &url.URL{Scheme: "https", Host: in.host, Path: "/" + in.pieces[piece].Name}
}

// find is the place a link of a piece goes to: whether it is inside a file, and whether there is such a place in this one.
func (in *places) find(from int, href string) (to place, inside, found bool) {
	u, err := in.base(from).Parse(strings.TrimSpace(href))
	if err != nil || !InFile.MatchString(u.String()) {
		return place{}, false, false
	}
	to, ok := in.at(u)
	return to, true, ok && (to.id == u.Fragment || to.piece != from)
}

// at is the place of an address in this file. A chapter without the place named is still the chapter.
func (in *places) at(u *url.URL) (to place, ok bool) {
	piece, ok := in.named[strings.TrimPrefix(u.Path, "/")]
	if !ok || u.Host != in.host {
		return place{}, false
	}
	if to = (place{piece, u.Fragment}); !in.has[to] {
		to.id = ""
	}
	return to, true
}

// dropped are the elements that Clean takes away around what they hold: a place there is one inside them.
var dropped = map[string]bool{"nav": true, "main": true, "header": true, "footer": true, "address": true, "center": true, "font": true, "big": true}

// write gives the elements of a piece the ids of their places, and no other, and its links those they go to.
func (in *places) write(n *html.Node, piece int) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		in.write(c, piece)
	}
	if n.Type != html.ElementNode {
		return
	}
	kept, id := n.Attr[:0], ""
	for _, a := range n.Attr {
		switch {
		case names(n.Data, a):
			if at := (place{piece, a.Val}); in.ids[at] != "" && !in.put[at] && id == "" {
				id, in.put[at] = in.ids[at], true
			}
			continue
		case a.Key == "id":
			continue
		case a.Key == "href":
			if to, inside, found := in.find(piece, a.Val); found {
				a.Val = "#" + in.ids[to]
			} else if inside {
				continue
			}
		}
		kept = append(kept, a)
	}
	n.Attr = kept
	switch own := (html.Attribute{Key: "id", Val: id}); {
	case id == "":
	case dropped[n.Data]:
		n.InsertBefore(&html.Node{Type: html.ElementNode, Data: "a", Attr: []html.Attribute{own}}, n.FirstChild)
	default:
		n.Attr = append(n.Attr, own)
	}
}
