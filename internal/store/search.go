package store

import (
	"database/sql/driver"
	"errors"
	"strings"
	"time"

	"modernc.org/sqlite"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// hasWords is the SQL function has_words(text, phrase, start): words.Has, for the names that are in no index.
const hasWords = "has_words"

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
		switch f.Value {
		case "podcast":
			return isAudio, nil
		case "newsletter":
			return "(NOT " + isAudio + " AND " + isMail + ")", nil
		}
		return "(NOT " + isAudio + " AND NOT " + isMail + ")", nil
	case "is":
		switch f.Value {
		case "unread":
			return "(" + unreadNow + ")", []any{now.Unix()}
		case "read":
			return "coalesce(st.read_at, 0) > 0", nil
		case "later":
			return isLater, nil
		}
		return isKept, nil
	case "minutes":
		return "iif(" + isAudio + ", (i.enclosure_seconds + 59) / 60, length(" + itemContent + ") / 7 / 230) BETWEEN max(1, ?) AND ?",
			[]any{f.Min, f.Max}
	case "before":
		return "i.published < ?", []any{f.When(now).Unix()}
	}
	return "i.published >= ?", []any{f.When(now).Unix()}
}

// memoryFilter is the condition of a filter on what is kept, whose day is the one it was kept. What is only of an
// article in the lists, its kind and its state, nothing kept has.
func memoryFilter(f *words.Filter, now time.Time) (string, []any) {
	switch f.Field {
	case "minutes":
		return "length(m.content) / 7 / 230 BETWEEN max(1, ?) AND ?", []any{f.Min, f.Max}
	case "before":
		return "m.kept_at < ?", []any{f.When(now).Unix()}
	case "after":
		return "m.kept_at >= ?", []any{f.When(now).Unix()}
	}
	return "0", nil
}

// where is the conditions that every term of q makes at now, with their arguments.
func (in searched) where(q words.Query, now time.Time) (where []string, args []any) {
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
	match := "(SELECT rowid FROM " + in.index + " WHERE " + in.index + " MATCH ?)"
	if len(wanted) > 0 {
		where, args = append(where, in.id+" IN "+match), append(args, strings.Join(wanted, " AND "))
	}
	if len(unwanted) > 0 {
		where, args = append(where, in.id+" NOT IN "+match), append(args, strings.Join(unwanted, " OR "))
	}
	return where, args
}
