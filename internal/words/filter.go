package words

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Filter is what a search asks of an article besides its words.
type Filter struct {
	Field string // "kind", "is", "minutes", "before" or "after"
	// Value is, for kind, "article", "podcast" or "newsletter"; for is, "unread", "read", "later" or "kept".
	Value string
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
}

// values are what a person writes after kind: and is:.
var values = map[string]map[string]string{
	"kind": {"article": "article", "articolo": "article", "podcast": "podcast", "newsletter": "newsletter"},
	"is": {"unread": "unread", "nuovo": "unread", "read": "read", "letto": "read", "later": "later", "dopo": "later",
		"kept": "kept", "tenuto": "kept"},
}

var (
	minutesValue = regexp.MustCompile(`^(<|>)?(\d{1,4})(?:-(\d{1,4}))?$`)
	minutesBegun = regexp.MustCompile(`^(<|>|\d{1,4}-)?$`)
	daysValue    = regexp.MustCompile(`^([1-9]\d{0,3})[dg]$`)
	dayBegun     = regexp.MustCompile(`^(\d{0,4}|\d{4}-\d?|\d{4}-\d\d-\d?)$`)
)

// readFilter reads what a person wrote after the name of a filter; begun says that it may be only the start of it.
func readFilter(field, typed string) (f *Filter, begun bool) {
	f = &Filter{Field: field}
	switch field {
	case "kind", "is":
		if f.Value = values[field][typed]; f.Value != "" {
			return f, true
		}
		for v := range values[field] {
			begun = begun || strings.HasPrefix(v, typed)
		}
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
