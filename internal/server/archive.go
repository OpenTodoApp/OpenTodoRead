package server

import "context"

// archiver brings in the whole archives that the person asked for, until ctx ends. The public demo has none.
func (s *Server) archiver(ctx context.Context) {
	if s.Demo {
		return
	}
	s.Fetcher.Room = func() bool {
		left, known := diskFree(s.Store.Dir())
		return !known || left > 2*spareRoom
	}
	s.Fetcher.RunArchives(ctx)
}
