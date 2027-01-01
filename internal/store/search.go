package store

import (
	"database/sql/driver"
	"errors"
	"strings"
	"time"

	"modernc.org/sqlite"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/document"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// SQL functions made of Go ones: has_words(text, phrase, start) is words.Has, for the names that are in no index;
// folded(text) is words.Fold; on_site(address, site) is words.OnSite; is_video(address) is content.VideoID finding one.
const (
	hasWords = "has_words"
	folded   = "folded"
	onSite   = "on_site"
	siteOf   = "site_of"
	isVideo  = "is_video"
)

func init() {
	sqlite.MustRegisterDeterministicScalarFunction(hasWords, 3, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		text, ok1 := args[0].(string)
		phrase, ok2 := args[1].(string)
		start, ok3 := args[2].(int64)
		if !ok1 || !ok2 || !ok3 {
			return nil, errors.New(hasWords + " takes a text, a phrase and 0 or 1")
		}
		return words.Has(text, phrase, start == 1), nil
	})
	ofTexts(folded, 1, func(s []string) driver.Value { return words.Fold(s[0]) })
	ofTexts(onSite, 2, func(s []string) driver.Value { return words.OnSite(s[0], s[1]) })
	ofTexts(siteOf, 1, func(s []string) driver.Value { return Site(s[0]) })
	ofTexts(isVideo, 1, func(s []string) driver.Value { return content.VideoID(s[0]) != "" })
}

// ofTexts makes a SQL function of n texts.
func ofTexts(name string, n int32, of func([]string) driver.Value) {
	sqlite.MustRegisterDeterministicScalarFunction(name, n, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		texts := make([]string, len(args))
		for i, a := range args {
			s, ok := a.(string)
			if !ok {
				return nil, errors.New(name + " takes texts")
			}
			texts[i] = s
		}
		return of(texts), nil
	})
}

// searched is where a search looks in one kind of thing. author and source are conditions on a phrase and whether it
// may end with the start of a word.
type searched struct {
	id, index, author, source string
	filter                    func(f *words.Filter, now time.Time) (string, []any)
}

var (
	itemSearch = searched{"i.id", "items_fts", hasWords + "(i.author, ?, ?)",
		// A few hundred sources, looked at once for a whole list.
		`i.source_id IN (SELECT n.id FROM sources n LEFT JOIN subscriptions t ON t.source_id = n.id
		 WHERE ` + hasWords + `(coalesce(nullif(t.title, ''), n.title, ''), ?, ?))`, itemFilter}
	memorySearch = searched{"m.id", "memory_fts", hasWords + "(m.author, ?, ?)", hasWords + "(m.source, ?, ?)", memoryFilter}
)

// itemFilter is the condition of a filter on item i of itemJoins. A length nobody knows (lengthOf) is neither short nor
// long.
func itemFilter(f *words.Filter, now time.Time) (string, []any) {
	switch f.Field {
	case "kind":
		return anyOf(f.Values, itemKind)
	case "is":
		return anyOf(f.Values, func(state string) (string, any) {
			switch state {
			case "unread":
				return "(" + unreadNow + ")", now.Unix()
			case "read":
				return "coalesce(st.read_at, 0) > 0", nil
			case "later":
				return isLater, nil
			case "started":
				return "(coalesce(st.read_at, 0) = 0 AND " + wasOpened + ")", nil
			case "new":
				return "NOT " + wasOpened, nil
			}
			return isKept, nil
		})
	case "collection":
		return anyOf(f.Values, func(name string) (string, any) {
			// In it or below it, whatever the capitals.
			return "EXISTS (SELECT 1 FROM json_each(" + collectionsOf("i.id") + ") l WHERE instr(" + folded + "(l.value) || '/', ? || '/') = 1)", name
		})
	case "site":
		return anyOf(f.Values, func(site string) (string, any) { return onSite + "(i.url, ?)", site })
	case "minutes":
		return "iif(" + isAudio + ", (i.enclosure_seconds + 59) / 60, " + readingMinutes(itemContent) + ") BETWEEN max(1, ?) AND ?",
			[]any{f.Min, f.Max}
	case "before":
		return "i.published < ?", []any{f.When(now).Unix()}
	}
	return "i.published >= ?", []any{f.When(now).Unix()}
}

// anyOf is the condition that one of values holds, as is says it, with the argument it takes if any.
func anyOf(values []string, is func(string) (string, any)) (string, []any) {
	var conds []string
	var args []any
	for _, v := range values {
		cond, arg := is(v)
		if conds = append(conds, cond); arg != nil {
			args = append(args, arg)
		}
	}
	return "(" + strings.Join(conds, " OR ") + ")", args
}

// itemKind is the condition that item i is of a kind. A book, a PDF and a video are articles too.
func itemKind(kind string) (string, any) {
	switch kind {
	case "podcast":
		return isAudio, nil
	case "newsletter":
		return "(NOT " + isAudio + " AND " + isMail + ")", nil
	case "book":
		return isFile, document.EPUB
	case "pdf":
		return isFile, document.PDF
	case "video": // LIKE is quick, and leaves few addresses to read
		return "(NOT " + isAudio + " AND i.url LIKE '%youtu%' AND " + isVideo + "(i.url))", nil
	}
	return "(NOT " + isAudio + " AND NOT " + isMail + ")", nil
}

// memoryFilter is the condition of a filter on what is kept, whose day is the one it was kept. What is only of an
// article in the lists, its kind, its state and its collections, nothing kept has.
func memoryFilter(f *words.Filter, now time.Time) (string, []any) {
	switch f.Field {
	case "minutes":
		return readingMinutes("m.content") + " BETWEEN max(1, ?) AND ?", []any{f.Min, f.Max}
	case "before":
		return "m.kept_at < ?", []any{f.When(now).Unix()}
	case "site":
		return anyOf(f.Values, func(site string) (string, any) { return onSite + "(m.url, ?)", site })
	case "after":
		return "m.kept_at >= ?", []any{f.When(now).Unix()}
	}
	return "0", nil
}

// where is the conditions that every term of q makes at now, with their arguments. after, when it is not 0, says that
// only ids above it are asked for: the words are then looked up among those alone.
func (in searched) where(q words.Query, now time.Time, after int64) (where []string, args []any) {
	var wanted, unwanted []string
	for _, t := range q {
		if t.Filter != nil {
			cond, values := in.filter(t.Filter, now)
			if t.Not {
				cond = "NOT (" + cond + ")"
			}
			where, args = append(where, cond), append(args, values...)
			continue
		}
		if t.Field == "author" || t.Field == "source" {
			cond := in.author
			if t.Field == "source" {
				cond = in.source
			}
			if t.Not {
				cond = "NOT " + cond
			}
			start := 0
			if t.Start {
				start = 1
			}
			where, args = append(where, cond), append(args, t.Phrase(), start)
			continue
		}
		// Letters and digits in quotes: nothing a person types is FTS5's syntax.
		m := `"` + t.Phrase() + `"`
		if t.Start {
			m += "*"
		}
		if t.Field == "title" {
			m = "title : " + m
		}
		if t.Not {
			unwanted = append(unwanted, m)
		} else {
			wanted = append(wanted, m)
		}
	}
	match := func(how, text string) {
		cond := in.id + how + "(SELECT rowid FROM " + in.index + " WHERE " + in.index + " MATCH ?"
		args = append(args, text)
		if after != 0 {
			cond, args = cond+" AND rowid > ?", append(args, after)
		}
		where = append(where, cond+")")
	}
	if len(wanted) > 0 {
		match(" IN ", strings.Join(wanted, " AND "))
	}
	if len(unwanted) > 0 {
		match(" NOT IN ", strings.Join(unwanted, " OR "))
	}
	return where, args
}
