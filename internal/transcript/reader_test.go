package transcript

import "testing"

func TestFromReader(t *testing.T) {
	page := `<p><span data-rw-transcript-version="2" data-rw-start="0.18">the tide comes in </span><span data-rw-transcript-version="2" data-rw-start="1.62">twice a day &amp; goes out.</span></p>
<p>Ada: <span data-rw-start="75.9">Why?</span></p>
<script type="text/plain" class="rw-enhanced-youtube-transcript"><p><span data-rw-start="0.18">The tide, again.</span></p></script>`
	got := FromReader(page)
	want := []Line{{At: 0, Text: "the tide comes in"}, {At: 1, Text: "twice a day & goes out. Ada:"}, {At: 75, Text: "Why?"}}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %+v, not %+v", i, got[i], want[i])
		}
	}
	for _, none := range []string{"", "<p>Only words.</p>", `<p><span data-rw-start="soon">No time.</span></p>`, `<p><span data-rw-start="1"> </span></p>`} {
		if got := FromReader(none); got != nil {
			t.Errorf("%q: %+v", none, got)
		}
	}
}
