package content

import (
	"net/url"
	"strings"
	"testing"
)

const page = `<!doctype html><html><head><title>Why SQLite is enough - A blog</title><style>p{}</style><script>var x = "Subscribe now"</script></head>
<body>
<header><nav><a href="/">Home</a> <a href="/about">About us and our long list of things to read</a></nav></header>
<div class="cookie" role="dialog"><p>We use cookies to make this site better for everyone who comes here.</p></div>
<main><article>
<h1>Why SQLite is enough</h1>
<p>A single file holds everything, and its transactions can be trusted with what matters, day after day, for years.</p>
<h2>One machine</h2>
<p>Most apps never need more than <a href="/one">one machine</a>, and a backup is a copy of one file, taken while people work.</p>
<figure><img src="a.png" onerror="alert(1)"><figcaption>A diagram of one file</figcaption></figure>
<ul><li>No server to keep alive.</li><li>No password to lose.</li></ul>
<pre><code>PRAGMA journal_mode = WAL;</code></pre>
<p>Writers wait for each other, readers wait for no one, and this is enough for nearly everything people build.</p>
<script>alert(1)</script>
<p>Last, it is tested more than the planes that carry it, and it will be read in fifty years from now.</p>
</article>
<aside><p>Related: ten more databases you should know about before the year ends.</p></aside>
</main>
<footer><p>Copyright the blog, all rights reserved, every year since the beginning.</p></footer>
</body></html>`

func TestArticle(t *testing.T) {
	at, _ := url.Parse("https://blog.example/posts/sqlite")
	signer := Signer{Key: []byte("k")}
	safe, text, err := Article([]byte(page), "text/html; charset=utf-8", at, signer)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h2>One machine</h2>", `href="https://blog.example/one"`, "<li>No password to lose.</li>",
		"PRAGMA journal_mode", signer.Sign("https://blog.example/posts/a.png"), "A diagram of one file"} {
		if !strings.Contains(safe, want) {
			t.Errorf("no %q in\n%s", want, safe)
		}
	}
	for _, no := range []string{"alert", "onerror", "cookies", "Copyright", "Related", "About us", "Subscribe"} {
		if strings.Contains(safe, no) || strings.Contains(text, no) {
			t.Errorf("%q is in\n%s", no, safe)
		}
	}
	if !strings.Contains(text, "readers wait for no one") {
		t.Errorf("text %q", text)
	}

	// Another character set is read as such.
	latin := []byte("<article><p>" + strings.Repeat("Un caff\xe8 al giorno, e una citt\xe0 che non dorme mai. ", 12) + "</p></article>")
	if _, text, _ := Article(latin, "text/html; charset=iso-8859-1", at, signer); !strings.Contains(text, "Un caffè al giorno, e una città") {
		t.Errorf("latin %q", text)
	}
	// A page with nothing to read gives nothing, one with too much is refused.
	if safe, text, _ := Article([]byte(`<nav><a href="/">Home</a></nav>`), "", at, signer); safe != "" || text != "" {
		t.Errorf("no article: %q %q", safe, text)
	}
	if _, _, err := Article([]byte(strings.Repeat("<p>a</p>", maxElements+1)), "", at, signer); err == nil {
		t.Error("a page without end was read")
	}
}

func TestCut(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("A sentence that says something. ", 30))
	for text, want := range map[string]bool{
		"":                              true,
		"Read more…":                    true,
		"Two lines.":                    true,
		long:                            false,
		long + "\nThe end.":             false,
		long + " And then…":             true,
		long + " and then [...]":        true,
		long + "\nRead more":            true,
		long + "\nContinua a leggere →": true,
		long + " and […]\nThe post A title appeared first on A blog.":                                                     true,
		long + "\nRead more about it in the book that I wrote with my friends over the last ten years, which is out now.": false,
	} {
		if got := Cut(text); got != want {
			t.Errorf("Cut(…%q) = %v", text[max(0, len(text)-60):], got)
		}
	}
}

func TestWhole(t *testing.T) {
	whole := "<p>A single file holds everything, and more. Then the rest of it.</p>"
	if got := Whole("<p>A single file <b>holds</b> everything […]</p>", whole); got != whole {
		t.Errorf("the start twice: %s", got)
	}
	if got := Whole("<p>Read more…</p>", whole); got != whole {
		t.Errorf("a link kept: %s", got)
	}
	comment := "<p>What I think of this piece is that it is right.</p>"
	if got := Whole(comment, whole); !strings.HasPrefix(got, comment) || !strings.HasSuffix(got, whole) {
		t.Errorf("the comment is lost: %s", got)
	}
}
