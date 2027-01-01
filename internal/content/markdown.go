package content

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// Markdown is HTML that Clean made safe as Markdown (CommonMark, with a fenced block for code), for an app that keeps
// notes: headings, paragraphs, lists, quotes, code, links and pictures, those at their own addresses. A table becomes its
// rows, one a line. At most max bytes, cut between two blocks.
func Markdown(safe string, max int) string {
	doc, err := html.Parse(strings.NewReader("<body>" + safe))
	if err != nil {
		return ""
	}
	body := find(doc, "body")
	if body == nil {
		return ""
	}
	var out []string
	size := 0
	for _, b := range markdownBlocks(body, 0) {
		if size += len(b) + 2; size > max {
			break
		}
		out = append(out, b)
	}
	return strings.Join(out, "\n\n")
}

// deepest is how many quotes and lists may be one inside the other. Each writes its marks before every line in it, so a
// page that nests hundreds would become many times as long; what is deeper stands in the last one.
const deepest = 8

// markdownBlocks are the blocks inside n, each without a blank line around it. deep counts the quotes and lists around n.
func markdownBlocks(n *html.Node, deep int) (out []string) {
	var line strings.Builder
	end := func() {
		if s := tidyLine(line.String()); s != "" {
			out = append(out, lineStart(s))
		}
		line.Reset()
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || !holdsBlocks(c) {
			line.WriteString(inlineMarkdown(c))
			continue
		}
		end()
		kind := c.Data
		if deep >= deepest && (kind == "ul" || kind == "ol" || kind == "blockquote") {
			kind = "" // only what is in it
		}
		switch kind {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			if s := oneLineOf(c); s != "" {
				out = append(out, strings.Repeat("#", min(int(c.Data[1]-'0'), 4))+" "+s)
			}
		case "ul", "ol":
			if s := markdownList(c, deep+1); s != "" {
				out = append(out, s)
			}
		case "blockquote":
			if in := markdownBlocks(c, deep+1); len(in) > 0 {
				out = append(out, "> "+strings.ReplaceAll(strings.Join(in, "\n\n"), "\n", "\n> "))
			}
		case "pre":
			if s := strings.Trim(rawText(c), "\n"); strings.TrimSpace(s) != "" {
				fence := "```"
				for strings.Contains(s, fence) {
					fence += "`"
				}
				out = append(out, fence+"\n"+s+"\n"+fence)
			}
		case "hr":
			out = append(out, "---")
		case "tr":
			var cells []string
			for d := c.FirstChild; d != nil; d = d.NextSibling {
				if s := oneLineOf(d); s != "" {
					cells = append(cells, s)
				}
			}
			if len(cells) > 0 {
				out = append(out, lineStart(strings.Join(cells, " · ")))
			}
		default:
			out = append(out, markdownBlocks(c, deep)...)
		}
	}
	end()
	return out
}

func markdownList(n *html.Node, deep int) string {
	var items []string
	number := 0
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		in := markdownBlocks(c, deep)
		if len(in) == 0 {
			continue
		}
		number++
		mark := "- "
		if n.Data == "ol" {
			mark = strconv.Itoa(number) + ". "
		}
		pad := "\n" + strings.Repeat(" ", len(mark))
		items = append(items, mark+strings.ReplaceAll(strings.Join(in, "\n"), "\n", pad))
	}
	return strings.Join(items, "\n")
}

// apart are the elements that stand on their own lines in Markdown.
var apart = map[string]bool{"ul": true, "ol": true, "pre": true, "hr": true, "table": true, "thead": true, "tbody": true, "tr": true,
	"blockquote": true, "figure": true, "figcaption": true, "details": true, "summary": true, "div": true, "p": true, "section": true, "article": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "li": true, "dl": true, "dt": true, "dd": true}

// holdsBlocks says whether n is a block, or an inline element around one, such as a link around a picture.
func holdsBlocks(n *html.Node) bool {
	if apart[n.Data] {
		return true
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && n.Data != "a" && holdsBlocks(c) {
			return true
		}
	}
	return false
}

func oneLineOf(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(inlineMarkdown(c) + " ")
	}
	return strings.ReplaceAll(tidyLine(b.String()), "\\\n", " ")
}

// inlineMarkdown is n inside a paragraph. A line break is "\\\n".
func inlineMarkdown(n *html.Node) string {
	if n.Type == html.TextNode {
		return EscapeMarkdown(n.Data)
	}
	if n.Type != html.ElementNode {
		return ""
	}
	in := func() string {
		var b strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			b.WriteString(inlineMarkdown(c))
		}
		return b.String()
	}
	switch n.Data {
	case "br":
		return "\\\n"
	case "b", "strong":
		return around(in(), "**")
	case "i", "em", "cite":
		return around(in(), "*")
	case "code", "kbd", "samp":
		s := strings.Join(strings.Fields(rawText(n)), " ")
		if s == "" || strings.Contains(s, "`") {
			return EscapeMarkdown(s)
		}
		return "`" + s + "`"
	case "a":
		s := in()
		words := tidyLine(s)
		to := webAddress(attr(n, "href"))
		if to == "" || words == "" || strings.Contains(words, "\n") || strings.Contains(words, "](") {
			return s
		}
		return space(s, true) + "[" + words + "](" + to + ")" + space(s, false)
	case "math":
		// As notes write one. Without its TeX, the words it is made of.
		if tex := strings.Join(strings.Fields(attr(n, "alttext")), " "); tex != "" && !strings.Contains(tex, "$") {
			if attr(n, "display") == "block" {
				return "$$" + tex + "$$"
			}
			return "$" + tex + "$"
		}
	case "img":
		to := attr(n, "src")
		if u, err := url.Parse(to); err == nil && u.Path == imageRoute {
			to = u.Query().Get("u")
		}
		if to = webAddress(to); to == "" {
			return ""
		}
		return " ![" + tidyLine(EscapeMarkdown(attr(n, "alt"))) + "](" + to + ") "
	}
	return in()
}

// around puts mark on both sides of the words of s, and leaves the spaces outside, where Markdown wants them.
func around(s, mark string) string {
	words := strings.TrimSpace(s)
	if words == "" || strings.Contains(words, "\n") || strings.HasPrefix(words, "*") || strings.HasSuffix(words, "*") {
		return s
	}
	return space(s, true) + mark + words + mark + space(s, false)
}

func space(s string, before bool) string {
	if (before && strings.TrimLeft(s, " \n\t") != s) || (!before && strings.TrimRight(s, " \n\t") != s) {
		return " "
	}
	return ""
}

// webAddress is an http address that ends where Markdown's link does, or "".
func webAddress(s string) string {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return strings.NewReplacer("(", "%28", ")", "%29", " ", "%20", "<", "%3C", ">", "%3E").Replace(u.String())
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func rawText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Type == html.ElementNode && n.Data == "br" {
		return "\n"
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(rawText(c))
	}
	return b.String()
}

// tidyLine joins the words of each line with one space, and keeps the breaks between two that have words.
func tidyLine(s string) string {
	var lines []string
	for _, l := range strings.Split(s, "\\\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\\\n")
}

var (
	marksOfMarkdown = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, "~", `\~`, "$", `\$`, "|", `\|`)
	smiley          = regexp.MustCompile(`:([A-Za-z0-9_+-]+):`)
	startOfBlock    = regexp.MustCompile(`^(#{1,6}\s|[-+]\s|>|=+$|-+$)`)
	startOfNumber   = regexp.MustCompile(`^(\d{1,9})([.)]\s)`)
)

// EscapeMarkdown keeps text from being read as Markdown, inside a line; Notion's mathematics ($) and pictures by name
// (:tada:) too.
func EscapeMarkdown(s string) string {
	return smiley.ReplaceAllString(marksOfMarkdown.Replace(s), `\:$1:`)
}

// lineStart keeps the start of a paragraph from being read as a heading, a list or a quote.
func lineStart(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = startOfBlock.ReplaceAllString(l, `\$1`)
		lines[i] = startOfNumber.ReplaceAllString(l, `$1\$2`)
	}
	return strings.Join(lines, "\n")
}

// MarkdownLines is plain text as Markdown: each line a paragraph, nothing in it read as a mark.
func MarkdownLines(text string) string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			out = append(out, lineStart(EscapeMarkdown(l)))
		}
	}
	return strings.Join(out, "\n\n")
}
