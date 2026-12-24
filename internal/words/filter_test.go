package words

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestFilters(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	for typed, want := range map[string]string{
		"kind:podcast":                   "kind podcast",
		"Tipo:Articolo -stato:letto":     "kind article, not is read",
		"is:unread minutes:<10 go":       "is unread, minutes 0-9, go",
		"minuti:>20":                     "minutes 21-2147483647",
		"minutes:5-15 -minutes:7":        "minutes 5-15, not minutes 0-7",
		"before:2026-12-01":              "before 2026-12-01",
		"after:2026-06 prima:2027":       "after 2026-06-01, before 2027-01-01",
		"after:7d dal:30g":               "after 2026-12-17, after 2026-11-24",
		`kind:podcast "local first"`:     "kind podcast, local first",
		"apple kind:":                    "apple", // still typing, up to here
		"apple kind:pod":                 "apple",
		"apple minutes:5-":               "apple",
		"apple before:2026-1":            "apple",
		"apple is:un":                    "apple",
		"apple kind:pod pie":             "apple, kind, pod, pie", // text from here on
		"is:this":                        "is, this",
		"minutes:<5-9":                   "minutes, 5, 9",
		"before:sunset":                  "before, sunset",
		"before:2026-13-01":              "before, 2026, 13, 01",
		"after:0d":                       "after, 0d",
		"https://example.com kind of":    "https, example, com, kind, of",
		"kind:podcast -kind:newsletter ": "kind podcast, not kind newsletter",
	} {
		var got []string
		for _, x := range Parse(typed) {
			p := x.Phrase()
			if f := x.Filter; f != nil {
				p = f.Field + " " + f.Value
				if f.Field == "minutes" {
					p = fmt.Sprintf("minutes %d-%d", f.Min, f.Max)
				} else if f.Value == "" {
					p += f.When(now).Format(time.DateOnly)
				}
			}
			if x.Not {
				p = "not " + p
			}
			got = append(got, p)
		}
		if g := strings.Join(got, ", "); g != want {
			t.Errorf("Parse(%q) = %q, want %q", typed, g, want)
		}
	}
	for typed, want := range map[string][2]bool{"kind:podcast": {true, false}, "-kind:podcast": {false, false}, "source:verge is:unread": {true, true}} {
		if q := Parse(typed); q.Asks() != want[0] || q.Names() != want[1] {
			t.Errorf("%q asks %v names %v", typed, q.Asks(), q.Names())
		}
	}
}
