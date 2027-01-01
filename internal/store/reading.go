package store

import (
	"database/sql/driver"
	"strconv"
	"strings"
	"unicode/utf8"

	"modernc.org/sqlite"
)

// How long a text takes to read is counted from what a person reads: a page full of links has more address than words.

const (
	readingSizeFunc = "reading_size"
	// perMinute is how many characters of a text are read in a minute: 230 words of six, with the space after each.
	perMinute = 230 * 6
	// wide is how many letters a character of Chinese, Japanese or Korean takes the time of: some 500 a minute are read.
	wide = 3
)

func init() {
	sqlite.MustRegisterDeterministicScalarFunction(readingSizeFunc, 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		html, _ := args[0].(string)
		return int64(ReadingSize(html)), nil
	})
}

// readingSize is the SQL of ReadingSize of a column.
func readingSize(column string) string { return readingSizeFunc + "(" + column + ")" }

// readingMinutes is the SQL of ReadingMinutes of a column.
func readingMinutes(column string) string {
	return readingSize(column) + " / " + strconv.Itoa(perMinute)
}

// ReadingMinutes is the time a text of that ReadingSize takes; 0 is less than a minute.
func ReadingMinutes(size int) int { return size / perMinute }

// ReadingSize is how many characters a person reads in safe HTML: not its tags, nor the spaces that do not show. A
// formula counts for its signs.
func ReadingSize(html string) int {
	n, space := 0, true
	for i := 0; i < len(html); {
		c := html[i]
		switch {
		case c == '<':
			end := strings.IndexByte(html[i:], '>')
			if end < 0 {
				return n
			}
			i += end + 1
			continue
		case c == '&': // an entity is one character
			if end := strings.IndexByte(html[i:min(len(html), i+10)], ';'); end > 0 {
				i += end
			}
		case c == ' ' || c == '\n' || c == '\t' || c == '\r':
			if !space {
				n++
			}
			space = true
			i++
			continue
		case c >= utf8.RuneSelf:
			r, size := utf8.DecodeRuneInString(html[i:])
			if r >= 0x2E80 && r <= 0xD7FF || r >= 0xF900 && r <= 0xFAFF || r >= 0x20000 && r <= 0x3FFFF {
				n += wide - 1
			}
			i += size - 1
		}
		space = false
		n++
		i++
	}
	return n
}
