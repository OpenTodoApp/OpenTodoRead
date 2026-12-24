package main

import (
	"archive/zip"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// intoState is the file that remembers, in the folder of otr export -into, what was written there: the next run asks only
// for what changed since, and a file changed by hand is known by its sum.
const intoState = ".opentodo-read.json"

type intoFile struct {
	Path string `json:"path"`
	Sum  string `json:"sum"`
}

type intoFolder struct {
	Server string              `json:"server"`
	Cursor int64               `json:"cursor"`
	Files  map[string]intoFile `json:"files"` // by the id in the name: "12" of the memory, "r3" of the routes
}

// intoName finds the id at the end of an exported file's name.
var intoName = regexp.MustCompile(`\((\d+)\)\.md$`)

// exportInto writes the memory in a folder as Markdown files and, from the second time on, only what changed. What the person
// changed there by hand is never written over nor removed: it is named instead.
func exportInto(ctx context.Context, c *client, dir string, out io.Writer) error {
	if err := os.MkdirAll(dir, 0o700); err != nil { // #nosec G703 -- the person names the folder on their own command line
		return err
	}
	root, err := os.OpenRoot(dir) // no name in the export can leave the folder
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	st := intoFolder{Server: strings.TrimRight(c.URL, "/")}
	if raw, err := root.ReadFile(intoState); err == nil {
		var old intoFolder
		if err := json.Unmarshal(raw, &old); err != nil {
			return fmt.Errorf("%s: %w", filepath.Join(dir, intoState), err)
		}
		if old.Server != st.Server {
			return fmt.Errorf("%s holds the memory of %s: choose another folder", dir, old.Server)
		}
		st = old
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if st.Files == nil {
		st.Files = map[string]intoFile{}
	}

	tmp, err := os.MkdirTemp("", "otr")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	file := filepath.Join(tmp, "memory.zip")
	if _, err := c.download(ctx, "/api/v1/memory/export?format=markdown&since="+strconv.FormatInt(st.Cursor, 10), file); err != nil {
		return err
	}
	z, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer func() { _ = z.Close() }()

	var changes struct {
		Cursor int64
		Gone   []int64
	}
	var written, removed int
	var mine []string
	routes := map[string]bool{}
	for _, f := range z.File {
		body, err := readZipped(f)
		if err != nil {
			return err
		}
		if f.Name == "changes.json" {
			if err := json.Unmarshal(body, &changes); err != nil {
				return err
			}
			continue
		}
		m := intoName.FindStringSubmatch(f.Name)
		if m == nil {
			continue
		}
		id := m[1]
		if strings.HasPrefix(f.Name, "routes/") {
			id = "r" + id
			routes[id] = true
		}
		old, sum := st.Files[id], sumOf(body)
		if old.Path == f.Name && old.Sum == sum {
			continue
		}
		if old.Path != "" && !untouched(root, old) {
			mine = append(mine, old.Path)
			continue
		}
		if old.Path != f.Name {
			if _, err := root.Lstat(f.Name); err == nil && !strings.EqualFold(old.Path, f.Name) { // a file of the person's own
				mine = append(mine, f.Name)
				continue
			}
			if old.Path != "" {
				if err := root.Remove(old.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
		}
		if err := root.MkdirAll(path.Dir(f.Name), 0o700); err != nil {
			return err
		}
		if err := root.WriteFile(f.Name, body, 0o600); err != nil {
			return err
		}
		st.Files[id] = intoFile{f.Name, sum}
		written++
	}
	if changes.Cursor == 0 {
		return errors.New("this server cannot say what changed: update it")
	}
	gone := map[string]bool{}
	for _, id := range changes.Gone {
		gone[strconv.FormatInt(id, 10)] = true
	}
	for id, f := range st.Files {
		if !gone[id] && (!strings.HasPrefix(id, "r") || routes[id]) {
			continue
		}
		if !untouched(root, f) {
			mine = append(mine, f.Path)
		} else if err := root.Remove(f.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		} else {
			removed++
		}
		delete(st.Files, id)
	}
	st.Cursor = changes.Cursor
	raw, err := json.MarshalIndent(st, "", " ")
	if err != nil {
		return err
	}
	if err := root.WriteFile(intoState, raw, 0o600); err != nil {
		return err
	}
	fmt.Fprintf(out, "%d written, %d removed in %s\n", written, removed, dir)
	for _, p := range mine {
		fmt.Fprintf(out, "left as you changed it: %s\n", p)
	}
	return nil
}

func readZipped(f *zip.File) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	return io.ReadAll(r)
}

func sumOf(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// untouched says whether a file is as it was written, or is not there.
func untouched(root *os.Root, f intoFile) bool {
	body, err := root.ReadFile(f.Path)
	return errors.Is(err, fs.ErrNotExist) || err == nil && sumOf(body) == f.Sum
}

// sharePage is otr share -kept: the page of the highlights and notes of something kept.
func sharePage(ctx context.Context, c *client, id int64, renew, stop, asJSON bool, out io.Writer) error {
	at := fmt.Sprintf("/api/v1/memory/%d/page", id)
	if stop {
		if err := c.call(ctx, "DELETE", at, nil, nil); err != nil {
			return err
		}
		if !asJSON {
			fmt.Fprintln(out, "Its page has ended.")
		}
		return nil
	}
	var r struct {
		Page struct{ URL, Since string } `json:"page"`
	}
	if err := c.call(ctx, "PUT", at, map[string]bool{"renew": renew}, &r); err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(map[string]any{"page": map[string]string{"url": r.Page.URL, "since": r.Page.Since}})
	}
	fmt.Fprintf(out, "%s\n", cmp.Or(r.Page.URL, "not shared"))
	return nil
}
