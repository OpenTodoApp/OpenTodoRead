package content

import (
	"strings"
	"testing"
)

func TestPage(t *testing.T) {
	page := `<!doctype html><html><head><title>Why SQLite</title><style>p{}</style><script>var x = "Subscribe now"</script></head>
<body>
<header><nav><a href="/">Home</a> <a href="/about">About us and our long list of things to read</a></nav></header>
<div class="cookie" role="dialog"><p>We use cookies to make this site better for everyone who comes here.</p></div>
<main><article>
<h1>Why SQLite is enough</h1>
<p>A single file holds everything, and its transactions can be trusted with what matters.</p>
<p>Most apps never need more than one machine, and a backup is a copy of one file.</p>
<figure><img src="a.png"><figcaption>A diagram of one file</figcaption></figure>
<div aria-hidden="true"><p>Share this on every network you can think of, right now please.</p></div>
<p>Short.</p>
</article>
<aside><p>Related: ten more databases you should know about before the year ends.</p></aside>
</main>
<footer><p>Copyright the blog, all rights reserved, every year since the beginning.</p></footer>
</body></html>`
	got := Page([]byte(page), "text/html; charset=utf-8", 1000)
	want := "Why SQLite is enough\nA single file holds everything, and its transactions can be trusted with what matters.\n" +
		"Most apps never need more than one machine, and a backup is a copy of one file.\nShort."
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}

	// Another character set is read as such.
	latin := []byte("<p>Un caff\xe8 al giorno, e una citt\xe0 che non dorme mai fino all'alba.</p>")
	if got := Page(latin, "text/html; charset=iso-8859-1", 1000); got != "Un caffè al giorno, e una città che non dorme mai fino all'alba." {
		t.Fatalf("latin %q", got)
	}

	// A page without paragraphs has no article; a long one is cut.
	if got := Page([]byte(`<nav><p>Only a menu, with nothing else in it at all, nothing.</p></nav><div>Hi</div>`), "", 1000); got != "" {
		t.Fatalf("no article %q", got)
	}
	long := "<article>" + strings.Repeat("<p>"+strings.Repeat("word ", 50)+"</p>", 100) + "</article>"
	if got := Page([]byte(long), "text/html", 300); len([]rune(got)) > 301 {
		t.Fatalf("not cut: %d", len([]rune(got)))
	}
}
