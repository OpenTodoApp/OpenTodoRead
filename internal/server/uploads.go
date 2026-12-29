package server

import (
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A large file to bring in is sent in parts, as what is in front of the server may refuse it whole (OpenSpec: memory,
// "Bringing in a large file"). What was sent is on the disk without a name until it is brought in, or for uploadLasts.
const (
	maxPart     = 16 << 20
	uploadLasts = time.Hour // since it was last used
	uploadsMost = 3

	partsPath = "/api/v1/memory/import/parts"
)

var (
	errUploadGone = &failure{http.StatusNotFound, "upload_gone", "What was sent is not here any more. Send the file again."}
	errUploadAt   = &failure{http.StatusConflict, "upload_at", "This part does not follow what was sent before."}
)

type upload struct {
	file *os.File
	size int64
	used time.Time
	busy bool // it is being read
}

func (u *upload) drop() { _, _ = u.file.Close(), os.Remove(u.file.Name()) } // where a file in use keeps its name, it has it still

type uploads struct {
	mu  sync.Mutex
	all map[string]*upload
}

// sweep drops what was left.
func (u *uploads) sweep(now time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for id, f := range u.all {
		if !f.busy && now.Sub(f.used) >= uploadLasts {
			f.drop()
			delete(u.all, id)
		}
	}
}

// start makes a file, in place of the one unused for longest when there are too many.
func (u *uploads) start(dir string, now time.Time) (string, *upload, error) {
	if len(u.all) >= uploadsMost {
		oldest := ""
		for id, f := range u.all {
			if !f.busy && (oldest == "" || f.used.Before(u.all[oldest].used)) {
				oldest = id
			}
		}
		if oldest != "" {
			u.all[oldest].drop()
			delete(u.all, oldest)
		}
	}
	tmp, err := unnamed(dir)
	if err != nil {
		return "", nil, err
	}
	if u.all == nil {
		u.all = map[string]*upload{}
	}
	id, f := rand.Text(), &upload{file: tmp, used: now}
	u.all[id] = f
	return id, f, nil
}

// take gives the files of these names to read. done says whether they are not needed any more.
func (u *uploads) take(ids []string, now func() time.Time) (sent []*io.SectionReader, done func(bool), err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, id := range ids {
		f := u.all[id]
		if f == nil {
			return nil, nil, errUploadGone
		}
		sent = append(sent, io.NewSectionReader(f.file, 0, f.size))
	}
	for _, id := range ids {
		u.all[id].busy = true
	}
	return sent, func(over bool) {
		u.mu.Lock()
		defer u.mu.Unlock()
		for _, id := range ids {
			f := u.all[id]
			if f == nil {
				continue // named twice
			}
			f.busy, f.used = false, now()
			if over {
				f.drop()
				delete(u.all, id)
			}
		}
	}, nil
}

// unnamed makes a file that is gone from the folder at once, and from the disk when closed, even after a crash.
func unnamed(dir string) (*os.File, error) {
	tmp, err := os.CreateTemp(dir, ".import-")
	if err == nil {
		_ = os.Remove(tmp.Name())
	}
	return tmp, err
}

// importPart takes a part of a file: the first makes it, each other says which file it is of and where it goes.
func (s *Server) importPart(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	_ = http.NewResponseController(w).SetReadDeadline(s.Now().Add(importWait)) // a test's recorder has none
	q := r.URL.Query()
	id, at := q.Get("upload"), int64(0)
	if id != "" {
		var err error
		if at, err = strconv.ParseInt(q.Get("at"), 10, 64); err != nil || at < 0 {
			return errUploadAt
		}
	}
	// Read whole before any of it is written, so that one that is cut leaves nothing.
	part, err := io.ReadAll(r.Body)
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		return errTooLarge
	} else if err != nil {
		return errUnclear
	}

	s.uploads.mu.Lock()
	defer s.uploads.mu.Unlock()
	f := s.uploads.all[id]
	if id == "" {
		if id, f, err = s.uploads.start(s.Store.Dir(), s.Now()); err != nil {
			return err
		}
	}
	end := at + int64(len(part))
	switch {
	case f == nil:
		return errUploadGone
	case end > maxImport:
		return errTooLarge
	case end <= f.size: // it is here already: the answer was lost
	case at != f.size || f.busy:
		return errUploadAt
	default:
		if _, err := f.file.WriteAt(part, at); err != nil {
			return err
		}
		f.size = end
	}
	f.used = s.Now()
	s.answer(w, http.StatusOK, map[string]any{"upload": id, "size": f.size})
	return nil
}

// uploadsOf are the files a request names in place of sending them.
func uploadsOf(r *http.Request) []string {
	if named := r.URL.Query().Get("uploads"); named != "" {
		return strings.Split(named, ",")
	}
	return nil
}

// whenSent lets a file sent before be brought in patiently (patient.go): thousands of articles may take a small server longer
// than a proxy waits. One in the request itself is not, as it would be held in memory.
func (s *Server) whenSent(h handler) handler {
	patiently := s.patiently(h)
	return func(w http.ResponseWriter, r *http.Request, v *visitor) error {
		if uploadsOf(r) == nil {
			return h(w, r, v)
		}
		r.Body = http.NoBody
		return patiently(w, r, v)
	}
}
