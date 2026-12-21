package secrets

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFile(t *testing.T) {
	dir := t.TempDir()
	f := Open(dir, "ai")
	if v, err := f.Get("key"); err != nil || v != "" {
		t.Fatalf("a missing file: %q %v", v, err)
	}
	if err := f.Set("key", "sk-secret"); err != nil {
		t.Fatal(err)
	}
	if v, _ := f.Get("key"); v != "sk-secret" {
		t.Fatalf("got %q", v)
	}
	for path, want := range map[string]os.FileMode{filepath.Join(dir, Dir): 0o700, f.Path(): 0o600} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
			t.Fatalf("%s: %v %v", path, info.Mode().Perm(), err)
		}
	}
	keep := "other"
	if err := f.Update(map[string]*string{"key": nil, "embed": &keep}); err != nil {
		t.Fatal(err)
	}
	if err := f.Sweep(func(name string) bool { return name == "key" }); err != nil {
		t.Fatal(err)
	}
	v, _ := f.Load()
	if len(v) != 1 || v.Get("key") != "sk-secret" {
		t.Fatalf("after sweep %v", map[string]string(v))
	}
	if err := f.Delete("key"); err != nil {
		t.Fatal(err)
	}
	if v, _ := f.Get("key"); v != "" {
		t.Fatalf("deleted, still %q", v)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, Dir, ".secrets-*")); len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
}

func TestValuesAreNeverPrinted(t *testing.T) {
	v := Values{"key": "sk-secret", "empty": ""}
	raw, _ := json.Marshal(v)
	for _, s := range []string{string(raw), v.String(), fmt.Sprintf("%v %+v %#v %s", v, v, v, v), v.LogValue().String()} {
		if strings.Contains(s, "sk-secret") {
			t.Fatalf("printed: %s", s)
		}
	}
	if string(raw) != `{"empty":false,"key":true}` {
		t.Fatalf("json %s", raw)
	}
}
