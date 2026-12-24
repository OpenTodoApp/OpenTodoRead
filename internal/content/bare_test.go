package content

import "testing"

func TestBare(t *testing.T) {
	for in, want := range map[string]string{
		"Article URL: https://a.example/x\nComments URL: https://news.ycombinator.com/item?id=1\nPoints: 5\n# Comments: 0": "",
		"I made this.\nComments URL: https://news.ycombinator.com/item?id=1\nPoints: 12\n# Comments: 3":                    "I made this.",
		"Article URL: https://a.example/x Comments U":                                                                      "Comments U",
		"The team scored. Points: 3": "The team scored. Points: 3",
	} {
		if got := Bare(in); got != want {
			t.Errorf("Bare(%q) = %q, want %q", in, got, want)
		}
	}
}
