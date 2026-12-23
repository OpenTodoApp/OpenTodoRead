package outbound

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// A key, a token and the text sent with them stay on the site they were given for.
func TestAKeyNeverFollowsARedirectElsewhere(t *testing.T) {
	leaked := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked = true }))
	defer other.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/away", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/here", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/here", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write([]byte(r.Header.Get("X-Api-Key") + " " + string(body)))
	})
	site := httptest.NewServer(mux)
	defer site.Close()

	header := http.Header{"X-Api-Key": {"secret"}}
	ways := map[string]func(address string) (int, string){
		"Send": func(address string) (int, string) {
			a, err := New("test", true).Send(t.Context(), http.MethodPost, address, header, []byte("text"), 0)
			if err != nil {
				t.Fatal(err)
			}
			return a.Status, string(a.Body)
		},
	}
	for name, client := range map[string]*http.Client{"model": ForModel("test"), "sound": ForSound("test"), "collector": ForCollector("test")} {
		ways[name] = func(address string) (int, string) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, address, strings.NewReader("text"))
			if err != nil {
				t.Fatal(err)
			}
			req.Header = header.Clone()
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			body, _ := io.ReadAll(resp.Body)
			return resp.StatusCode, string(body)
		}
	}
	for name, ask := range ways {
		if status, _ := ask(site.URL + "/away"); status != http.StatusTemporaryRedirect || leaked {
			t.Errorf("%s: a redirect elsewhere answered %d, followed: %v", name, status, leaked)
		}
		leaked = false
		if status, body := ask(site.URL + "/moved"); status != http.StatusOK || body != "secret text" {
			t.Errorf("%s: a redirect on the site answered %d %q", name, status, body)
		}
	}
}

func TestOnItsSite(t *testing.T) {
	for _, c := range []struct {
		from, to string
		follow   bool
	}{
		{"https://api.example.com/v1", "https://api.example.com/v2", true},
		{"http://todo.example.com/", "https://todo.example.com/", true},
		{"https://api.example.com/", "http://api.example.com/", false},
		{"https://example.com/", "https://sub.example.com/", false},
		{"https://example.com/", "https://example.com:8443/", false},
	} {
		from, _ := url.Parse(c.from)
		to, _ := url.Parse(c.to)
		if err := onItsSite(&http.Request{URL: to}, []*http.Request{{URL: from}}); (err == nil) != c.follow {
			t.Errorf("%s to %s: %v", c.from, c.to, err)
		}
	}
}
