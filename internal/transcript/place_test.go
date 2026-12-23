package transcript

import "testing"

func TestPlaces(t *testing.T) {
	page := "<p>The notes.</p>\n" + HTML([]Line{{At: 0, Text: "One."}, {At: 60, Speaker: "Ada", Text: "Two & a half."}, {At: 90, Text: "Three."}})
	// "The notes.\nOne.\nAda: Two & a half.\nThree."
	for _, c := range []struct{ second, place int }{{0, 11}, {59, 11}, {60, 16}, {89, 16}, {500, 35}} {
		if got := PlaceAt(page, c.second); got != c.place {
			t.Errorf("place at %d s: %d, not %d", c.second, got, c.place)
		}
	}
	for _, c := range []struct {
		place, second int
		over          bool
	}{{0, 0, false}, {5, 0, false}, {11, 0, false}, {15, 60, false}, {16, 60, false}, {30, 60, false}, {35, 90, false}, {41, 0, true}, {900, 0, true}} {
		if second, over := SecondAt(page, c.place); second != c.second || over != c.over {
			t.Errorf("second at %d: %d %v", c.place, second, over)
		}
	}
	if !Timed(page) || Timed("<p>The notes.</p>"+HTML([]Line{{At: -1, Text: "One."}})) {
		t.Error("which has times")
	}
}
