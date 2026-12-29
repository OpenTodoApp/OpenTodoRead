package content

import (
	"net/url"
	"regexp"
	"slices"
)

// Chapter is an entry of the contents of a book, which anyone can write. Depth is how many entries it is under. At is
// where it leads: a link from the top of the file (/text/one.xhtml#p1) before CleanFile, the id of an element after.
type Chapter struct {
	Name  string `json:"name"`
	Depth int    `json:"depth"`
	At    string `json:"at"`
}

// How long a name is, how many there are and how deep they go; the app holds the headings of a text to the same.
const (
	longestChapter = 120
	mostChapters   = 300
	deepestChapter = 3
)

// lead gives each chapter the id of the place it leads to, or none. A page out of the book's order is not brought into
// the text by its contents, only by a link in what is read.
func (in *places) lead(chapters []Chapter) []Chapter {
	read := map[int]bool{}
	for _, i := range in.order {
		read[i] = true
	}
	out := slices.Clone(chapters)
	for i, c := range out {
		out[i].At = ""
		u, err := url.Parse(c.At)
		if c.At == "" || err != nil || u.IsAbs() || u.Host != "" {
			continue
		}
		u.Host = in.host
		if to, ok := in.at(u); ok && read[to.piece] {
			out[i].At = in.id(to)
		}
	}
	return out
}

var idInText = regexp.MustCompile(`<[a-z][^>]* id="(in-\d+)"`)

// inText are the chapters whose place is in the text, within the limits. A part that leads nowhere itself starts where
// the first chapter under it does.
func inText(chapters []Chapter, safe string) []Chapter {
	if len(chapters) == 0 {
		return nil
	}
	there := map[string]bool{}
	for _, m := range idInText.FindAllStringSubmatch(safe, -1) {
		there[m[1]] = true
	}
	var all []Chapter // the last one first
	for _, c := range slices.Backward(chapters) {
		if !there[c.At] {
			if len(all) == 0 || all[len(all)-1].Depth <= c.Depth {
				continue
			}
			c.At = all[len(all)-1].At
		}
		c.Name = Line(c.Name, longestChapter)
		all = append(all, c)
	}
	slices.Reverse(all)
	// Of too many, the deepest go first.
	for deep := deepestChapter; ; deep-- {
		kept := slices.DeleteFunc(slices.Clone(all), func(c Chapter) bool { return c.Depth >= deep })
		if deep == 1 || len(kept) <= mostChapters {
			return kept[:min(len(kept), mostChapters)]
		}
	}
}
