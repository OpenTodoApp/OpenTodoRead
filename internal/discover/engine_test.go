package discover

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type fake func(*http.Request) (int, string)

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body := f(r)
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
}

// Each engine is asked as its documentation says, with the key in a header, never in the address.
func TestEngines(t *testing.T) {
	for engine, answer := range map[string]string{
		Tavily:  `{"results":[{"title":"A","url":"https://a.test/","content":"x","score":0.9}]}`,
		Exa:     `{"results":[{"title":"A","url":"https://a.test/"}]}`,
		Brave:   `{"type":"search","query":{"original":"x"},"web":{"type":"search","results":[{"title":"A","url":"https://a.test/"}]}}`,
		SearXNG: `{"query":"x","results":[{"title":"A","url":"https://a.test/","engines":["one"]}]}`,
	} {
		c := Config{Engine: engine, Key: " k1 "}
		if engine == SearXNG {
			c = Config{Engine: engine, URL: "search.home/"}
		}
		if err := c.Check(); err != nil {
			t.Fatal(engine, err)
		}
		var sent string
		h := &http.Client{Transport: fake(func(r *http.Request) (int, string) {
			sent = r.Method + " " + r.URL.String() + " " + r.Header.Get("Authorization") + r.Header.Get("X-Subscription-Token")
			if r.Body != nil {
				raw, _ := io.ReadAll(r.Body)
				sent += " " + string(raw)
			}
			return 200, answer
		})}
		got, err := c.Search(t.Context(), h, "sea birds", "it")
		if err != nil || len(got) != 1 || got[0].URL != "https://a.test/" || got[0].Title != "A" {
			t.Errorf("%s: %v %v", engine, got, err)
		}
		want := map[string]string{
			Tavily:  `POST https://api.tavily.com/search Bearer k1 {"max_results":20,"query":"sea birds","search_depth":"basic"}`,
			Exa:     `POST https://api.exa.ai/search Bearer k1 {"numResults":10,"query":"sea birds"}`,
			Brave:   `GET https://api.search.brave.com/res/v1/web/search?count=20&country=ALL&q=sea+birds&result_filter=web&search_lang=it k1`,
			SearXNG: `GET https://search.home/search?format=json&language=it&q=sea+birds `,
		}[engine]
		if sent != want {
			t.Errorf("%s was asked\n%s\nnot\n%s", engine, sent, want)
		}
	}
}

// What a watcher asks: the last week, and when each page is from, as each engine says it.
func TestLatest(t *testing.T) {
	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	for engine, x := range map[string]struct{ answer, asked string }{
		Tavily:  {`{"results":[{"url":"https://a.test/x","published_date":"Mon, 28 Dec 2026 10:00:00 GMT"}]}`, `"time_range":"week"`},
		Exa:     {`{"results":[{"url":"https://a.test/x","publishedDate":"2026-12-28T10:00:00.000Z"}]}`, `"startPublishedDate":"2026-12-22T09:00:00Z"`},
		Brave:   {`{"web":{"results":[{"url":"https://a.test/x","page_age":"2026-12-28T10:00:00"}]}}`, `freshness=pw`},
		SearXNG: {`{"results":[{"url":"https://a.test/x","publishedDate":"2026-12-28T10:00:00"},{"url":"https://a.test/y","publishedDate":null}]}`, `time_range=week`},
	} {
		c := Config{Engine: engine, Key: "k", URL: "https://search.home"}
		var sent string
		h := &http.Client{Transport: fake(func(r *http.Request) (int, string) {
			sent = r.URL.String()
			if r.Body != nil {
				raw, _ := io.ReadAll(r.Body)
				sent += string(raw)
			}
			return 200, x.answer
		})}
		got, err := c.Latest(t.Context(), h, "birds", "", now)
		if err != nil || len(got) == 0 || !got[0].Published.Equal(time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)) || !strings.Contains(sent, x.asked) {
			t.Errorf("%s: %v %v, asked %s", engine, got, err, sent)
		}
	}
}

func TestRefusals(t *testing.T) {
	for _, x := range []struct {
		engine string
		status int
		body   string
		want   error
	}{
		{Tavily, 401, "", ErrKey}, {Tavily, 432, "", ErrLimit}, {Exa, 402, "", ErrLimit}, {Exa, 403, "", ErrKey},
		{Brave, 422, `{"error":{"code":"SUBSCRIPTION_TOKEN_INVALID"}}`, ErrKey}, {Brave, 429, "", ErrLimit},
		{SearXNG, 403, "", ErrJSON}, {SearXNG, 200, "<html>", ErrJSON},
	} {
		c := Config{Engine: x.engine, Key: "k", URL: "http://search.home"}
		h := &http.Client{Transport: fake(func(*http.Request) (int, string) { return x.status, x.body })}
		if _, err := c.Search(t.Context(), h, "q", ""); !errors.Is(err, x.want) {
			t.Errorf("%s %d: %v, not %v", x.engine, x.status, err, x.want)
		}
	}
	for _, c := range []Config{{}, {Engine: "google", Key: "k"}, {Engine: Brave}, {Engine: Brave, Key: "a\nb"}, {Engine: SearXNG}, {Engine: SearXNG, URL: "ftp://x"}} {
		if c.Check() == nil {
			t.Errorf("%+v passes", c)
		}
	}
}

func TestSiteKey(t *testing.T) {
	for address, want := range map[string]string{
		"https://www.Tide.test/a/b":                "tide.test",
		"https://medium.com/@ada/post":             "medium.com/@ada",
		"https://medium.com/feed/@ada":             "medium.com/@ada",
		"https://www.youtube.com/feeds/videos.xml": "",
		"https://ada.wordpress.com/2026":           "ada.wordpress.com",
		"mailto:a@b.test":                          "",
	} {
		if got := SiteKey(address); got != want {
			t.Errorf("%s: %q, not %q", address, got, want)
		}
	}
	for key, want := range map[string]bool{"en.wikipedia.org": true, "facebook.com": true, "m.facebook.com": true, "x.com": true, "ebay.co.uk": true,
		"netflix.com": false, "ada.wordpress.com": false, "wordpress.com": true, "medium.com/@ada": false, "bloggers.feedspot.com": true, "notfacebook.com": false} {
		if never(key) != want {
			t.Errorf("never(%s) is %v", key, !want)
		}
	}
}
