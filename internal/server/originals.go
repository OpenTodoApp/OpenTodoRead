package server

import (
	"context"
	"errors"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The originals of books and documents are files in the data folder (OpenSpec: saving, "The original is kept"). Those that
// an earlier version kept in the database move there by themselves.

const (
	originalsEvery = 24 * time.Hour
	sendEvery      = time.Hour
	// spareRoom is what the disk keeps free, besides the file, when an original moves.
	spareRoom = 256 << 20
)

// errOriginalsWait says that some originals had no room to move, and stayed in the database, where they open.
var errOriginalsWait = errors.New("some originals stay in the database until the next try")

// originalsMover moves the originals out of the database, and tries again each day with those that could not, until ctx ends.
func (s *Server) originalsMover(ctx context.Context) {
	tick := time.NewTicker(originalsEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobOriginals, func(ctx context.Context) error {
			return s.moveOriginals(ctx, func() (uint64, bool) { return diskFree(s.Store.Dir()) })
		}); err != nil && ctx.Err() == nil {
			s.Log.Error("moving the originals of files out of the database", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// originalsSender sends the originals to the owner's storage, and looks each hour for new ones, until ctx ends.
func (s *Server) originalsSender(ctx context.Context) {
	tick := time.NewTicker(sendEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobStorage, func(ctx context.Context) error {
			sent, err := s.Store.SendOriginals(ctx, s.Now())
			if sent > 0 {
				s.Log.Info("originals of files sent to the storage", "sent", sent)
			}
			return err
		}); err != nil && ctx.Err() == nil {
			s.Log.Error("sending the originals of files to the storage", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *Server) moveOriginals(ctx context.Context, free func() (uint64, bool)) error {
	all, err := s.Store.OriginalsToMove(ctx)
	if err != nil || len(all) == 0 {
		return err
	}
	moved, waits := 0, 0
	for _, f := range all {
		if left, known := free(); known && left < uint64(max(f.Size, 0))+spareRoom {
			if waits == 0 {
				s.Log.Warn("too little room on the disk to move the originals of files out of the database", "free", left)
			}
			waits++
			continue // a smaller one may fit
		}
		err := s.Store.MoveOriginal(ctx, f)
		if errors.Is(err, store.ErrOriginalDamaged) {
			s.Log.Warn("an original in the database is damaged and stays there", "article", f.Item)
			continue
		} else if err != nil {
			return err
		}
		moved++
	}
	s.Log.Info("originals of files moved out of the database", "moved", moved, "left", len(all)-moved)
	if waits > 0 {
		return errOriginalsWait
	}
	return nil
}
