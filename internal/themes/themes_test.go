package themes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The documents OpenTodo's app and server, and Read's app (web/src/theme/theme.test.ts), read too: the same answer for each.
func TestSharedExamples(t *testing.T) {
	raw, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]string
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	if len(expected) < 20 {
		t.Fatalf("only %d examples", len(expected))
	}
	for file, want := range expected {
		doc, err := os.ReadFile(filepath.Join("testdata", file))
		if err != nil {
			t.Fatal(err)
		}
		got := "ok"
		if err := Validate(doc); err != nil {
			got = Code(err)
		}
		if got != want {
			t.Errorf("%s: %s, not %s", file, got, want)
		}
	}
}

// The list the server knows is what the app has.
func TestBuiltinMatchesTheApp(t *testing.T) {
	files, _ := filepath.Glob("../../web/src/theme/builtin/*.json")
	if len(files) != len(Builtin) {
		t.Fatalf("the app has %d themes, the server knows %d", len(files), len(Builtin))
	}
	for _, b := range Builtin {
		doc, err := os.ReadFile("../../web/src/theme/builtin/" + b.ID + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var d Theme
		if err := json.Unmarshal(doc, &d); err != nil || d.ID != b.ID || d.Kind != b.Kind {
			t.Errorf("%s: %+v, %v", b.ID, d, err)
		}
		if err := Validate(doc); err != nil {
			t.Errorf("%s: %v", b.ID, err)
		}
	}
}
