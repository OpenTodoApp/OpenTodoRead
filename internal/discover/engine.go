// Package discover finds sites to follow about a subject: it asks the search engine the owner set up, reads the pages
// that recommend sites, and keeps the sites that have a feed, are written these days and are about the subject.
package discover

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
)

// The engines. Read has no key of its own: each owner brings theirs.
const (
	Tavily  = "tavily"
	Brave   = "brave"
	Exa     = "exa"
	SearXNG = "searxng"
)

// Config is the engine the owner set up: URL is the address of their SearXNG, Key the key of the others.
type Config struct {
	Engine string `json:"engine"`
	URL    string `json:"url,omitempty"`
	Key    string `json:"-"`
}

var (
	ErrConfig = errors.New("name an engine (tavily, brave, exa or searxng) with its key, or the address of a SearXNG")
	// ErrKey says that the engine refuses the key, ErrLimit that its searches are used up for now, and ErrJSON that a
	// SearXNG does not answer programs until its owner lets it.
	ErrKey   = errors.New("the search engine refuses the key")
	ErrLimit = errors.New("the search engine has no searches left for now")
	ErrJSON  = errors.New("this SearXNG does not answer in JSON: add json to search.formats in its settings.yml")
)

// Check tidies c and says whether it is complete.
func (c *Config) Check() error {
	c.Key, c.URL = strings.TrimSpace(c.Key), strings.TrimRight(strings.TrimSpace(c.URL), "/")
	switch c.Engine {
	case Tavily, Brave, Exa:
		c.URL = ""
		if c.Key == "" || len(c.Key) > 500 || strings.ContainsAny(c.Key, "\r\n") {
			return ErrConfig
		}
	case SearXNG:
		c.Key = ""
		if c.URL != "" && !strings.Contains(c.URL, "://") {
			c.URL = "https://" + c.URL
		}
		u, err := url.Parse(c.URL)
		if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || len(c.URL) > 2048 {
			return ErrConfig
		}
	default:
		return ErrConfig
	}
	return nil
}

// Result is a page the engine found. Published is when the engine takes it to be from; zero when it does not say.
type Result struct {
	URL, Title string
	Published  time.Time
}

// base are the engines' addresses.
var base = map[string]string{
	Tavily: "https://api.tavily.com/search",
	Brave:  "https://api.search.brave.com/res/v1/web/search",
	Exa:    "https://api.exa.ai/search",
}

const (
	perSearch   = 20 // the most Brave gives at once
	engineTime  = 20 * time.Second
	answerLimit = 4 << 20
)

// Search asks the engine for the pages about query, in a language by preference. h must keep the key on the engine's
// own site (outbound.ForModel).
func (c Config) Search(ctx context.Context, h *http.Client, query, lang string) ([]Result, error) {
	return c.ask(ctx, h, query, lang, time.Time{})
}

// Latest is Search for the pages of the last week, as the engine dates them.
func (c Config) Latest(ctx context.Context, h *http.Client, query, lang string, now time.Time) ([]Result, error) {
	return c.ask(ctx, h, query, lang, now.AddDate(0, 0, -7))
}

func (c Config) ask(ctx context.Context, h *http.Client, query, lang string, since time.Time) ([]Result, error) {
	ctx, cancel := context.WithTimeout(ctx, engineTime)
	defer cancel()
	r, err := c.request(ctx, query, lang, since)
	if err != nil {
		return nil, err
	}
	r.Header.Set("Accept", "application/json")
	resp, err := h.Do(r)
	if err != nil {
		return nil, errors.New(c.Engine + " did not answer") // the error may hold the words searched
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, answerLimit))
	if err != nil {
		return nil, errors.New(c.Engine + " stopped answering")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, c.refusal(resp.StatusCode, body)
	}
	type page struct {
		URL, Title string
		// When, as each engine calls it.
		Published1 string `json:"published_date"`
		Published2 string `json:"publishedDate"`
		Published3 string `json:"page_age"`
	}
	var got struct {
		Results []page
		Web     struct{ Results []page }
	}
	if err := json.Unmarshal(body, &got); err != nil {
		if c.Engine == SearXNG {
			return nil, ErrJSON
		}
		return nil, fmt.Errorf("%s answered something that is not JSON", c.Engine)
	}
	out := []Result{}
	for _, p := range append(got.Results, got.Web.Results...) {
		out = append(out, Result{URL: p.URL, Title: p.Title, Published: feed.ParseTime(cmp.Or(p.Published1, p.Published2, p.Published3))})
	}
	return out[:min(perSearch, len(out))], nil
}

// request asks for the pages since then, or for all when since is zero.
func (c Config) request(ctx context.Context, query, lang string, since time.Time) (*http.Request, error) {
	at := cmp.Or(base[c.Engine], c.URL+"/search")
	post := func(body map[string]any) (*http.Request, error) {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r, err := http.NewRequestWithContext(ctx, http.MethodPost, at, bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+c.Key)
		return r, nil
	}
	switch c.Engine {
	case Tavily:
		body := map[string]any{"query": query, "max_results": perSearch, "search_depth": "basic"}
		if !since.IsZero() {
			body["topic"], body["time_range"], body["include_published_date"] = "general", "week", true
		}
		return post(body)
	case Exa:
		body := map[string]any{"query": query, "numResults": 10} // more cost more
		if !since.IsZero() {
			body["startPublishedDate"] = since.UTC().Format(time.RFC3339)
		}
		return post(body)
	}
	q := url.Values{"q": {query}}
	if c.Engine == Brave {
		q.Set("count", fmt.Sprint(perSearch))
		q.Set("country", "ALL")
		q.Set("search_lang", cmp.Or(lang, "en"))
		q.Set("result_filter", "web")
		if !since.IsZero() {
			q.Set("freshness", "pw")
		}
	} else {
		q.Set("format", "json")
		q.Set("language", cmp.Or(lang, "all"))
		if !since.IsZero() {
			q.Set("time_range", "week")
		}
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, at+"?"+q.Encode(), nil)
	if err == nil && c.Engine == Brave {
		r.Header.Set("X-Subscription-Token", c.Key)
	}
	return r, err
}

// refusal is what an answer other than 200 means.
func (c Config) refusal(status int, body []byte) error {
	switch {
	case c.Engine == SearXNG && status == http.StatusForbidden:
		return ErrJSON
	case status == http.StatusUnauthorized, status == http.StatusForbidden, c.Engine == Brave && bytes.Contains(body, []byte("SUBSCRIPTION_")):
		return ErrKey
	case status == http.StatusPaymentRequired, status == http.StatusTooManyRequests, c.Engine == Tavily && (status == 432 || status == 433):
		return ErrLimit
	}
	return fmt.Errorf("%s answered %d", c.Engine, status)
}
