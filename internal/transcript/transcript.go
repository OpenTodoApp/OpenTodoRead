// Package transcript reads what is said in an episode from the files podcasts publish beside it (podcast:transcript):
// WebVTT, SubRip, JSON, HTML and plain text, into paragraphs that say when they start and who speaks.
package transcript

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// Line is something said: a caption, a word or a whole paragraph, as the file cuts it.
type Line struct {
	// At is the second it starts at; -1 when the file does not say.
	At int
	// Speaker is who says it; empty when the file does not say, or when it is who spoke before.
	Speaker, Text string
}

// ErrNone says that the file has nothing said in it.
var ErrNone = errors.New("no transcript in the file")

// maxText is the most characters read of a transcript: eight hours of a fast speaker.
const maxText = 600_000

// Read reads a transcript. What it is, its body tells: hosts label their files loosely.
func Read(body []byte, contentType string) ([]Line, error) {
	if !utf8.Valid(body) {
		r, err := charset.NewReader(bytes.NewReader(body), contentType)
		if err != nil {
			return nil, err
		}
		if body, err = io.ReadAll(r); err != nil {
			return nil, err
		}
	}
	text := strings.TrimSpace(strings.TrimPrefix(string(body), "\ufeff"))
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var lines []Line
	var err error
	switch {
	case strings.HasPrefix(text, "{"):
		lines, err = fromJSON(text)
	case strings.HasPrefix(text, "<"):
		lines, err = fromHTML(text)
	case strings.HasPrefix(text, "WEBVTT"), timing.MatchString(text):
		lines = named(fromCaptions(text))
	default:
		lines = named(fromText(text))
	}
	if err != nil {
		return nil, err
	}
	kept, size := lines[:0], 0
	for _, l := range lines {
		l.Text, l.Speaker = oneLine(l.Text), strings.TrimSuffix(oneLine(l.Speaker), ":")
		if l.Text == "" {
			continue
		}
		if size += len(l.Text); size > maxText {
			break
		}
		kept = append(kept, l)
	}
	if len(kept) == 0 {
		return nil, ErrNone
	}
	return kept, nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// timing is the line of a caption that says when it is shown: 00:01:02.300 --> 00:01:04.000, without hours, or with
// SubRip's comma.
var timing = regexp.MustCompile(`(?m)^[ \t]*((?:\d+:)?\d{1,2}:\d{1,2}(?:[.,]\d+)?)[ \t]+-->[ \t]+(?:\d+:)?\d{1,2}:\d{1,2}`)

// voice is WebVTT's <v Name>, with the classes it may have.
var voice = regexp.MustCompile(`<v(?:\.[^\s>]*)?\s+([^>]*)>`)

// cueTag is any other tag of a caption, such as <i> or <00:01:02.300>.
var cueTag = regexp.MustCompile(`</?[a-zA-Z0-9][^>]*>`)

// fromCaptions reads WebVTT and SubRip, which differ only in what is around the captions.
func fromCaptions(text string) []Line {
	var out []Line
	last := ""
	for _, block := range strings.Split(blankLines.ReplaceAllString(text, "\n\n"), "\n\n") {
		at := timing.FindStringSubmatchIndex(block)
		if at == nil {
			continue // the header, a number alone, a note, a style
		}
		start := Seconds(block[at[2]:at[3]])
		_, said, _ := strings.Cut(block[at[0]:], "\n")
		if said = strings.TrimSpace(said); said == last {
			continue // shown twice, as captions that roll are
		}
		last = said
		who := ""
		for len(said) > 0 {
			next := voice.FindStringSubmatchIndex(said)
			part, rest := said, ""
			if next != nil {
				part, rest = said[:next[0]], said[next[1]:]
			}
			if part = html.UnescapeString(cueTag.ReplaceAllString(part, "")); strings.TrimSpace(part) != "" {
				out = append(out, Line{At: start, Speaker: html.UnescapeString(who), Text: part})
			}
			if next == nil {
				break
			}
			who, said = said[next[2]:next[3]], rest
		}
	}
	return out
}

var blankLines = regexp.MustCompile(`\n[ \t]*\n\s*`)

func fromText(text string) []Line {
	var out []Line
	for _, p := range blankLines.Split(text, -1) {
		out = append(out, Line{At: -1, Text: p})
	}
	return out
}

// name is how a line written "Ada: …" starts.
var name = regexp.MustCompile(`^\s*(\p{Lu}[^:.!?\n]{0,39}):\s+`)

// fullName is a name whose every word has a capital, of three words at most.
var fullName = regexp.MustCompile(`^\p{Lu}[^\s]*(?: \p{Lu}[^\s]*){0,2}$`)

// named finds who speaks in lines that start with a name, when nothing else says it. A name written twice is one, so
// that "One thing: …" stays a sentence; in a file that has such names, so is one that looks like them.
func named(lines []Line) []Line {
	times := map[string]int{}
	for _, l := range lines {
		if l.Speaker != "" {
			return lines
		}
		if m := name.FindStringSubmatch(l.Text); m != nil {
			times[m[1]]++
		}
	}
	most := 0
	for _, n := range times {
		most = max(most, n)
	}
	if most < 2 {
		return lines
	}
	for i, l := range lines {
		if m := name.FindStringSubmatch(l.Text); m != nil && (times[m[1]] > 1 || fullName.MatchString(m[1])) {
			lines[i].Speaker, lines[i].Text = m[1], l.Text[len(m[0]):]
		}
	}
	return lines
}

// second is a number of seconds that some hosts write between quotes.
type second float64

func (s *second) UnmarshalJSON(b []byte) error {
	n, err := strconv.ParseFloat(strings.Trim(string(b), `"`), 64)
	if err != nil {
		n = -1
	}
	*s = second(n)
	return nil
}

func fromJSON(text string) ([]Line, error) {
	var file struct {
		Segments []struct {
			Speaker string  `json:"speaker"`
			Start   *second `json:"startTime"`
			Body    string  `json:"body"`
		} `json:"segments"`
	}
	if err := json.Unmarshal([]byte(text), &file); err != nil {
		return nil, fmt.Errorf("reading the transcript: %w", err)
	}
	out := make([]Line, len(file.Segments))
	for i, s := range file.Segments {
		out[i] = Line{At: -1, Speaker: s.Speaker, Text: s.Body}
		if s.Start != nil {
			out[i].At = whole(float64(*s.Start))
		}
	}
	return out, nil
}

// fromHTML reads the shape the podcasts' own standard describes: <cite> who, <time> when, <p> what. A page of another
// shape gives its paragraphs.
func fromHTML(text string) ([]Line, error) {
	doc, err := xhtml.Parse(strings.NewReader(text))
	if err != nil {
		return nil, err
	}
	var out []Line
	who, at := "", -1
	var walk func(n *xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode {
			switch n.Data {
			case "head", "script", "style", "noscript", "template", "nav", "header", "footer", "form", "button":
				return
			case "cite":
				who = textOf(n)
				return
			case "time":
				at = Seconds(textOf(n))
				return
			case "p", "li", "blockquote":
				for _, p := range blankLines.Split(textOf(n), -1) {
					out = append(out, Line{At: at, Speaker: who, Text: p})
				}
				who, at = "", -1
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return named(out), nil
}

func textOf(n *xhtml.Node) string {
	var b strings.Builder
	var walk func(n *xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			b.WriteString(n.Data)
		} else if n.Data == "br" {
			b.WriteByte('\n')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// Seconds reads a time as captions write it, 1:02:03.400, 02:03 or 63, as whole seconds; -1 when it is none.
func Seconds(s string) int {
	parts := strings.Split(strings.ReplaceAll(strings.Trim(strings.TrimSpace(s), "[]()"), ",", "."), ":")
	if len(parts) > 3 {
		return -1
	}
	n := 0.0
	for _, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil || !(v >= 0) {
			return -1
		}
		n = n*60 + v
	}
	return whole(n)
}

// whole is n in whole seconds, within a week; -1 when it is no such time.
func whole(n float64) int {
	if !(n >= 0 && n <= 7*24*3600) {
		return -1
	}
	return int(math.Floor(n))
}

// A paragraph ends with a sentence once it has paragraphSize characters, and anywhere at paragraphMost.
const (
	paragraphSize = 360
	paragraphMost = 900
)

// Paragraphs joins lines into what a person reads: one for each time someone speaks, a long speech in several. Only
// the first of a speech names who speaks. Lines without a time are paragraphs already.
func Paragraphs(lines []Line) []Line {
	var out []Line
	who := ""
	for _, l := range lines {
		changed := l.Speaker != "" && l.Speaker != who
		if changed {
			who = l.Speaker
		}
		if n := len(out) - 1; n >= 0 && !changed && l.At >= 0 && out[n].At >= 0 {
			said := out[n].Text
			if len(said)+len(l.Text) < paragraphMost && !(len(said) >= paragraphSize && ends(said)) {
				out[n].Text += " " + l.Text
				continue
			}
		}
		if !changed {
			l.Speaker = ""
		}
		out = append(out, l)
	}
	return out
}

func ends(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(s, `"'”’»)`))
	return strings.ContainsRune(".!?…。？！", r)
}

// clockEvery is how many seconds pass at least between two times a person sees.
const clockEvery = 15

// HTML is paragraphs as safe HTML: every text escaped. A paragraph with a time has it in data-at, in seconds, and as a
// person reads it in data-clock; in a quick exchange not every paragraph shows it.
func HTML(paragraphs []Line) string {
	var b strings.Builder
	shown := -clockEvery
	for _, p := range paragraphs {
		b.WriteString("<p")
		if p.At >= 0 {
			fmt.Fprintf(&b, ` data-at="%d"`, p.At)
			if p.At >= shown+clockEvery || p.At < shown {
				fmt.Fprintf(&b, ` data-clock="%s"`, clock(p.At))
				shown = p.At
			}
		}
		b.WriteByte('>')
		if p.Speaker != "" {
			b.WriteString("<strong>" + html.EscapeString(p.Speaker) + ":</strong> ")
		}
		b.WriteString(html.EscapeString(p.Text) + "</p>\n")
	}
	return strings.TrimSpace(b.String())
}

func clock(s int) string {
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// Rank is how good a kind of file is to read an episode from, by the type its feed gives it; 0 is none Read knows.
// Captions come first: they have times and who speaks, in few bytes.
func Rank(mediaType string) int {
	t, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(mediaType)), ";")
	switch strings.TrimSpace(t) {
	case "text/vtt":
		return 5
	case "application/json":
		return 4
	case "application/x-subrip", "application/srt", "text/srt":
		return 3
	case "text/html":
		return 2
	case "text/plain":
		return 1
	}
	return 0
}
