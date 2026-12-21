package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// imageCache keeps the images the image route fetched, on disk in the data folder, so that opening an article again
// does not ask its site again (finding L6 of docs/review/2026-12-21-architecture-review.md). It holds at most max
// bytes: past that, the images used least recently go.
type imageCache struct {
	dir string
	max int64

	mu   sync.Mutex
	size int64 // -1 until the folder is counted
}

// imageCacheMax is how much room the images take at most.
const imageCacheMax = 256 << 20

func newImageCache(dataDir string, max int64) *imageCache {
	return &imageCache{dir: filepath.Join(dataDir, "cache", "images"), max: max, size: -1}
}

func (c *imageCache) path(address string) string {
	sum := sha256.Sum256([]byte(address))
	return filepath.Join(c.dir, hex.EncodeToString(sum[:]))
}

// get returns the content type and the bytes of the image at address, if they are kept.
func (c *imageCache) get(address string) (string, []byte, bool) {
	if c == nil {
		return "", nil, false
	}
	p := c.path(address)
	raw, err := os.ReadFile(p) // #nosec G304 -- a hash of the address, in the cache's own folder
	if err != nil {
		return "", nil, false
	}
	ct, body, ok := bytes.Cut(raw, []byte("\n"))
	if !ok {
		return "", nil, false
	}
	now := time.Now()
	_ = os.Chtimes(p, now, now) // used: it goes last
	return string(ct), body, true
}

// put keeps an image, then makes room if the cache is over its size.
func (c *imageCache) put(address, contentType string, body []byte) error {
	if c == nil {
		return nil
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return err
	}
	p := c.path(address)
	tmp, err := os.CreateTemp(c.dir, ".new-")
	if err != nil {
		return err
	}
	_, err = tmp.Write(append([]byte(contentType+"\n"), body...))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), p)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.size < 0 {
		c.size = c.measure()
	} else {
		c.size += int64(len(contentType) + 1 + len(body))
	}
	if c.size > c.max {
		c.size = c.trim(c.max * 9 / 10)
	}
	return nil
}

type cachedFile struct {
	path string
	size int64
	used time.Time
}

func (c *imageCache) files() []cachedFile {
	var all []cachedFile
	_ = filepath.WalkDir(c.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			all = append(all, cachedFile{p, info.Size(), info.ModTime()})
		}
		return nil
	})
	return all
}

func (c *imageCache) measure() int64 {
	var n int64
	for _, f := range c.files() {
		n += f.size
	}
	return n
}

// trim removes the images used least recently until the cache holds at most keep bytes, and returns its size.
func (c *imageCache) trim(keep int64) int64 {
	all := c.files()
	slices.SortFunc(all, func(a, b cachedFile) int { return b.used.Compare(a.used) }) // newest first
	var n int64
	for _, f := range all {
		if n+f.size <= keep {
			n += f.size
			continue
		}
		if err := os.Remove(f.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			n += f.size
		}
	}
	return n
}
