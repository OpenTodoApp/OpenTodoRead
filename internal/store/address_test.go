package store

import "testing"

func TestCleanAddress(t *testing.T) {
	for in, want := range map[string]string{
		" go.dev/blog ":                        "https://go.dev/blog",
		"https://Go.dev/Blog#intro":            "https://go.dev/Blog",
		"https://a.example/?utm_source=x&id=2": "https://a.example/?id=2",
		"https://a.example/p?fbclid=1":         "https://a.example/p",
		"https://a.example/p?b=2&a=1":          "https://a.example/p?b=2&a=1",
		"https://name:secret@a.example/p":      "https://a.example/p",
		"https://a.example/#!/page":            "https://a.example/#!/page",
		"javascript:alert(1)":                  "",
		"ftp://a.example/file":                 "",
		"just words":                           "",
		"word":                                 "",
		"":                                     "",
	} {
		if got, ok := CleanAddress(in); got != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", in, got, ok, want)
		}
	}
	for _, same := range []string{"http://a.example/p/", "https://a.example/p?utm_medium=rss", "a.example/p#top"} {
		if addressKey(same) != addressKey("https://a.example/p") {
			t.Errorf("%q is another page", same)
		}
	}
	for _, other := range []string{"https://a.example/p?id=1", "https://a.example/p/q", "https://b.example/p", "https://a.example/P"} {
		if addressKey(other) == addressKey("https://a.example/p") {
			t.Errorf("%q is the same page", other)
		}
	}
}
