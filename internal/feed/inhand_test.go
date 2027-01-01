package feed

import "testing"

func TestInHand(t *testing.T) {
	const quay = "https://quay.test/feed.xml"
	for written, want := range map[string]string{
		"feed://quay.test/feed.xml":    quay,
		"feed:" + quay:                 quay,
		"podcast://quay.test/feed.xml": quay,
		"itpc://quay.test/feed.xml":    quay,
		"view-source:" + quay:          quay,
		" <" + quay + "> ":             quay,
		"https://feedly.com/i/subscription/feed%2Fhttps%3A%2F%2Fquay.test%2Ffeed.xml": quay,
		"https://feedly.com/i/subscription/feed/https://quay.test/feed.xml":           quay,
		"https://www.inoreader.com/feed/https%3A%2F%2Fquay.test%2Ffeed.xml":           quay,
		"https://www.inoreader.com/?add_feed=https%3A%2F%2Fquay.test%2Ffeed.xml":      quay,
		"https://feedbin.com/?subscribe=https%3A%2F%2Fquay.test%2Ffeed.xml":           quay,
		"https://www.google.com/url?q=https%3A%2F%2Fquay.test%2Ffeed.xml&sa=D":        quay,
		"https://feedly.com/i/subscription/feed%2Fhttps%3A%2F%2Fquay.test%2F%3Fa%3D1": "https://quay.test/?a=1",
		"https://feedly.com/i/welcome":                                                "https://feedly.com/i/welcome",
		"https://feedbin.com/?subscribe=javascript%3Ax":                               "https://feedbin.com/?subscribe=javascript%3Ax",
		"r/selfhosted":                  "https://www.reddit.com/r/selfhosted",
		"/r/golang/":                    "https://www.reddit.com/r/golang",
		"https://t.me/quaynews":         "https://t.me/s/quaynews",
		"https://t.me/quaynews/42":      "https://t.me/s/quaynews",
		"https://t.me/s/quaynews":       "https://t.me/s/quaynews",
		"quay.test":                     "quay.test",
		"@ada@quay.test":                "@ada@quay.test",
		"https://quay.test/feed/2026/a": "https://quay.test/feed/2026/a",
	} {
		if got := InHand(written); got != want {
			t.Errorf("%s: %s, want %s", written, got, want)
		}
	}
}

func TestClosed(t *testing.T) {
	for address, want := range map[string]string{
		"https://x.com/ada": "X", "https://mobile.twitter.com/ada": "X", "https://www.instagram.com/ada/": "Instagram",
		"https://it.linkedin.com/company/quay": "LinkedIn", "https://open.spotify.com/show/1": "Spotify",
		"https://podcasters.spotify.com/pod/show/quay": "", "https://engineering.atspotify.com/": "", "https://quay.test/x.com": "",
	} {
		if got := Closed(at(t, address)); got != want {
			t.Errorf("%s: %q, want %q", address, got, want)
		}
	}
}

func TestEmbed(t *testing.T) {
	const ask = "https://www.youtube.com/oembed?format=json&url=https%3A%2F%2Fwww.youtube.com%2Fwatch%3Fv%3DdQw4w9WgXcQ"
	for address, want := range map[string]string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=12": ask, "https://youtu.be/dQw4w9WgXcQ?si=x": ask, "https://m.youtube.com/shorts/dQw4w9WgXcQ": ask,
		"https://vimeo.com/76979871":    "https://vimeo.com/api/oembed.json?url=https%3A%2F%2Fvimeo.com%2F76979871",
		"https://www.youtube.com/@quay": "", "https://youtu.be/": "", "https://vimeo.com/quay": "",
	} {
		if got := Embed(at(t, address)); got != want {
			t.Errorf("%s: %s", address, got)
		}
	}
	for answer, want := range map[string]string{`{"author_url":"https:\/\/vimeo.com\/quay"}`: "https://vimeo.com/quay", `{"author_url":"javascript:x"}`: "", `<`: ""} {
		if got := Author([]byte(answer)); got != want {
			t.Errorf("%s: %s", answer, got)
		}
	}
}
