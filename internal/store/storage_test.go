package store

import (
	"os"
	"testing"
	"time"
)

func TestMakeRoomKeepsWhatWasOpenedLast(t *testing.T) {
	s := &Store{dir: t.TempDir()}
	there := map[string]int64{}
	var all []*Original
	hash := func(c byte) string {
		h := make([]byte, 64)
		for i := range h {
			h[i] = c
		}
		return string(h)
	}
	if err := os.MkdirAll(s.originals(), 0o700); err != nil {
		t.Fatal(err)
	}
	for i, c := range []byte("abcd") {
		path, err := OriginalPath(s.originals(), hash(c))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, 10), 0o600); err != nil {
			t.Fatal(err)
		}
		used := time.Date(2027, 1, 1+i, 0, 0, 0, 0, time.UTC)
		if err := os.Chtimes(path, used, used); err != nil {
			t.Fatal(err)
		}
		all = append(all, &Original{Hash: hash(c), Size: 10})
		if c != 'a' { // the oldest was not sent yet
			there[hash(c)] = 10
		}
	}
	there[hash('b')] = 9 // and this one arrived short
	if err := s.makeRoom(all, there, 10); err != nil {
		t.Fatal(err)
	}
	for c, stays := range map[byte]bool{'a': true, 'b': true, 'c': false, 'd': true} {
		path, _ := OriginalPath(s.originals(), hash(c))
		if _, err := os.Stat(path); (err == nil) != stays {
			t.Errorf("%c: %v", c, err)
		}
	}
}
