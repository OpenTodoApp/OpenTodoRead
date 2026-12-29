package server

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"testing"
)

// The app offers the languages the server knows.
func TestLanguagesOfTheApp(t *testing.T) {
	src, err := os.ReadFile("../../web/src/reader/languages.ts")
	if err != nil {
		t.Fatal(err)
	}
	var there []string
	for _, m := range regexp.MustCompile(`(?m)^  '?([a-z]{2}(?:-[A-Z]{2})?)'?: '`).FindAllSubmatch(src, -1) {
		there = append(there, string(m[1]))
	}
	slices.Sort(there)
	if here := slices.Sorted(maps.Keys(languages)); !slices.Equal(there, here) {
		t.Errorf("the app has %v, the server %v", there, here)
	}
}
