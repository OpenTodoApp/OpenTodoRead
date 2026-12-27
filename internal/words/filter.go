package words

import (
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Filter is what a search asks of an article besides its words.
type Filter struct {
	Field string // "kind", "is", "collection", "site", "minutes", "before" or "after"
	// Values are what it may be, one of them is enough: for kind, "article", "podcast", "newsletter", "book", "pdf" or
	// "video"; for is, "unread", "read", "later", "kept", "started" or "new"; the names of collections, folded; and sites, as in
	// "example.com".
	Values []string
	// Min and Max are the minutes it may take, both included.
	Min, Max int
	// Day is the day of before and after, in UTC, unless Days says how many days before now it is.
	Day  time.Time
	Days int
}

// When is the moment of before and after.
func (f *Filter) When(now time.Time) time.Time {
	if f.Days > 0 {
		return now.AddDate(0, 0, -f.Days)
	}
	return f.Day
}

// filters are the names a person writes before a colon, in the languages of the app, folded.
var filters = map[string]string{
	"kind": "kind", "tipo": "kind", "is": "is", "stato": "is", "minutes": "minutes", "minuti": "minutes",
	"before": "before", "prima": "before", "after": "after", "dal": "after",
	"collection": "collection", "raccolta": "collection", "site": "site", "sito": "site",
}

// values are what a person writes after kind: and is:.
var values = map[string]map[string]string{
	"kind": {"article": "article", "articolo": "article", "podcast": "podcast", "newsletter": "newsletter",
		"book": "book", "libro": "book", "pdf": "pdf", "video": "video"},
	"is": {"unread": "unread", "nuovo": "unread", "read": "read", "letto": "read", "later": "later", "dopo": "later",
		"kept": "kept", "tenuto": "kept", "started": "started", "iniziato": "started", "new": "new", "maiaperto": "new"},
}

var (
	minutesValue = regexp.MustCompile(`^(<|>)?(\d{1,4})(?:-(\d{1,4}))?$`)
	minutesBegun = regexp.MustCompile(`^(<|>|\d{1,4}-)?$`)
	daysValue    = regexp.MustCompile(`^([1-9]\d{0,3})[dg]$`)
	siteValue    = regexp.MustCompile(`^[\p{L}\d-]+(\.[\p{L}\d-]+)+$`)
	siteBegun    = regexp.MustCompile(`^[\p{L}\d.-]*$`)
	dayBegun     = regexp.MustCompile(`^(\d{0,4}|\d{4}-\d?|\d{4}-\d\d-\d?)$`)
)

// filterValue is what a person wrote after the colon of a filter, folded and without its quotes: up to a space that is
// not in quotes, in the parts its commas make. end is where it ends; open says that quotes are still open there.
func filterValue(rest []rune) (parts []string, end int, open bool) {
	var part []rune
	add := func() { parts, part = append(parts, strings.Join(strings.Fields(Fold(string(part))), " ")), nil }
	for ; end < len(rest) && (open || !unicode.IsSpace(rest[end])); end++ {
		switch r := rest[end]; {
		case isQuote(r):
			open = !open
		case r == ',' && !open:
			add()
		default:
			part = append(part, r)
		}
	}
	add()
	return parts, end, open
}

// readFilter reads what a person wrote after the name of a filter; begun says that it may be only the start of it.
func readFilter(field string, parts []string, open bool) (f *Filter, begun bool) {
	f = &Filter{Field: field}
	typed := parts[len(parts)-1]
	switch field {
	case "kind", "is", "collection", "site":
		for i, part := range parts {
			v, starts := oneOf(field, part)
			if v == "" || open {
				return nil, starts && i == len(parts)-1
			}
			f.Values = append(f.Values, v)
		}
		return f, true
	}
	if len(parts) > 1 {
		return nil, false
	}
	switch field {
	case "minutes":
		m := minutesValue.FindStringSubmatch(typed)
		if m == nil || m[1] != "" && m[3] != "" {
			return nil, minutesBegun.MatchString(typed)
		}
		n, _ := strconv.Atoi(m[2])
		switch {
		case m[1] == "<":
			f.Max = n - 1
		case m[1] == ">":
			f.Min, f.Max = n+1, math.MaxInt32
		case m[3] != "":
			f.Min = n
			f.Max, _ = strconv.Atoi(m[3])
		default:
			f.Max = n
		}
		return f, true
	default:
		if m := daysValue.FindStringSubmatch(typed); m != nil {
			f.Days, _ = strconv.Atoi(m[1])
			return f, true
		}
		for _, form := range []string{"2006-01-02", "2006-01", "2006"} {
			if day, err := time.Parse(form, typed); err == nil {
				f.Day = day
				return f, true
			}
		}
		begun = dayBegun.MatchString(typed)
	}
	return nil, begun
}

// oneOf reads one of the values of a filter that takes many; begun says that it may be only the start of one.
func oneOf(field, typed string) (value string, begun bool) {
	switch field {
	case "collection":
		return typed, true
	case "site":
		if siteValue.MatchString(typed) {
			return strings.TrimPrefix(typed, "www."), true
		}
		return "", siteBegun.MatchString(typed)
	}
	for v := range values[field] {
		begun = begun || strings.HasPrefix(v, typed)
	}
	return values[field][typed], begun
}

// OnSite says whether an address is on a site or on a part of it: "export.arxiv.org" is on "arxiv.org".
func OnSite(address, site string) bool {
	u, err := url.Parse(address)
	return err == nil && strings.HasSuffix("."+Fold(u.Hostname()), "."+site)
}
