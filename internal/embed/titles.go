package embed

import (
	"math"
	"strings"
	"unicode"
)

// telling is how much a word must weigh to say what a title is about: above "says", "after" and "world" are names,
// numbers and most nouns.
const telling = 220

// Title is a title ready to be compared: the weight of each of its words.
type Title map[string]float32

// Alike compares two titles word by word: alike is 0 when they share none and 1 when they have the same ones,
// each counted by its weight, and shared how many of the telling ones they have in common. Two articles with close
// vectors can be on one subject; when their titles share the names too, they are on the same news.
//
// A word weighs as much as its vector in the built-in model, whatever embedder is in use: the model learnt to give
// little to those found everywhere, in each of its languages, so no list of them is needed.
func (mine Title) Alike(theirs Title) (alike float32, shared int) {
	var both, all float32
	for w, weight := range mine {
		all += weight
		if other, ok := theirs[w]; ok {
			both += weight + other
			if max(weight, other) >= telling {
				shared++
			}
		}
	}
	for _, weight := range theirs {
		all += weight
	}
	if all == 0 {
		return 0, 0
	}
	return min(1, both/all), shared
}

// stemOf is how many letters of a word are compared, so that "strikes" is "strike" and "charged" is "charges".
const stemOf = 5

// TitleOf reads the words of a title.
func TitleOf(title string) Title {
	out := Title{}
	m, err := loadModel()
	if err != nil {
		return out
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		stem := w
		if r := []rune(w); len(r) > stemOf {
			stem = string(r[:stemOf])
		}
		out[stem] = max(out[stem], m.weight(w))
	}
	return out
}

// weight is the length of the vectors of a word's pieces, together.
func (m *staticModel) weight(word string) float32 {
	var sum float64
	m.eachPiece(word, func(id int32) {
		var squares float64
		for _, w := range m.weights[int(id)*m.dims : int(id+1)*m.dims] {
			squares += float64(w) * float64(w)
		}
		sum += math.Sqrt(squares) * float64(m.scale[id])
	})
	return float32(sum)
}
