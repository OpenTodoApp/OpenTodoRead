package transcript

import (
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
)

// timed is a paragraph with its time, as HTML writes it.
var timed = regexp.MustCompile(`<p data-at="(\d+)"`)

// Timed says whether the text of an episode has times: then where one reads and where one listens are the same place.
func Timed(safe string) bool { return timed.MatchString(safe) }

// PlaceAt is where the paragraph being said at a second starts, in characters of the plain text; 0 before the first.
func PlaceAt(safe string, second int) int {
	start := 0
	for _, m := range timed.FindAllStringSubmatchIndex(safe, -1) {
		if at, _ := strconv.Atoi(safe[m[2]:m[3]]); at > second {
			break
		}
		start = m[0]
	}
	return before(safe[:start])
}

// SecondAt is the second at which the paragraph with a character of the plain text is said; 0 in the notes before it.
// Past the last character the episode is over.
func SecondAt(safe string, place int) (second int, over bool) {
	if place > 0 && place >= before(safe)-1 {
		return 0, true
	}
	all := timed.FindAllStringSubmatchIndex(safe, -1)
	from, to := 0, len(all) // the last that starts by place: the text is counted a few times, not once a paragraph
	for from < to {
		if mid := (from + to) / 2; before(safe[:all[mid][0]]) <= place+1 { // the space before a paragraph is the paragraph's
			from = mid + 1
		} else {
			to = mid
		}
	}
	if from == 0 {
		return 0, false
	}
	second, _ = strconv.Atoi(safe[all[from-1][2]:all[from-1][3]])
	return second, false
}

// before is how many characters of plain text a piece of a page has, with the line it ends.
func before(safe string) int {
	n := utf8.RuneCountInString(content.Text(safe, content.MaxText))
	if n > 0 {
		n++
	}
	return n
}
