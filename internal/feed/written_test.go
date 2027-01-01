package feed

import (
	"slices"
	"testing"
)

func TestAddresses(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want []string
	}{
		"a message": {"Look at https://quay.test/blog, (https://tern.test/a) and [gulls](https://gull.test/x_(y)). Not node.js nor ada@quay.test!",
			[]string{"https://quay.test/blog", "https://tern.test/a", "https://gull.test/x_(y)"}},
		"a list":          {"- quay.test\n2. tern.test/blog\n\n* @ada@quay.test\nr/birds\n@gull.bsky.social\nfeed://quay.test/a\nquay.test\n", []string{"quay.test", "tern.test/blog", "@ada@quay.test", "r/birds", "@gull.bsky.social", "feed://quay.test/a"}},
		"in one line":     {"quay.test, tern.test gull.test;owl.test", []string{"quay.test", "tern.test", "gull.test", "owl.test"}},
		"bookmarks":       {`<!DOCTYPE NETSCAPE-Bookmark-file-1><DL><DT><A HREF="https://quay.test/?a=1&amp;b=2" ADD_DATE="1">Quay</A><DT><A HREF="javascript:x">x</A><DT><A HREF="https://tern.test/">T</A></DL>`, []string{"https://quay.test/?a=1&b=2", "https://tern.test/"}},
		"a subject":       {"astronomy for beginners", nil},
		"nothing":         {"", nil},
		"a table of them": {"Quay,https://quay.test/feed,Birds\nTern,https://tern.test/feed,Birds", []string{"https://quay.test/feed", "https://tern.test/feed"}},
	} {
		if got := Addresses([]byte(c.text)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
}
