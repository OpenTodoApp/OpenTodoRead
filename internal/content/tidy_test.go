package content

import (
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTidy(t *testing.T) {
	base, _ := url.Parse("https://blog.example/post")
	for name, c := range map[string]struct {
		html string
		want []string
		not  []string
	}{
		"a formula in MathML": {`<math alttext="x^2" display="block"><semantics><msup><mi>x</mi><mn>2</mn></msup><annotation encoding="application/x-tex">x^2</annotation></semantics></math>`,
			[]string{`<math alttext="x^2" display="block"><msup><mi>x</mi><mn>2</mn></msup></math>`}, []string{"annotation", "semantics"}},
		"its TeX becomes its other name": {`<math><semantics><mi>x</mi><annotation encoding="application/x-tex">\xi</annotation></semantics></math>`, []string{`alttext="\xi"`}, nil},
		"no HTML inside a formula": {`<math><mtext><table><tr><td><img src=x onerror=alert(1)>hi</td></tr></table></mtext><mglyph><style><!--</style><img title="--&gt;&lt;img src=1 onerror=alert(1)&gt;"></mglyph><maction actiontype="statusline" xlink:href="javascript:alert(1)"><mi>y</mi></maction></math>`,
			nil, []string{"mglyph", "style", "onerror", "maction", "javascript", "<mtext><"}},
		"the sides of long formulas": {`<math><mtable><mtr><mtd class="mwe-math-columnalign-r"><mi>a</mi></mtd><mtd class="mwe-math-columnalign-l"><mi>b</mi></mtd></mtr></mtable></math>`, []string{`<mtable columnalign="right left">`}, nil},
		"KaTeX is drawn once": {`<p>so <span class="katex-display"><span class="katex"><span class="katex-mathml"><math><semantics><mi>z</mi><annotation encoding="application/x-tex">z</annotation></semantics></math></span><span class="katex-html" aria-hidden="true"><span>z</span></span></span></span></p>`,
			[]string{`<math alttext="z" display="block"><mi>z</mi></math>`}, []string{"<span>z</span>"}},
		"MathJax 2":                  {`<span class="MathJax_Preview">x</span><script type="math/tex; mode=display">a < b</script> and <script type="math/tex">c</script>`, []string{`\[a &lt; b\]`, `\(c\)`}, []string{"MathJax"}},
		"MathJax 3":                  {`<mjx-container display="true"><svg><path/></svg><mjx-assistive-mml><math><mi>q</mi></math></mjx-assistive-mml></mjx-container>`, []string{`<math display="block"><mi>q</mi></math>`}, nil},
		"a picture":                  {`<img src="https://s0.wp.com/latex.php?latex=n%21" alt="n!" class="latex">`, []string{`\(n!\)`}, []string{"<img"}},
		"Wikipedia":                  {`<span class="mwe-math-element"><span><math><mi>P</mi></math></span><img class="mwe-math-fallback-image-inline" src="https://w/media/math/render/svg/1" alt="P"></span>`, []string{"<math><mi>P</mi></math>"}, []string{"<img"}},
		"a note":                     {`<p>One<sup><a href="#fn:1" id="ref:1">1</a></sup></p><ol><li id="fn:1">The note <a href="https://blog.example/post#ref:1">back</a></li></ol>`, []string{`<a href="#in-1" id="in-2"`, `<li id="in-1">`, `href="#in-2"`}, []string{"blog.example", "_blank"}},
		"not a place":                {`<p id="labels"><a href="#gone">a</a> <a href="https://other.example/#labels">b</a></p>`, []string{`https://blog.example/post#gone`, `https://other.example/#labels`}, []string{`id=`}},
		"a place on what is dropped": {`<a href="#top">Up</a><header id="top">Words</header>`, []string{`href="#in-1"`, `<a id="in-1"></a>Words`}, nil},
		"the sign of a heading":      {`<h2 id="a">Why <a href="#a">#</a></h2><h3><a href="#b" id="b"><span>Link to this heading</span></a>How</h3><h3><a href="#c">When</a></h3><h2>About <a href="#a">why</a></h2>`, []string{"<h2 id=\"in-1\">Why </h2>", "<h3>How</h3>", "<h3>When</h3>", ">why</a>"}, []string{"Link to"}},
		"code of a language":         {`<div class="highlight-source-go"><pre>x := 1</pre></div><pre class="brush: js; x">y</pre><pre><code class="language-C++">z</code></pre>`, []string{`<pre data-language="go">x`, `<pre data-language="js">y`, `<pre data-language="c++">`}, nil},
		"code with numbers":          {"<table><tr><td><pre>1\n2</pre></td><td><pre><code>a\nb</code></pre></td></tr></table><pre><span class=\"lineno\">7</span>c</pre>", []string{"<pre><code>a\nb</code></pre>", "<pre>c</pre>"}, []string{"<table", "1\n2", "7"}},
		"empty rows and columns": {"<table><tr><th>A</th><th></th><th>B</th></tr><tr><td> </td><td></td><td></td></tr><tr><td>1</td><td></td><td><img src=\"/p.png\"></td></tr></table>",
			[]string{"<tr><th>A</th><th>B</th></tr><tr><td>1</td><td><img"}, nil},
		"an empty cell under a wide one": {`<table><tr><th colspan="2">A</th></tr><tr><td>1</td><td></td></tr></table>`, []string{"<td>1</td><td></td>"}, nil},
		"a button and a drawing":         {`<pre>a</pre><button>Copy</button><svg><title>Icon</title></svg>`, nil, []string{"Copy", "Icon"}},
		"a YouTube video":                {`<iframe src="//www.youtube-nocookie.com/embed/dQw4w9WgXcQ?rel=0" title="A song"></iframe>`, []string{`<figure><a href="https://www.youtube.com/watch?v=dQw4w9WgXcQ"`, `alt="A song"`, "i.ytimg.com"}, []string{"iframe"}},
		"a Vimeo video":                  {`<iframe src="https://player.vimeo.com/video/123?h=1"></iframe>`, []string{`<p><a href="https://vimeo.com/123"`}, nil},
		"another frame":                  {`<p>a</p><iframe src="https://ads.example/1"></iframe>`, nil, []string{"ads.example"}},
		"a picture that waits":           {`<img src="data:image/gif;base64,R0" data-src="/a.jpg"><img srcset="/b,1.jpg 300w, /c,2.jpg 1200w, /d.jpg 9000w">`, []string{"%2Fa.jpg", "%2Fc%2C2.jpg"}, []string{"data:"}},
		"the best size for a screen":     {`<img src="/orig.jpg" srcset="/a.jpg 300w, /b.jpg 1024w">`, []string{"%2Fb.jpg"}, []string{"orig", "data-large"}},
		"a larger copy": {`<a href="/full/a.JPG?x=1"><img src="/a-300.jpg"></a><a href="https://w.org/wiki/File:B.jpg"><img src="//upload.wikimedia.org/w/thumb/b/B.jpg/250px-B.jpg?u=1" data-file-width="4000"></a>`,
			[]string{`data-large="/api/v1/image?u=https%3A%2F%2Fblog.example%2Ffull%2Fa.JPG`, "1280px-B.jpg"}, nil},
		"a thumbnail of an encyclopaedia": {`<figure><a href="/wiki/File:B.jpg"><img src="//upload.wikimedia.org/w/thumb/b/B.jpg/250px-B.jpg" width="250" height="170" data-file-width="4000"></a></figure>`, []string{"1280px-B.jpg", `width="941"`, `height="640"`}, []string{"data-large"}},
		"a gallery": {`<div class="wp-block-gallery columns-3"><figure><a href="/1"><img src="/1.jpg"></a><figcaption>One</figcaption></figure><div><div><img src="/2.jpg"></div><noscript>no</noscript></div><p>All of them</p></div><ul class="gallery"><li><img src="/3.jpg"></li><li><img src="/4.jpg"><p>Four</p></li></ul>`,
			[]string{`<p>All of them</p><div data-gallery=""><figure><a href="https://blog.example/1"`, `<figcaption>One</figcaption></figure><figure><img`, `<div data-gallery=""><figure><img`, `<figcaption>Four</figcaption>`}, []string{"<ul", "<li", ">no"}},
		"a page of galleries": {`<div class="gallery page"><p>` + strings.Repeat("Words. ", 200) + `</p><img src="/1.jpg"><p>More</p><img src="/2.jpg"></div>`, nil, []string{"data-gallery"}},
		"a counter":           {`<img src="https://t.example/p.gif" width="1" height="1">`, nil, []string{"img"}},
	} {
		got, _ := Clean(c.html, base, Signer{Key: []byte("k")})
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %s in\n%s", name, w, got)
			}
		}
		for _, w := range c.not {
			if strings.Contains(got, w) {
				t.Errorf("%s: %s is in\n%s", name, w, got)
			}
		}
		if again, _ := Clean(got, nil, Signer{Key: []byte("k")}); strings.Count(again, "in-") != strings.Count(got, "in-") {
			t.Errorf("%s: cleaned twice, its places are\n%s\nnot\n%s", name, again, got)
		}
	}
}

// Pages saved by hand, to look at what becomes of them: OTR_PAGE=/tmp/page.html go test -run TestTidyPage -v.
func TestTidyPage(t *testing.T) {
	path := os.Getenv("OTR_PAGE")
	if path == "" {
		t.Skip("no OTR_PAGE")
	}
	page, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	at, _ := url.Parse(os.Getenv("OTR_PAGE_AT"))
	safe, _, err := Article(page, "text/html; charset=utf-8", at, Signer{Key: []byte("k")})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(safe)
}

// A page of a few megabytes made to be slow: each of these took minutes or hours when its work grew with its square.
func TestTidyHasAnEnd(t *testing.T) {
	signer := Signer{Key: []byte("k")}
	for name, page := range map[string]string{
		"a class read again for each block of code": `<div class="` + strings.Repeat("a ", 500_000) + `">` + strings.Repeat("<pre>a</pre>", 80_000) + `</div>`,
		"pictures of formulas in one box":           `<p>` + strings.Repeat("<img class=latex>", 120_000) + `</p>`,
		"galleries in galleries":                    strings.Repeat("<div class=gallery>", 400) + "<img src=a><img src=b>" + strings.Repeat("<i>a</i> ", 100_000),
	} {
		start := time.Now()
		Clean(page, nil, signer)
		if took := time.Since(start); took > 20*time.Second { // well under a second, but for a busy machine with the race detector
			t.Errorf("%s: %v", name, took)
		}
	}
}
