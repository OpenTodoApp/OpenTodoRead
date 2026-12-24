package content

import (
	"net/url"
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	base, _ := url.Parse("https://blog.example/post/1")
	s := Signer{Key: []byte("k")}
	safe, summary := Clean(`<p onclick="x()" style="color:red">Hello <a href="/about">there</a>
<script>alert(1)</script><img src="pic.jpg" srcset="big.jpg 2x"><iframe src="https://evil.example"></iframe>
<a href="javascript:alert(1)">bad</a></p>`, base, s)
	for _, banned := range []string{"onclick", "style", "script", "alert", "srcset", "iframe", "javascript"} {
		if strings.Contains(safe, banned) {
			t.Errorf("%q in %s", banned, safe)
		}
	}
	if !strings.Contains(safe, `href="https://blog.example/about"`) || !strings.Contains(safe, `rel="nofollow noreferrer noopener"`) && !strings.Contains(safe, "noreferrer") {
		t.Errorf("link: %s", safe)
	}
	want := s.ImagePath("https://blog.example/post/pic.jpg")
	if !strings.Contains(safe, `src="`+strings.ReplaceAll(want, "&", "&amp;")+`"`) {
		t.Errorf("image not proxied: %s", safe)
	}
	if summary != "Hello there bad" {
		t.Errorf("summary %q", summary)
	}
	if !s.Valid("https://blog.example/post/pic.jpg", s.Sign("https://blog.example/post/pic.jpg")) || s.Valid("https://x", s.Sign("https://y")) {
		t.Error("signatures")
	}
}

func TestShorten(t *testing.T) {
	if got := Shorten("one two three four", 10); got != "one two…" {
		t.Errorf("%q", got)
	}
}

func TestText(t *testing.T) {
	got := Text("<h2>Title</h2><p>One  <b>two</b></p><ul><li>three</li></ul>", 100)
	if got != "Title\nOne two\nthree" {
		t.Fatalf("%q", got)
	}
	if got := Text("<p>"+strings.Repeat("word ", 100)+"</p>", 20); len([]rune(got)) > 21 {
		t.Fatalf("not shortened: %q", got)
	}
}

func TestDirect(t *testing.T) {
	base, _ := url.Parse("https://blog.example/post/1")
	s := Signer{Key: []byte("k")}
	safe, _ := Clean(`<p><img src="a.png?x=1&y=2" alt="A"> src=&quot;/api/v1/image?u=x&amp;s=y&quot;</p>`, base, s)
	got := s.Direct(safe)
	if !strings.Contains(got, `<img src="https://blog.example/post/a.png?x=1&amp;y=2" alt="A"`) || !strings.Contains(got, `/api/v1/image?u=x`) {
		t.Errorf("%s", got)
	}
	if got := s.Direct(`<img src="/api/v1/image?u=https%3A%2F%2Fevil.example&amp;s=nope">`); got != `<img src="">` {
		t.Errorf("an address nobody signed: %s", got)
	}
}

func TestPicture(t *testing.T) {
	signer := Signer{Key: []byte("k")}
	big := `<img src="https://example.com/a.jpg?w=1&amp;h=2" alt="">`
	for name, c := range map[string]struct{ html, want string }{
		"none":                 {"<p>Words</p>", ""},
		"the first":            {"<p>Words</p>" + big + `<img src="https://example.com/b.jpg">`, "https://example.com/a.jpg?w=1&h=2"},
		"not a counter's dot":  {`<img src="https://t.example/p.gif" width="1" height="1">` + big, "https://example.com/a.jpg?w=1&h=2"},
		"nor a badge":          {`<img src="https://t.example/share.png" width="96">`, ""},
		"nor one in the page":  {`<img src="data:image/gif;base64,R0lGOD">`, ""},
		"a large one is taken": {`<img src="https://example.com/a.jpg" width="800" height="600">`, "https://example.com/a.jpg"},
	} {
		want := c.want
		if want != "" {
			want = signer.ImagePath(want)
		}
		safe, _ := Clean(c.html, nil, signer)
		if got := Picture(safe); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}
