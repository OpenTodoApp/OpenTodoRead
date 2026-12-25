package outbound

import (
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func zipped(t *testing.T, text string) string {
	t.Helper()
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	_, _ = zw.Write([]byte(text))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestCompressedAnswers(t *testing.T) {
	whole := zipped(t, "the feed")
	badSum := []byte(whole)
	badSum[len(badSum)-5] ^= 1 // the last byte of the checksum
	for name, c := range map[string]struct {
		status        int
		label         string
		body          string
		plain         string // what the site answers when asked for no compression; broken again when empty
		want          string
		asked         int
		broken, large bool
	}{
		"sound":                    {body: whole, want: "the feed", asked: 1},
		"label in capitals":        {label: "GZIP", body: whole, want: "the feed", asked: 1},
		"in two parts":             {body: whole + zipped(t, " goes on"), want: "the feed goes on", asked: 1},
		"bytes after the end":      {body: whole + "\x00\x80junk that is no gzip", want: "the feed", asked: 1},
		"nothing at all":           {body: "", want: "", asked: 1},
		"not gzip, plain is sound": {body: "<rss/>", plain: "<rss/>", want: "<rss/>", asked: 2},
		"cut, plain is sound":      {body: whole[:len(whole)-9], plain: "the feed", want: "the feed", asked: 2},
		"wrong checksum":           {body: string(badSum), asked: 2, broken: true},
		"not gzip, always":         {body: "<rss/>", asked: 2, broken: true},
		"an error is not repeated": {status: 503, body: "busy", asked: 1},
		"too large once unzipped":  {body: zipped(t, strings.Repeat("a", 4096)), asked: 1, large: true},
		"too large in two parts":   {body: zipped(t, strings.Repeat("a", 60)) + zipped(t, strings.Repeat("a", 60)), asked: 1, large: true},
	} {
		t.Run(name, func(t *testing.T) {
			asked := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				asked++
				w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
				if r.Header.Get("Accept-Encoding") == "identity" && c.plain != "" {
					_, _ = w.Write([]byte(c.plain))
					return
				}
				w.Header().Set("Content-Encoding", "gzip")
				if c.label != "" {
					w.Header().Set("Content-Encoding", c.label)
				}
				if c.status != 0 {
					w.WriteHeader(c.status)
				}
				_, _ = w.Write([]byte(c.body))
			}))
			defer srv.Close()
			a, err := New("test", true).Get(t.Context(), Request{URL: srv.URL, Limit: 100})
			if asked != c.asked {
				t.Errorf("asked %d times", asked)
			}
			switch {
			case c.large:
				if !errors.Is(err, ErrTooLarge) {
					t.Errorf("got %v", err)
				}
			case c.broken:
				if !errors.Is(err, ErrCompression) || !strings.Contains(err.Error(), `bytes of "application/rss+xml", starting `) {
					t.Errorf("got %v", err)
				}
			case err != nil || string(a.Body) != c.want || c.status != 0 && a.Status != c.status:
				t.Errorf("got %+v, %v", a, err)
			}
		})
	}
}
