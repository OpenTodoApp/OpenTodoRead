package content

import (
	"net/url"
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	base, _ := url.Parse("https://example.com/post/")
	for name, c := range map[string]struct{ in, want string }{
		"headings and words": {`<h1>One</h1><p>Some <b>bold </b>and <em>soft</em> words.<br>Next line</p><h6>Deep</h6>`,
			"# One\n\nSome **bold** and *soft* words.\\\nNext line\n\n#### Deep"},
		"links and pictures": {`<p>See <a href="/a_(b)">the page</a>.</p><figure><img src="p.png" alt="A cat"><figcaption>Cat</figcaption></figure>`,
			"See [the page](https://example.com/a_%28b%29).\n\n![A cat](https://example.com/post/p.png)\n\nCat"},
		"lists": {`<ul><li>One<ul><li>In</li></ul></li><li><p>Two</p></li></ul><ol><li>A</li><li>B</li></ol>`,
			"- One\n  - In\n- Two\n\n1. A\n2. B"},
		"quotes and code": {"<blockquote><p>A</p><p>B</p></blockquote><pre><code>x := 1\n```</code></pre><p>Use <code>go  run</code></p>",
			"> A\n> \n> B\n\n````\nx := 1\n```\n````\n\nUse `go run`"},
		"what is text stays text": {`<p># not a heading</p><p>1. not a list, *or* _this_ &lt;div&gt; [x](y) $5 and $6 :tada:</p><p>- no</p>`,
			"\\# not a heading\n\n1\\. not a list, \\*or\\* \\_this\\_ \\<div> \\[x\\](y) \\$5 and \\$6 \\:tada:\n\n\\- no"},
		"a table":           {`<table><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table>`, "A · B\n\n1 · 2"},
		"a formula":         {`<p>So <math alttext="x^2"><msup><mi>x</mi><mn>2</mn></msup></math>, <math><mi>y</mi></math>.</p>`, "So $x^2$, y."},
		"loose text":        {`Loose <div>in a box</div> after`, "Loose\n\nin a box\n\nafter"},
		"nothing":           {``, ""},
		"no scripted links": {`<p><a href="javascript:alert(1)">x</a></p>`, "x"},
	} {
		safe, _ := Clean(c.in, base, Signer{Key: []byte("k")})
		if got := Markdown(safe, 1<<20); got != c.want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, c.want)
		}
	}
	long := strings.Repeat("<p>a paragraph</p>", 100)
	if got := Markdown(long, 100); len(got) > 100 || !strings.HasSuffix(got, "a paragraph") {
		t.Errorf("cut: %q", got)
	}
	if got := MarkdownLines("# a\n\n  b *c*  "); got != "\\# a\n\nb \\*c\\*" {
		t.Errorf("lines: %q", got)
	}
}

func TestMarkdownOfDeepNesting(t *testing.T) {
	words := strings.Repeat("<p>words</p>", 2000)
	for _, tag := range []string{"blockquote", "ul><li", "ol><li"} {
		end := "blockquote"
		if tag != end {
			end = "li></" + tag[:2]
		}
		in := strings.Repeat("<"+tag+">", 200) + words + strings.Repeat("</"+end+">", 200)
		got := Markdown(in, 1<<30)
		if strings.Count(got, "words") != 2000 {
			t.Errorf("%s: words were lost", tag)
		}
		if len(got) > 5*len(in) {
			t.Errorf("%s: %d bytes became %d", tag, len(in), len(got))
		}
	}
}
