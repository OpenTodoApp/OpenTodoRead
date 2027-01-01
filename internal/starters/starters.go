// Package starters is the selections Read offers to who starts on a subject: a few sources of each, chosen by hand, whose
// feeds were tried. They are in the program: nothing is asked anywhere until a person follows one.
package starters

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// Source is one source of a selection.
type Source struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	SiteURL string `json:"siteUrl"`
	// Lang is the language it writes in.
	Lang string `json:"lang"`
}

// Subject is a selection, by its name in a language of the app.
type Subject struct {
	ID   string
	Name string
	// About are words on the subject, to tell which sources write about it; empty for one that is no subject (podcasts).
	About   string
	Sources []Source
}

//go:embed starters.json
var file []byte

var all = func() (list []struct {
	ID      string            `json:"id"`
	About   string            `json:"about"`
	Name    map[string]string `json:"name"`
	Sources []Source          `json:"sources"`
}) {
	if err := json.Unmarshal(file, &list); err != nil {
		panic(err) // the tests read it
	}
	return list
}()

// For is every subject for who reads lang: the sources in that language first, then those in English. An unknown language
// is English.
func For(lang string) []Subject {
	out := make([]Subject, 0, len(all))
	for _, s := range all {
		name, ok := s.Name[lang]
		if !ok {
			name = s.Name["en"]
		}
		theirs, others := []Source{}, []Source{}
		for _, src := range s.Sources {
			switch src.Lang {
			case lang:
				theirs = append(theirs, src)
			case "en":
				others = append(others, src)
			}
		}
		out = append(out, Subject{ID: s.ID, Name: name, About: s.About, Sources: slices.Concat(theirs, others)})
	}
	return out
}
