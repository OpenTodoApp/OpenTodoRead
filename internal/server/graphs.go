package server

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// The graphs of the article index (package vindex) take minutes to build when there are hundreds of thousands of
// vectors, so they are saved in <data>/index/ and used again at the next start. The vectors themselves are always read
// from the store; a file that does not fit them is ignored and the graphs are built again in the background, while
// searches scan every vector exactly.

// graphSaveEvery is how often changed graphs are saved while the server runs; they are also saved when it stops.
const graphSaveEvery = time.Hour

func (s *Server) graphFile(model string) string {
	name := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, strings.ToLower(model))
	return filepath.Join(s.Store.Dir(), "index", "articles-"+name+".graph")
}

// loadGraph gives index the graphs saved for model, or starts building them.
func (s *Server) loadGraph(index vindex.Index, model string) {
	if m, ok := index.(*vindex.Memory); ok {
		m.Tidied = func() { s.saveGraph(index, model) }
	}
	if saver, ok := index.(vindex.Saver); ok {
		f, err := os.Open(s.graphFile(model))
		if err == nil {
			err = saver.Load(f)
			_ = f.Close()
			if err == nil {
				s.graphSaved.Store(s.Now().Unix())
				return
			}
		}
		if !errors.Is(err, os.ErrNotExist) {
			s.Log.Info("building the search graph again", "reason", err)
		}
	}
	if t, ok := index.(vindex.Tidier); ok {
		t.Tidy()
	}
}

// tidyVectors does the article index's upkeep, and saves its graphs when they changed an hour ago or more.
func (s *Server) tidyVectors() {
	s.vecs.mu.RLock()
	index, model := s.vecs.index, s.vecs.model
	s.vecs.mu.RUnlock()
	if t, ok := index.(vindex.Tidier); ok && t.Tidy() {
		return // it saves once built
	}
	if s.Now().Sub(time.Unix(s.graphSaved.Load(), 0)) >= graphSaveEvery {
		s.saveGraph(index, model)
	}
}

// saveGraph writes the graphs of index when they changed; a failure is only logged, as they can be built again.
func (s *Server) saveGraph(index vindex.Index, model string) {
	saver, ok := index.(vindex.Saver)
	if !ok || !saver.Changed() {
		return
	}
	path := s.graphFile(model)
	err := func() error {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
		f, err := os.CreateTemp(filepath.Dir(path), ".graph-")
		if err != nil {
			return err
		}
		defer func() { _ = os.Remove(f.Name()) }()
		if err := saver.Save(f); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		return os.Rename(f.Name(), path)
	}()
	if err != nil {
		s.Log.Warn("saving the search graph", "error", err)
		return
	}
	s.graphSaved.Store(s.Now().Unix())
}
