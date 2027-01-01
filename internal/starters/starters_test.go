package starters

import (
	"net/url"
	"testing"
)

func TestFor(t *testing.T) {
	for _, lang := range []string{"en", "it", "uk", "ru", "xx"} {
		seen := map[string]bool{}
		for _, s := range For(lang) {
			if s.ID == "" || s.Name == "" || len(s.Sources) < 3 {
				t.Errorf("%s: %q has no name or too few sources", lang, s.ID)
			}
			english := false
			for _, src := range s.Sources {
				if u, err := url.Parse(src.URL); err != nil || u.Scheme != "https" || u.Host == "" || src.Title == "" || src.SiteURL == "" {
					t.Errorf("%s: %+v", s.ID, src)
				}
				if seen[src.URL] {
					t.Errorf("%s is in two subjects", src.URL)
				}
				seen[src.URL] = true
				if english && src.Lang != "en" {
					t.Errorf("%s: %s comes after those in English", lang, src.Title)
				}
				english = src.Lang == "en"
				if !english && src.Lang != lang {
					t.Errorf("%s is offered %s", lang, src.Title)
				}
			}
		}
	}
	if it := For("it")[0]; it.Name != "Tecnologia" || it.Sources[0].Lang != "it" {
		t.Errorf("it = %+v", it)
	}
}
