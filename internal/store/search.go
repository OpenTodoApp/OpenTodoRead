package store

import (
	"database/sql/driver"
	"errors"
	"strings"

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
type searched struct{ id, index, author, source string }

var (
	itemSearch = searched{"i.id", "items_fts", hasWords + "(i.author, ?, ?)",
		// A few hundred sources, looked at once for a whole list.
		`i.source_id IN (SELECT n.id FROM sources n LEFT JOIN subscriptions t ON t.source_id = n.id
		 WHERE ` + hasWords + `(coalesce(nullif(t.title, ''), n.title, ''), ?, ?))`}
	memorySearch = searched{"m.id", "memory_fts", hasWords + "(m.author, ?, ?)", hasWords + "(m.source, ?, ?)"}
)

// where is the conditions that every term of q makes, with their arguments.
func (in searched) where(q words.Query) (where []string, args []any) {
	var wanted, unwanted []string
	for _, t := range q {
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
