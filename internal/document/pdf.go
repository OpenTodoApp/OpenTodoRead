package document

import (
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"

	"github.com/ledongthuc/pdf"
)

// mostPages bounds the pages read of a PDF.
const mostPages = 5000

// line is what is written at one height of a page.
type line struct {
	text        string
	size        float64 // of most of its letters
	left, right float64
	y           float64
}

// readPDF gives the text of a PDF as paragraphs and headings. A PDF only says where each letter is: lines, paragraphs and
// titles are worked out from the places and the sizes. One made of pictures of pages has no parts.
func readPDF(f io.ReaderAt, size int64) (d *Document, err error) {
	// The library panics on some broken files.
	defer func() {
		if r := recover(); r != nil {
			d, err = nil, fmt.Errorf("%w: %v", ErrBroken, r)
		}
	}()
	r, err := pdf.NewReader(f, size)
	if errors.Is(err, pdf.ErrInvalidPassword) {
		return nil, ErrLocked
	} else if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBroken, err)
	}
	info := r.Trailer().Key("Info")
	d = &Document{Title: oneLine(info.Key("Title").Text()), Author: oneLine(info.Key("Author").Text())}
	pages := withoutEdges(allPages(f, size, min(r.NumPage(), mostPages)))
	body := bodySize(pages)
	if body == 0 {
		return d, nil
	}
	if d.Title == "" || strings.ContainsAny(d.Title, `/\`) || strings.HasPrefix(d.Title, "Microsoft Word") {
		d.Title = largest(pages[0], body)
	}
	d.Parts = []Part{{HTML: paragraphs(pages, body, d.Title)}}
	return d, nil
}

// allPages reads the lines of every page, some at a time: a book takes many seconds.
func allPages(f io.ReaderAt, size int64, count int) [][]line {
	pages := make([][]line, max(count, 0))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), 4) {
		wg.Go(func() {
			r, err := pdf.NewReader(f, size) // each its own: one reader is not for many at a time
			if err != nil {
				return
			}
			for n := int(next.Add(1)); n <= len(pages); n = int(next.Add(1)) {
				pages[n-1] = linesOf(pageText(r, n))
			}
		})
	}
	wg.Wait()
	return pages
}

// pageText is what is written on a page; nothing when that page is broken, as the others may not be.
func pageText(r *pdf.Reader, n int) (text []pdf.Text) {
	defer func() { _ = recover() }()
	return r.Page(n).Content().Text
}

func oneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
}

// linesOf puts the letters of a page in lines, in the order they are written, which follows the columns.
func linesOf(letters []pdf.Text) []line {
	var lines []line
	var cur strings.Builder
	var sizes map[float64]int
	var at line
	// The library does not know how wide the letters of composite fonts are, and puts those of a run all where it begins:
	// blind counts them.
	blind := 0
	end := func() {
		blind = 0
		if t := tidy(cur.String()); t != "" {
			at.text = t
			most := 0
			for s, n := range sizes {
				if n > most || n == most && s > at.size {
					most, at.size = n, s
				}
			}
			lines = append(lines, at)
		}
		cur.Reset()
	}
	for i, l := range letters {
		if l.S == "" || l.FontSize <= 0 {
			continue
		}
		// The library writes a line break after each run of letters, which the symbol fonts of TeX show as one of these.
		if (l.S == "Ω" || l.S == "⊗") && strings.HasPrefix(l.Font, "CM") && (i+1 == len(letters) || letters[i+1].S != l.S) {
			continue
		}
		// That line break again, in a composite font, which has no letter for it.
		if l.S == "\uFFFD" && l.W == 0 {
			continue
		}
		size := math.Round(l.FontSize*2) / 2
		gap := l.X - at.right
		if blind > 0 && gap > 0 { // no letter is wider than its size: only what they cannot fill is a gap
			moved := gap > 0.5*l.FontSize
			gap = max(0, gap-float64(blind)*at.size)
			if moved {
				blind = 0
			}
		}
		// Another height, unless it is a small letter raised or lowered; or a jump back, or to another column.
		if cur.Len() == 0 || math.Abs(l.Y-at.y) > 0.6*max(l.FontSize, at.size) || gap > 4*l.FontSize || gap < -2*l.FontSize {
			end()
			at, sizes = line{left: l.X, right: l.X, y: l.Y, size: size}, map[float64]int{}
			gap = 0
		}
		if gap > 0.18*l.FontSize {
			cur.WriteByte(' ')
		}
		cur.WriteString(l.S)
		sizes[size] += len(l.S)
		at.right = max(at.right, l.X+l.W)
		if l.W == 0 {
			blind++
		} else {
			blind = 0
		}
	}
	end()
	return lines
}

// ligatures are letters drawn as one, which nobody types when searching.
var ligatures = strings.NewReplacer("ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "\u00ad", "", "[ ", "[", " ]", "]", " ,", ",", "( ", "(", " )", ")")

func tidy(line string) string { return ligatures.Replace(oneLine(line)) }

var numbers = regexp.MustCompile(`\d+|\b[ivxlc]+\b`)

// withoutEdges takes away what is at the top or the bottom of many pages: the title of the book, the page's number.
func withoutEdges(pages [][]line) [][]line {
	seen := map[string]int{}
	edge := func(l line) string { return numbers.ReplaceAllString(strings.ToLower(l.text), "#") }
	edges := func(p []line) []int { // the two highest and the two lowest
		by := make([]int, len(p))
		for i := range by {
			by[i] = i
		}
		slices.SortStableFunc(by, func(a, b int) int { return int(math.Copysign(1, p[b].y-p[a].y)) })
		if len(by) > 4 {
			by = slices.Concat(by[:2], by[len(by)-2:])
		}
		return by
	}
	for _, p := range pages {
		on := map[string]bool{}
		for _, i := range edges(p) {
			on[edge(p[i])] = true
		}
		for e := range on {
			seen[e]++
		}
	}
	out := make([][]line, len(pages))
	for n, p := range pages {
		drop := map[int]bool{}
		for _, i := range edges(p) {
			drop[i] = seen[edge(p[i])] >= max(3, len(pages)/10)
		}
		for i, l := range p {
			if !drop[i] {
				out[n] = append(out[n], l)
			}
		}
	}
	return out
}

// bodySize is the size of most of the text; 0 when there is none.
func bodySize(pages [][]line) float64 {
	count, best := map[float64]int{}, 0.0
	for _, p := range pages {
		for _, l := range p {
			count[l.size] += len(l.text)
			if count[l.size] > count[best] {
				best = l.size
			}
		}
	}
	return best
}

// largest is what is written largest on the first page, when it is larger than the text.
func largest(first []line, body float64) string {
	top, title := 0.0, ""
	for _, l := range first {
		if len(l.text) < 3 {
			continue
		}
		if l.size > top {
			top, title = l.size, l.text
		} else if l.size == top && len(title) < 200 {
			title += " " + l.text
		}
	}
	if top <= body*1.1 || len(title) > 300 {
		return ""
	}
	return title
}

// paragraphs joins the lines that go on, also over the end of a column or a page.
func paragraphs(pages [][]line, body float64, title string) string {
	var out, cur strings.Builder
	head := false
	end := func() {
		t := cur.String()
		cur.Reset()
		switch {
		case t == "" || head && strings.EqualFold(t, title): // the title is above the text already
		case head:
			out.WriteString("<h2>" + html.EscapeString(t) + "</h2>\n")
		default:
			out.WriteString("<p>" + html.EscapeString(t) + "</p>\n")
		}
	}
	var last line
	for _, p := range pages {
		usual, right := spacing(p), farRight(p)
		for i, l := range p {
			isHead := l.size > body*1.12 && len(l.text) < 250
			down := last.y - l.y
			broke := i == 0 || down <= 0 || down > 8*l.size // another page or column
			switch {
			case cur.Len() == 0:
			case isHead != head, isHead && math.Abs(l.size-last.size) > 0.6:
				end()
			case broke:
				if ends(last.text) || head {
					end()
				}
			case !head && down > 1.35*usual, head && down > 2*l.size:
				end()
			case !head && l.left > last.left+0.8*body && l.left < last.left+5*body && ends(last.text): // it starts further in
				end()
			case !head && ends(last.text) && last.right < right-6*body: // the last line stopped short
				end()
			}
			head = isHead
			add(&cur, l.text)
			last = l
		}
	}
	end()
	return out.String()
}

// add puts a line after the text so far, mending a word that was split between the two.
func add(cur *strings.Builder, text string) {
	sofar := cur.String()
	first := []rune(text)[0]
	switch before := strings.TrimSuffix(sofar, "-"); {
	case sofar == "":
	case before != sofar && unicode.IsLower(first) && before != "" && unicode.IsLetter([]rune(before)[len([]rune(before))-1]):
		cur.Reset()
		cur.WriteString(before)
	default:
		cur.WriteByte(' ')
	}
	cur.WriteString(text)
}

func ends(s string) bool {
	s = strings.TrimRight(s, `"'”’»)]0123456789`)
	return s == "" || strings.ContainsRune(".!?:;…。", []rune(s)[len([]rune(s))-1])
}

// spacing is the usual distance between two lines of a page.
func spacing(p []line) float64 {
	var gaps []float64
	for i := 1; i < len(p); i++ {
		if g := p[i-1].y - p[i].y; g > 0 && g < 4*p[i].size {
			gaps = append(gaps, g)
		}
	}
	if len(gaps) == 0 {
		return math.Inf(1)
	}
	slices.Sort(gaps)
	return gaps[len(gaps)/2]
}

func farRight(p []line) float64 {
	right := 0.0
	for _, l := range p {
		right = max(right, l.right)
	}
	return right
}
