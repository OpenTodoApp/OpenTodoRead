package document

import (
	"encoding/hex"
	"io"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/ledongthuc/pdf"
)

// matrix places what is written: a b, c d and the move e f, as a PDF gives them.
type matrix [6]float64

func (m matrix) mul(n matrix) matrix {
	return matrix{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4], m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

func moved(x, y float64) matrix { return matrix{1, 0, 0, 1, x, y} }

// pen is how the next letter is written.
type pen struct {
	font                         *font
	size, letter, word, up, down float64 // down is from a line to the next
	wide                         float64 // 1 is as the font is drawn
	page                         matrix
}

// pageText gives the letters of a page, each in its place. The library has the same (Page.Content), but it does not look at
// what a font says its letters are when the font also names their drawings, as Chrome's do for a variable font, and takes
// the widths of every font to be in thousandths.
func pageText(r *pdf.Reader, n int) (text []pdf.Text) {
	// A page may be broken when the others are not.
	defer func() {
		if recover() != nil {
			text = nil
		}
	}()
	page := r.Page(n)
	contents := page.V.Key("Contents")
	if contents.IsNull() {
		return nil
	}
	p := pen{font: &font{}, wide: 1, page: moved(0, 0)}
	at, start := p.page, p.page // the next letter, and where its line starts
	var saved []pen
	fonts := map[string]*font{}

	nextLine := func(x, y float64) {
		start = moved(x, y).mul(start)
		at = start
	}
	show := func(raw string) {
		p.font.each(raw, func(s string, width float64, space bool) {
			m := matrix{p.size * p.wide, 0, 0, p.size, 0, p.up}.mul(at).mul(p.page)
			text = append(text, pdf.Text{Font: p.font.name, FontSize: m[0], X: m[4], Y: m[5], W: width * m[0], S: s})
			on := width*p.size + p.letter
			if space {
				on += p.word
			}
			at = moved(on*p.wide, 0).mul(at)
		})
	}
	pdf.Interpret(contents, func(stack *pdf.Stack, op string) {
		args := make([]pdf.Value, stack.Len())
		for i := len(args) - 1; i >= 0; i-- {
			args[i] = stack.Pop()
		}
		num := func(i int) float64 { return args[i].Float64() } // too few of them: the page is broken
		six := func() matrix { return matrix{num(0), num(1), num(2), num(3), num(4), num(5)} }
		switch op {
		case "q":
			saved = append(saved, p)
		case "Q":
			if last := len(saved) - 1; last >= 0 {
				p, saved = saved[last], saved[:last]
			}
		case "cm":
			p.page = six().mul(p.page)
		case "BT":
			at, start = moved(0, 0), moved(0, 0)
		case "Tm":
			at = six()
			start = at
		case "Td":
			nextLine(num(0), num(1))
		case "TD":
			p.down = -num(1)
			nextLine(num(0), num(1))
		case "T*":
			nextLine(0, -p.down)
		case "TL":
			p.down = num(0)
		case "Tc":
			p.letter = num(0)
		case "Tw":
			p.word = num(0)
		case "Tz":
			p.wide = num(0) / 100
		case "Ts":
			p.up = num(0)
		case "Tf":
			name := args[0].Name()
			if fonts[name] == nil {
				fonts[name] = newFont(page.Font(name))
			}
			p.font, p.size = fonts[name], num(1)
		case "Tj":
			show(args[0].RawString())
		case "'":
			nextLine(0, -p.down)
			show(args[0].RawString())
		case "\"":
			p.word, p.letter = num(0), num(1)
			nextLine(0, -p.down)
			show(args[2].RawString())
		case "TJ":
			for i := range args[0].Len() {
				if v := args[0].Index(i); v.Kind() == pdf.String {
					show(v.RawString())
				} else {
					at = moved(-v.Float64()/1000*p.size*p.wide, 0).mul(at)
				}
			}
		}
	})
	return text
}

// font is what the letters of a font are and how wide, for a size of 1.
type font struct {
	name      string
	letters   [256]string // of a simple font, whose letters are one byte each
	widths    [256]float64
	composite pdf.TextEncoding // of the others
}

func newFont(from pdf.Font) *font {
	f := &font{name: from.BaseFont()}
	if _, name, ok := strings.Cut(f.name, "+"); ok {
		f.name = name
	}
	encoding := from.Encoder()
	kind := from.V.Key("Subtype").Name()
	if kind == "Type0" {
		f.composite = encoding
		return f
	}
	unit := 0.001
	if m := from.V.Key("FontMatrix"); kind == "Type3" && m.Len() == 6 {
		unit = m.Index(0).Float64()
	}
	said := toUnicode(from.V.Key("ToUnicode"))
	widths, first := from.V.Key("Widths"), from.FirstChar()
	for code := range f.letters {
		f.letters[code] = said[code]
		if said[code] == "" {
			f.letters[code] = strings.ToValidUTF8(encoding.Decode(string([]byte{byte(code)})), "\uFFFD")
		}
		if code >= first {
			f.widths[code] = widths.Index(code-first).Float64() * unit
		}
	}
	return f
}

// each gives the letters written by raw, with their width and whether it is the space that word spacing widens.
func (f *font) each(raw string, do func(s string, width float64, space bool)) {
	if f.composite != nil {
		for _, c := range f.composite.Decode(raw) {
			do(string(c), 0, false)
		}
		return
	}
	for _, code := range []byte(raw) {
		do(f.letters[code], f.widths[code], code == ' ')
	}
}

var (
	unicodeLists = regexp.MustCompile(`(?s)beginbf(char|range)(.*?)endbf`)
	unicodeParts = regexp.MustCompile(`<[^<>]*>|[\[\]]`)
)

// mostUnicode bounds what is read of the table of a font; one of 256 letters takes a few thousand bytes.
const mostUnicode = 1 << 20

// toUnicode is what a simple font says its letters are; empty for those it says nothing of.
func toUnicode(table pdf.Value) (letters [256]string) {
	if table.Kind() != pdf.Stream {
		return letters
	}
	rd := table.Reader()
	defer func() { _ = rd.Close() }()
	b, _ := io.ReadAll(io.LimitReader(rd, mostUnicode)) // of a broken one, what comes before
	set := func(code int, s []rune) {
		if code < len(letters) && len(s) > 0 && !strings.ContainsAny(string(s), "\x00\uFFFD") {
			letters[code] = string(s)
		}
	}
	for _, list := range unicodeLists.FindAllSubmatch(b, -1) {
		parts := unicodeParts.FindAllString(string(list[2]), -1)
		if string(list[1]) == "char" { // <code> <letters>
			for ; len(parts) >= 2; parts = parts[2:] {
				set(codeOf(parts[0]), lettersOf(parts[1]))
			}
			continue
		}
		for len(parts) >= 3 { // <first> <last> <letters of the first>, or [<letters> <letters> …]
			first, last, to := codeOf(parts[0]), min(codeOf(parts[1]), len(letters)-1), parts[2]
			parts = parts[3:]
			if to != "[" {
				for s := lettersOf(to); first <= last && len(s) > 0; first++ {
					set(first, s)
					s[len(s)-1]++
				}
				continue
			}
			for len(parts) > 0 && parts[0] != "]" {
				if first <= last {
					set(first, lettersOf(parts[0]))
				}
				first, parts = first+1, parts[1:]
			}
			parts = parts[min(1, len(parts)):]
		}
	}
	return letters
}

func bytesOf(part string) []byte {
	b, _ := hex.DecodeString(strings.Join(strings.Fields(strings.Trim(part, "<>")), ""))
	return b
}

// codeOf is the number of a letter in its font, or more than any when it is not one of a simple font.
func codeOf(part string) int {
	code := 0
	for _, b := range bytesOf(part) {
		code = min(code<<8|int(b), 1<<16)
	}
	return code
}

func lettersOf(part string) []rune {
	b := bytesOf(part)
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
	}
	return utf16.Decode(units)
}
