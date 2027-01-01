package store

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// The owner can have the originals in storage of their own, such as S3 (OpenSpec: saving, "Originals in the owner's storage").
// The folder then holds those not sent yet and, up to originalsNear bytes, those opened last.

// Storage is where the originals are when they are not in the data folder, by their SHA-256.
type Storage interface {
	Put(ctx context.Context, name, hash string, body io.Reader, size int64) error
	Get(ctx context.Context, name string) (io.ReadCloser, error)
	List(ctx context.Context) (map[string]int64, error)
	Delete(ctx context.Context, name string) error
}

// ErrOriginalAway says that an original is in the owner's storage, which does not answer or does not have it.
var ErrOriginalAway = errors.New("the storage of originals did not give it")

const (
	// originalsNear is how much of the folder stays for what was opened last.
	originalsNear = 512 << 20
	// awayRests is how long an original that no article has stays in the storage: older backups may still need it, and do not
	// hold it. It is longer than the seven days of backups a server keeps at first.
	awayRests = 30 * 24 * time.Hour
	// aloneSetting holds since when each file of the storage has had no article.
	aloneSetting = "originals_alone"
	// placeSetting names the folder of this server in the storage, so that two servers never clean each other's.
	placeSetting = "originals_place"
)

// OriginalsPlace is the name of this server's folder in the storage. It is in the database, so that a restored backup finds
// its originals, and a new server never touches those of another.
func (s *Store) OriginalsPlace(ctx context.Context) (string, error) {
	v, err := s.Setting(ctx, placeSetting)
	if errors.Is(err, ErrNotFound) {
		v = []byte("read-" + NewID())
		err = s.SetSetting(ctx, placeSetting, v)
	}
	return string(v), err
}

// KeepOriginalsIn has the originals kept in to, before anything reads or adds one.
func (s *Store) KeepOriginalsIn(to Storage) { s.away = to }

// OriginalsAway lists the originals in the owner's storage, with their sizes; nil without one.
func (s *Store) OriginalsAway(ctx context.Context) (map[string]int64, error) {
	if s.away == nil {
		return nil, nil
	}
	return s.away.List(ctx)
}

// bring puts an original of the storage in the folder, whole, one at a time: the pictures of a book are asked for together.
func (s *Store) bring(ctx context.Context, hash string) error {
	s.bringing.Lock()
	defer s.bringing.Unlock()
	if CheckOriginal(s.originals(), hash) == nil {
		return nil
	}
	body, err := s.away.Get(ctx, hash)
	if err == nil {
		err = errors.Join(KeepOriginal(s.originals(), hash, body), body.Close())
	}
	if err != nil {
		return errors.Join(ErrOriginalAway, err)
	}
	return nil
}

// SendOriginals sends to the owner's storage what it does not have yet, takes away from it what no article has had for long,
// and makes room in the folder. Nothing leaves the folder that the storage has not just listed, with its size.
func (s *Store) SendOriginals(ctx context.Context, now time.Time) (sent int, err error) {
	if s.away == nil {
		return 0, nil
	}
	there, err := s.away.List(ctx)
	if err != nil {
		return 0, err
	}
	all, err := originalsOf(ctx, s.rd, "1")
	if err != nil {
		return 0, err
	}
	kept := map[string]bool{}
	for _, f := range all {
		kept[f.Hash] = true
		if size, has := there[f.Hash]; has && size == f.Size {
			continue
		}
		err := s.send(ctx, f)
		if errors.Is(err, ErrOriginalMissing) || errors.Is(err, ErrOriginalDamaged) {
			continue // still in the database, or nowhere: the backup says so
		} else if err != nil {
			return sent, err
		}
		sent++
	}
	if err := s.sweepAway(ctx, there, kept, now); err != nil {
		return sent, err
	}
	// What was just sent goes the next time, once it is in the list.
	return sent, s.makeRoom(all, there, originalsNear)
}

func (s *Store) send(ctx context.Context, f *Original) error {
	path, err := OriginalPath(s.originals(), f.Hash)
	if err != nil {
		return err
	}
	if err := checkFile(path, f.Hash); err != nil {
		return err
	}
	file, err := os.Open(path) // #nosec G304 -- a hash in the folder of originals
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	return s.away.Put(ctx, f.Hash, f.Hash, file, f.Size)
}

func (s *Store) sweepAway(ctx context.Context, there map[string]int64, kept map[string]bool, now time.Time) error {
	before := map[string]int64{}
	if v, err := s.Setting(ctx, aloneSetting); err == nil {
		_ = json.Unmarshal(v, &before) // unreadable, the waiting starts over
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	alone := map[string]int64{}
	for name := range there {
		if kept[name] || !originalName.MatchString(name) {
			continue
		}
		since, seen := before[name]
		if !seen {
			since = now.Unix()
		}
		if now.Sub(time.Unix(since, 0)) >= awayRests {
			if err := s.away.Delete(ctx, name); err != nil {
				return err
			}
			continue
		}
		alone[name] = since
	}
	if len(alone) == 0 && len(before) == 0 {
		return nil
	}
	v, err := json.Marshal(alone)
	if err != nil {
		return err
	}
	return s.SetSetting(ctx, aloneSetting, v)
}

// makeRoom removes from the folder the originals that are in the storage too, from the one opened longest ago, until at
// most `most` bytes of them stay.
func (s *Store) makeRoom(all []*Original, there map[string]int64, most int64) error {
	s.files.Lock()
	defer s.files.Unlock()
	type near struct {
		path string
		size int64
		used time.Time
	}
	var here []near
	var total int64
	for _, f := range all {
		if size, has := there[f.Hash]; !has || size != f.Size {
			continue
		}
		path, err := OriginalPath(s.originals(), f.Hash)
		if err != nil {
			return err
		}
		st, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		here = append(here, near{path, st.Size(), st.ModTime()})
		total += st.Size()
	}
	slices.SortFunc(here, func(a, b near) int { return a.used.Compare(b.used) })
	for _, f := range here {
		if total <= most {
			return nil
		}
		if err := os.Remove(filepath.Clean(f.path)); err != nil {
			return err
		}
		total -= f.size
	}
	return nil
}
