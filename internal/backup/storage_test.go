package backup

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// shelf is the owner's storage, in memory; down, it does not answer.
type shelf struct {
	files map[string]string
	down  bool
}

var errDown = errors.New("no answer")

func (s *shelf) Put(_ context.Context, name, _ string, body io.Reader, _ int64) error {
	if s.down {
		return errDown
	}
	raw, err := io.ReadAll(body)
	s.files[name] = string(raw)
	return err
}

func (s *shelf) Get(_ context.Context, name string) (io.ReadCloser, error) {
	f, ok := s.files[name]
	if s.down || !ok {
		return nil, errDown
	}
	return io.NopCloser(strings.NewReader(f)), nil
}

func (s *shelf) List(context.Context) (map[string]int64, error) {
	if s.down {
		return nil, errDown
	}
	all := map[string]int64{}
	for name, f := range s.files {
		all[name] = int64(len(f))
	}
	return all, nil
}

func (s *shelf) Delete(_ context.Context, name string) error {
	delete(s.files, name)
	return nil
}

func TestOriginalsInTheOwnersStorage(t *testing.T) {
	ctx, data := t.Context(), t.TempDir()
	st := open(t, data)
	away := &shelf{files: map[string]string{}}
	st.KeepOriginalsIn(away)
	id, hash := withBook(t, st, "The harbour")
	here := filepath.Join(data, store.OriginalsFolder, hash)
	send := func(now time.Time) int {
		t.Helper()
		n, err := st.SendOriginals(ctx, now)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	away.down = true
	if _, err := st.SendOriginals(ctx, firstNight); err == nil {
		t.Error("sent to a storage that does not answer")
	}
	away.down = false
	if n := send(firstNight); n != 1 || away.files[hash] != "The harbour" {
		t.Fatalf("sent %d: %v", n, away.files)
	}
	if n := send(firstNight); n != 0 {
		t.Errorf("sent %d again", n)
	}

	// It comes back when it is asked for, whole or not at all.
	if err := os.Remove(here); err != nil {
		t.Fatal(err)
	}
	away.down = true
	if _, err := reads(t, st, hash); !errors.Is(err, store.ErrOriginalAway) {
		t.Errorf("from a storage that does not answer: %v", err)
	}
	away.down = false
	away.files[hash] = "The harboar"
	if _, err := reads(t, st, hash); !errors.Is(err, store.ErrOriginalAway) || !errors.Is(err, store.ErrOriginalDamaged) {
		t.Errorf("a file that changed in the storage: %v", err)
	}
	away.files[hash] = "The harbour"
	if got, err := reads(t, st, hash); got != "The harbour" || err != nil {
		t.Errorf("read %q, %v", got, err)
	}

	// A backup names it and does not hold it, also while the storage does not answer.
	b := &Backups{Store: st, DataDir: data, Keep: 2}
	for i, down := range []bool{false, true} {
		away.down = down
		if down {
			_ = os.Remove(here)
		}
		made, err := b.Make(ctx, firstNight.Add(time.Duration(i)*time.Hour))
		if err != nil || len(made.Missing) != 0 {
			t.Fatalf("backup: %v, %v", made, err)
		}
		if _, err := os.Stat(filepath.Join(data, Folder, store.OriginalsFolder, hash)); err == nil {
			t.Error("the backup holds what is in the storage")
		}
		path, _ := b.Path(made.Name)
		if _, missing, err := Restore(ctx, path, t.TempDir(), firstNight); err != nil || len(missing) != 0 {
			t.Errorf("restored with %v missing, %v", missing, err)
		}
	}
	away.down = false
	// One that is in neither is missing.
	lost := away.files[hash]
	delete(away.files, hash)
	if made, err := b.Make(ctx, firstNight.Add(3*time.Hour)); err != nil || len(made.Missing) != 1 {
		t.Errorf("lost: %v, %v", made, err)
	}
	away.files[hash] = lost

	// Once no article has it, it waits a month for the older backups, also through a restart. What is not ours stays.
	away.files["a note of theirs"] = "x"
	raw(t, data, "DELETE FROM item_files WHERE item_id = ?", id)
	send(firstNight)
	_ = st.Close()
	st = open(t, data)
	st.KeepOriginalsIn(away)
	send(firstNight.Add(29 * 24 * time.Hour))
	if away.files[hash] == "" {
		t.Error("gone before the month")
	}
	send(firstNight.Add(30 * 24 * time.Hour))
	if away.files[hash] != "" || away.files["a note of theirs"] == "" {
		t.Errorf("after the month: %v", away.files)
	}
}

func TestEachServerHasItsPlaceInTheStorage(t *testing.T) {
	data := t.TempDir()
	st := open(t, data)
	one, err := st.OriginalsPlace(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := st.OriginalsPlace(t.Context()); again != one {
		t.Errorf("%q, then %q", one, again)
	}
	if other, _ := open(t, t.TempDir()).OriginalsPlace(t.Context()); other == one {
		t.Error("two servers share a place")
	}
}
