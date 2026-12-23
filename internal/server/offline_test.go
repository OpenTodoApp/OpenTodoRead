package server

import (
	"fmt"
	"slices"
	"testing"
)

// What a device keeps: what is put off, the sources wanted whole and the memory, with versions that follow the text
// (OpenSpec: shell, "Reading offline").
func TestOffline(t *testing.T) {
	s, b, f, ids, src := cutReader(t)
	(&browser{t: t, s: s}).must(401, "GET", "/api/v1/offline", nil)
	list := func(name string) (all []string, versions map[string]string) {
		t.Helper()
		versions = map[string]string{}
		for _, c := range b.must(200, "GET", "/api/v1/offline", nil)[name].([]any) {
			c := c.(map[string]any)
			id := fmt.Sprint(c["id"])
			all, versions[id] = append(all, id), c["version"].(string)
		}
		return all, versions
	}
	if a, _ := list("articles"); len(a) != 0 {
		t.Fatalf("nothing was chosen, yet %v", a)
	}

	// Put off: on the device, and read whole from its page without being opened.
	b.must(204, "PATCH", "/api/v1/items/"+ids["cut"], map[string]any{"later": "someday"})
	a, before := list("articles")
	if !slices.Equal(a, []string{ids["cut"]}) {
		t.Fatalf("put off: %v", a)
	}
	if n, err := s.pagesPass(t.Context(), 0); err != nil || n != 1 || f.times("/cut") != 1 {
		t.Fatalf("%d pages read, %v", n, err)
	}
	if _, after := list("articles"); after[ids["cut"]] == before[ids["cut"]] {
		t.Fatal("the text changed and the version did not")
	}

	// A source wanted whole: its unread articles, after what is put off; read ones leave.
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "pages": "always"})
	a, _ = list("articles")
	if len(a) != len(ids) || a[0] != ids["cut"] {
		t.Fatalf("a source wanted whole: %v", a)
	}
	if got := b.must(200, "GET", "/api/v1/offline", nil)["sources"].([]any); len(got) != 1 || got[0] != src {
		t.Fatalf("sources %v", got)
	}
	b.must(204, "PATCH", "/api/v1/items/"+ids["whole"], map[string]any{"read": true})
	b.must(204, "PATCH", "/api/v1/items/"+ids["cut"], map[string]any{"read": true})
	if a, _ = list("articles"); len(a) != len(ids)-2 || slices.Contains(a, ids["cut"]) {
		t.Fatalf("after reading two: %v", a)
	}

	// Kept: a note changes the copy.
	kept := fmt.Sprint(b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": atoi(t, ids["whole"])})["kept"].(map[string]any)["id"])
	k, before := list("kept")
	if !slices.Equal(k, []string{kept}) {
		t.Fatalf("kept %v", k)
	}
	b.must(204, "PATCH", "/api/v1/memory/"+kept, map[string]any{"note": "for the talk"})
	if _, after := list("kept"); after[kept] == before[kept] {
		t.Fatal("the note changed and the version did not")
	}
}
