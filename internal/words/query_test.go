package words

import (
	"fmt"
	"testing"
)

func TestParse(t *testing.T) {
	for typed, want := range map[string]string{
		"":                             "",
		"  - : \" ":                    "",
		"Perché sql":                   "perche sql*",
		"local-first c++":              "local first c*",
		`27" monitor`:                  "27 monitor*",
		"apple -recipe":                "apple* -[recipe]",
		"SQLite - vec":                 "sqlite vec*",
		"-node.js":                     "-[node js]",
		`"Open Source"`:                "[open source]",
		`"open sou`:                    "[open sou*]",
		"“open source” -«press note»":  "[open source] -[press note]",
		"title:go author: \"Ada L\"":   "title[go*] author[ada l]",
		"-Fonte:verge TITOLO:apple":    "-source[verge] title[apple*]",
		"source:ars-technica":          "source[ars technica*]",
		"https://example.com why:this": "https example com why this*",
		"title:":                       "",
		"apple -title:":                "apple*",
	} {
		got := ""
		for _, x := range Parse(typed) {
			p := x.Phrase()
			if x.Start {
				p += "*"
			}
			if !x.Plain {
				p = x.Field + "[" + p + "]"
			}
			if x.Not {
				p = "-" + p
			}
			if got != "" {
				got += " "
			}
			got += p
		}
		if got != want {
			t.Errorf("Parse(%q) = %q, want %q", typed, got, want)
		}
	}
	if Parse(`-a -"b c"`).Asks() || !Parse("-a source:b").Asks() {
		t.Error("Asks")
	}
	if plain, exact := Parse(`old cars -"new" title:sale`).Split(); plain != "old cars" || len(exact) != 2 {
		t.Errorf("Split: %q %v", plain, exact)
	}
}

func TestHasAndWritten(t *testing.T) {
	for _, c := range []struct {
		text, phrase string
		start, want  bool
	}{
		{"The Verge", "verge", false, true}, {"The Verge", "ver", false, false}, {"The Verge", "ver", true, true},
		{"J.-P. Café", "p cafe", false, true}, {"The Verge", "erge", true, false}, {"", "a", true, false},
	} {
		if got := Has(c.text, c.phrase, c.start); got != c.want {
			t.Errorf("Has(%v) = %v", c, got)
		}
	}
	for _, c := range []struct {
		text, phrase string
		want         bool
	}{
		{"Learning C++ today", "c++", true}, {"Vitamin C today", "C++", false}, {"She said ai", "ai", true}, {"She said", "ai", false},
		{"Said, then AI.", "ai", true}, {"open\n source", "Open Source", true}, {"open-source", "open source", false},
		{"L’intelligenza", "l'intelligenza", true}, {`the "foo" bar`, `"foo"`, true}, {"the foo bar", `"foo"`, false}, {"x", " ", false},
	} {
		if got := Written(c.text, c.phrase); got != c.want {
			t.Errorf("Written(%q, %q) = %v", c.text, c.phrase, got)
		}
	}
}

func ExampleFold() {
	fmt.Println(Fold("PERCHÉ"), Fold("SQLite"))
	// Output: perche sqlite
}
