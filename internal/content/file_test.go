package content

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestCleanFile(t *testing.T) {
	hash := strings.Repeat("ab", 32)
	other := "https://" + strings.Repeat("cd", 32) + ".file.invalid/"
	pieces := []Piece{
		{Name: "text/toc.xhtml", HTML: `<nav id="toc"><a href="one.xhtml">One</a> <a href="../text/two%20b.xhtml#caf%C3%A9">Two</a> <a href="gone.xhtml">Gone</a> <a href="` + other + `#x">Other</a></nav>`},
		{Name: "text/one.xhtml", HTML: `<h1 id="labels">One</h1><p>Tide<a id="r1" href="notes.xhtml#n1">1</a> <a href="#nowhere">there</a> <a href="javascript:alert(1)">run</a> <a href="https://example.org/#top">web</a></p>`},
		{Name: "text/two b.xhtml", HTML: `<h2 id="café" onclick="alert(1)">Two</h2><p id="café">Again <a href="toc.xhtml#toc">contents</a> <a href="one.xhtml#lost">back</a></p>`},
		{Name: "text/notes.xhtml", HTML: `<p id="in-1"><a name="n1"></a>A note. <a href="one.xhtml#r1">↩</a></p>`, Aside: true},
		{Name: "text/ad.xhtml", HTML: `<p>Never linked.</p>`, Aside: true},
	}
	safe, plain, _ := CleanFile(pieces, nil, hash, true, Signer{Key: []byte("k")})
	want := `<a id="in-4"></a><a href="#in-1" rel="nofollow noreferrer">One</a> <a href="#in-2" rel="nofollow noreferrer">Two</a> Gone Other
<hr>
<a id="in-1"></a><h1>One</h1><p>Tide<a href="#in-3" id="in-5" rel="nofollow noreferrer">1</a> there run <a href="https://example.org/#top" rel="nofollow noreferrer noopener" target="_blank">web</a></p>
<hr>
<h2 id="in-2">Two</h2><p>Again <a href="#in-4" rel="nofollow noreferrer">contents</a> <a href="#in-1" rel="nofollow noreferrer">back</a></p>
<hr>
<p><a id="in-3"></a>A note. <a href="#in-5" rel="nofollow noreferrer">↩</a></p>`
	if safe != want {
		t.Errorf("got\n%s\nwant\n%s", safe, want)
	}
	if strings.Contains(plain, "Never") || !strings.HasSuffix(plain, "A note. ↩") {
		t.Errorf("text %q", plain)
	}

	// What shows nothing leaves no line, and a link to it goes to what comes next.
	safe, _, _ = CleanFile([]Piece{{Name: "cover", HTML: `<svg></svg>`}, {Name: "a", HTML: `<p>x <a href="cover">cover</a></p><img src="b.png">`}}, nil, hash, false, Signer{Key: []byte("k")})
	if safe != `<a id="in-1"></a><p>x <a href="#in-1" rel="nofollow noreferrer">cover</a></p>` {
		t.Errorf("%s", safe)
	}
}

// Outside a file a link to a place in its own page is still one to the page.
func TestCleanOwnPlace(t *testing.T) {
	if safe, _ := Clean(`<a href="#n1">1</a>`, &url.URL{Scheme: "https", Host: "example.org", Path: "/a"}, Signer{}); !strings.Contains(safe, `href="https://example.org/a#n1"`) {
		t.Errorf("%s", safe)
	}
}

// The contents of a book lead only to places in its text, as plain names, whatever the book says.
func TestCleanFileChapters(t *testing.T) {
	hash := strings.Repeat("ab", 32)
	clean := func(pieces []Piece, chapters ...Chapter) (string, []Chapter) {
		t.Helper()
		safe, _, kept := CleanFile(pieces, chapters, hash, false, Signer{Key: []byte("k")})
		for _, c := range kept {
			if strings.Count(safe, `id="`+c.At+`"`) != 1 {
				t.Errorf("%q leads to %q in %s", c.Name, c.At, safe)
			}
		}
		return safe, kept
	}
	pieces := []Piece{
		{Name: "cover.xhtml", HTML: `<svg></svg>`},
		{Name: "a b.xhtml", HTML: `<section id="one"><h1>One</h1><p>Tide <a href="#two">on</a>.</p></section><p id="two">Two</p><script id="gone"></script>`},
		{Name: "ad.xhtml", HTML: `<p>Never linked.</p>`, Aside: true},
	}
	safe, got := clean(pieces,
		Chapter{"Cover", 0, "/cover.xhtml"},
		Chapter{"Part", 0, ""}, // only words: it starts where the first under it does
		Chapter{"<b>One</b>", 1, "/a%20b.xhtml#one"},
		Chapter{"Two", 1, "/a%20b.xhtml#two"},
		Chapter{"Not there", 1, "/a%20b.xhtml#nowhere"},
		Chapter{"Taken away", 1, "/a%20b.xhtml#gone"},
		Chapter{"No page", 0, "/c.xhtml"},
		Chapter{"Out of the order", 0, "/ad.xhtml"},
		Chapter{"Away", 0, "https://example.org/a%20b.xhtml"},
		Chapter{"Run", 0, "javascript:alert(1)"},
	)
	want := []Chapter{{"Cover", 0, "in-2"}, {"Part", 0, "in-3"}, {"<b>One</b>", 1, "in-3"}, {"Two", 1, "in-1"}, {"Not there", 1, "in-4"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %v\nin %s", got, safe)
	}
	if strings.Contains(safe, "Never") {
		t.Errorf("a page only the contents name is read: %s", safe)
	}

	long := Chapter{strings.Repeat("x", 5000), 0, "/a%20b.xhtml"}
	if _, got = clean(pieces, long); len(got) != 1 || len([]rune(got[0].Name)) != longestChapter {
		t.Errorf("a long name: %d", len(got))
	}
	var many []Chapter
	for range 100 {
		for depth := range 5 {
			many = append(many, Chapter{"x", depth, "/a%20b.xhtml"})
		}
	}
	if _, got = clean(pieces, many[:50]...); len(got) != 30 { // three levels of the five
		t.Errorf("deep: %d", len(got))
	}
	if _, got = clean(pieces, append(many, many...)...); len(got) != 200 { // of too many, the deepest go first
		t.Errorf("many: %d", len(got))
	}
	if _, got = clean(pieces, slices.Repeat([]Chapter{long}, 5000)...); len(got) != mostChapters {
		t.Errorf("most: %d", len(got))
	}
}
