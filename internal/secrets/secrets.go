// Package secrets keeps keys and tokens out of the database: in JSON files under <data>/secrets/, made 0600 in a 0700
// folder, as OpenTodo does (internal/settings/secrets.go there). A copy of the database, a dump of a table or an export
// then holds no key. Values never reach a log or a JSON answer: Values prints and encodes only which are set.
package secrets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// Dir is the folder under the data folder that holds the files.
const Dir = "secrets"

// Values are named secrets. Read one with Get.
type Values map[string]string

// Get is one value, "" when unset.
func (v Values) Get(name string) string { return v[name] }

// MarshalJSON says which values are set, never what they are.
func (v Values) MarshalJSON() ([]byte, error) {
	set := make(map[string]bool, len(v))
	for k, val := range v {
		set[k] = val != ""
	}
	return json.Marshal(set)
}

// String names the values that are set, never what they are.
func (v Values) String() string {
	names := make([]string, 0, len(v))
	for k, val := range v {
		if val != "" {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	return fmt.Sprintf("secrets%v(redacted)", names)
}

// GoString keeps %#v redacted too.
func (v Values) GoString() string { return v.String() }

// LogValue keeps values out of structured logs.
func (v Values) LogValue() slog.Value { return slog.StringValue(v.String()) }

// File is one file of secrets, <data>/secrets/<name>.json. Reads and writes are serialised; a write replaces the file
// at once, so a crash leaves the old file or the new one.
type File struct {
	path string
	mu   sync.Mutex
}

// Open is the file <dataDir>/secrets/<name>.json; it is made on the first write.
func Open(dataDir, name string) *File {
	return &File{path: filepath.Join(dataDir, Dir, name+".json")}
}

// Path is where the file is.
func (f *File) Path() string { return f.path }

// Load reads every value; a missing file has none.
func (f *File) Load() (Values, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.load()
}

// Get reads one value, "" when unset.
func (f *File) Get(name string) (string, error) {
	v, err := f.Load()
	return v.Get(name), err
}

// Update changes values at once: nil keeps a value, "" removes it, anything else replaces it.
func (f *File) Update(changes map[string]*string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, err := f.load()
	if err != nil {
		return err
	}
	changed := false
	for k, v := range changes {
		switch {
		case v == nil:
			continue
		case *v == "":
			if _, ok := cur[k]; !ok {
				continue
			}
			delete(cur, k)
		default:
			if cur[k] == *v {
				continue
			}
			cur[k] = *v
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return f.write(cur)
}

// Set stores one value; "" removes it.
func (f *File) Set(name, value string) error { return f.Update(map[string]*string{name: &value}) }

// Delete removes one value.
func (f *File) Delete(name string) error { return f.Set(name, "") }

// Sweep removes every value keep refuses, such as the token of a link that no longer exists.
func (f *File) Sweep(keep func(name string) bool) error {
	v, err := f.Load()
	if err != nil {
		return err
	}
	empty := ""
	drop := map[string]*string{}
	for k := range v {
		if !keep(k) {
			drop[k] = &empty
		}
	}
	return f.Update(drop)
}

func (f *File) load() (Values, error) {
	raw, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return Values{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", f.path, err)
	}
	v := Values{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("read %s: %w", f.path, err)
	}
	return v, nil
}

func (f *File) write(v Values) error {
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// A folder made by an earlier version or by hand is closed too. 0700, not 0600: a folder needs its x bit.
	if err := os.Chmod(dir, 0o700); err != nil { // #nosec G302 -- a folder, not a file
		return err
	}
	raw, err := json.Marshal(map[string]string(v))
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".secrets-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	err = errors.Join(tmp.Chmod(0o600), write(tmp, raw), tmp.Sync(), tmp.Close())
	if err != nil {
		return fmt.Errorf("write %s: %w", f.path, err)
	}
	return os.Rename(tmp.Name(), f.path)
}

func write(f *os.File, raw []byte) error {
	_, err := f.Write(raw)
	return err
}
