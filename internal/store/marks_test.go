package store

import "testing"

// Between two blocks of a page the words selected may have a space that the stored text has not, or the reverse.
func TestNearest(t *testing.T) {
	const text = "È qui.Dopo la tabella: unodue. È qui. Dopo"
	for _, c := range []struct {
		quote    string
		at, want int
	}{
		{"È qui. Dopo", 0, 0},
		{"È qui. Dopo", 30, 31},
		{"uno due.", 0, 23},
		{"È qui.Dopo la tabella", 9, 0},
		{"mai", 0, -1},
		{" ", 0, -1},
	} {
		if got := nearest(text, c.quote, c.at); got != c.want {
			t.Errorf("%q near %d: %d, not %d", c.quote, c.at, got, c.want)
		}
	}
}
