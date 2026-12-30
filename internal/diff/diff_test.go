package diff

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestWords(t *testing.T) {
	for _, c := range []struct{ old, now, want string }{
		{"Ten people were hurt.", "Twelve people were hurt.", "[-Ten-]{+Twelve+} people were hurt."},
		{"It opens in June.", "It opens in late June.", "It opens in {+late +}June."},
		{"The cat sat on the mat.", "The dog sat on the rug.", "The [-cat-]{+dog+} sat on the [-mat-]{+rug+}."},
		{"by the old king", "for the new queen", "[-by the old king-]{+for the new queen+}"},
		{"会議は月曜日です", "会議は火曜日です", "会議は[-月-]{+火+}曜日です"},
		{"L’app è pronta", "L’app è pronta", "L’app è pronta"},
		{"", "New", "{+New+}"},
	} {
		if got := Marked(Words(c.old, c.now)); got != c.want {
			t.Errorf("%q to %q: %q, not %q", c.old, c.now, got, c.want)
		}
	}
}

func TestBetween(t *testing.T) {
	old := "Same one.\nSame two.\nThe minister said ten people were hurt in the fire.\nThis goes away for good.\nSame three."
	now := "Same one.\nSame two.\nA note was put here by the editors.\nThe minister said twelve people were hurt in the fire.\nSame three.\nAdded at the end."
	var got []string
	for _, p := range Between(old, now) {
		got = append(got, fmt.Sprint(p.Same, " ", Marked(p.Parts)))
	}
	want := "2 {+A note was put here by the editors.+}|0 The minister said [-ten-]{+twelve+} people were hurt in the fire.|0 [-This goes away for good.-]|1 {+Added at the end.+}"
	if strings.Join(got, "|") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, "|"), want)
	}
	if d := Between(old, old); len(d) != 0 {
		t.Fatalf("a text differs from itself: %v", d)
	}
}

func TestSame(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"One.\nTwo.", "One.  \n\nTwo.", true},
		{"One.\nTwo.", "One. Two.", true},
		{"An article.\nPoints: 12\n# Comments: 4", "An article.\nPoints: 340\n# Comments: 51", true}, // only a count
		{"The fire hurt 12 people in the town.", "The fire hurt 15 people in the town.", false},
		{"One.", "One!", false},
	} {
		if Same(c.a, c.b) != c.want {
			t.Errorf("Same(%q, %q) is not %v", c.a, c.b, c.want)
		}
	}
}

// Whatever a source sends, a comparison ends soon.
func TestLongTexts(t *testing.T) {
	var a, b strings.Builder
	for i := range 20000 {
		fmt.Fprintf(&a, "old %d\n", i%7)
		fmt.Fprintf(&b, "new %d x\n", i%11)
	}
	start := time.Now()
	Between(a.String(), b.String())
	Between(strings.Repeat("a b ", 50000), strings.Repeat("b c a ", 40000))
	Between(strings.Repeat("a", 400000), strings.Repeat("a", 399999)+"b") // one word
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("took %s", took)
	}
}
