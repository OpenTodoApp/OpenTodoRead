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
