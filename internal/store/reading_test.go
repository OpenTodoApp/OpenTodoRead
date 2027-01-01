package store

import (
	"strings"
	"testing"
)

func TestReadingSize(t *testing.T) {
	for html, want := range map[string]int{
		"": 0, "<p>One  two</p>\n <p>three</p>": 13, `<a href="https://a.example/long" title="no">a</a> &amp; b`: 5,
		"<p>咖啡</p>": 6, "città": 5, "a < b": 2, "&nowhere near": 13,
	} {
		if got := ReadingSize(html); got != want {
			t.Errorf("%q: %d, not %d", html, got, want)
		}
	}
	// The links of an encyclopaedia take no time.
	page := strings.Repeat(`<a href="https://en.example.org/wiki/Somewhere_far_away" rel="nofollow noreferrer" title="Somewhere">word</a> and `, 690)
	if got := ReadingMinutes(ReadingSize(page)); got != 4 {
		t.Errorf("%d minutes", got)
	}
}

func BenchmarkReadingSize(b *testing.B) {
	page := strings.Repeat("<p>Some words of a text, with <b>bold</b> ones.</p>", 1000)
	b.SetBytes(int64(len(page)))
	for b.Loop() {
		ReadingSize(page)
	}
}
