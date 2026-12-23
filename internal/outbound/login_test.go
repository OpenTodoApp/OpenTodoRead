package outbound

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestALoginIsForItsOwnSite(t *testing.T) {
	for _, c := range []struct {
		site, address string
		want          bool
	}{
		{"https://a.test", "https://a.test/feed", true},
		{"https://a.test", "https://A.test:443/feed", true},
		{"https://a.test:8443", "https://a.test:8443/", true},
		{"http://a.test", "https://a.test/feed", true}, // the same site, better kept
		{"https://a.test", "http://a.test/feed", false},
		{"https://a.test", "https://www.a.test/feed", false},
		{"https://a.test", "https://b.test/feed", false},
		{"https://a.test", "https://a.test:8443/feed", false},
		{"http://a.test:8080", "https://a.test/feed", false},
		{"", "https://a.test/feed", false},
	} {
		u, err := url.Parse(c.address)
		if err != nil {
			t.Fatal(err)
		}
		if got := (&Login{Site: c.site}).For(u); got != c.want {
			t.Errorf("%s for %s: %v", c.site, c.address, got)
		}
	}
	if (*Login)(nil).For(&url.URL{Scheme: "https", Host: "a.test"}) {
		t.Error("no login is for a site")
	}
}

func TestALoginNeverFollowsARedirectElsewhere(t *testing.T) {
	var got []string
	seen := func(name string, next func() string) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, password, _ := r.BasicAuth()
			got = append(got, fmt.Sprintf("%s%s %s:%s", name, r.URL.Path, user, password))
			if to := next(); to != "" && r.URL.Path != "/end" {
				http.Redirect(w, r, to, http.StatusFound)
			}
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	var home, away *httptest.Server
	home = seen("home", func() string { return away.URL + "/feed" })
	away = seen("away", func() string { return home.URL + "/end" })
	u, _ := url.Parse(home.URL)
	login := &Login{Site: SiteOf(u), Name: "ann", Password: "harbour"}
	c := New("test", true)
	if _, err := c.Get(t.Context(), Request{URL: home.URL + "/feed", Login: login}); err != nil {
		t.Fatal(err)
	}
	if want := "home/feed ann:harbour|away/feed :|home/end ann:harbour"; strings.Join(got, "|") != want {
		t.Errorf("got %v", got)
	}
	got = nil
	resp, err := c.Open(t.Context(), Request{URL: away.URL + "/end", Login: login})
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if got[0] != "away/end :" {
		t.Errorf("sent to another site: %v", got)
	}
}

func TestALoginIsNeverPrinted(t *testing.T) {
	l := Login{Site: "https://a.test", Name: "ann", Password: "harbour"}
	raw, err := json.Marshal(map[string]any{"l": l, "p": &l})
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{fmt.Sprint(l), fmt.Sprint(&l), fmt.Sprintf("%+v %#v", l, &l), l.LogValue().String(), string(raw)} {
		if strings.Contains(out, "ann") || strings.Contains(out, "harbour") {
			t.Errorf("printed: %s", out)
		}
	}
}

func TestWantsLogin(t *testing.T) {
	for _, c := range []struct {
		status    int
		challenge []string
		want      bool
	}{
		{401, []string{`Basic realm="x"`}, true}, {401, nil, true}, {401, []string{"Digest x", "basic"}, true},
		{401, []string{"Digest x"}, false}, {403, []string{"Basic"}, false}, {200, nil, false},
	} {
		if got := (&Answer{Status: c.status, Challenge: c.challenge}).WantsLogin(); got != c.want {
			t.Errorf("%d %v: %v", c.status, c.challenge, got)
		}
	}
}
