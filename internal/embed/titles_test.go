package embed

import "testing"

func TestTitlesAlike(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"Putin admits Russian missile crossed into Finland", "Putin admits Russian cruise missile entered Finnish airspace", true},
		{"Musetti batte Alcaraz e vola in finale nel Six Kings Slam", "Six Kings Slam, Musetti supera Alcaraz in due set e vola in finale", true},
		{"FTC sues Roblox and its CEO for empty promises", "FTC sues Roblox for failing to protect children", true},
		{"How to get started with the new iPhone you got for Christmas", "Got a new iPhone? How to get free temporary iCloud storage", false},
		{"What to know after the election", "What to do with the rest of the turkey", false},
		{"", "Anything", false},
	} {
		alike, shared := TitleOf(c.a).Alike(TitleOf(c.b))
		if back, n := TitleOf(c.b).Alike(TitleOf(c.a)); back-alike > 0.01 || alike-back > 0.01 || n != shared {
			t.Errorf("%q and %q: %.2f, %d one way and %.2f, %d the other", c.a, c.b, alike, shared, back, n)
		}
		if same := shared >= 3; same != c.same {
			t.Errorf("%q and %q: alike %.2f, %d telling words", c.a, c.b, alike, shared)
		}
	}
}
