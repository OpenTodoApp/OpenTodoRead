package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/backup"
)

// Backups (OpenSpec: server, "Backups"): the server makes one a day by itself and keeps the newest few; the owner
// lists them and makes one now from the API, MCP and the CLI, and downloads one in the app. An archive holds the
// secrets (keys, tokens, mail passwords), so only the owner sees them, a token never downloads one, and the demo has
// none.

const backupLook = time.Hour

var (
	errNoBackups  = &failure{http.StatusNotFound, "no_backups", "This server keeps no backups (OTR_BACKUPS=0)."}
	errBackupJust = &failure{http.StatusConflict, "backup_just_made", "A backup was made this very second. Wait a moment."}
)

func (s *Server) backupRoutes() {
	s.handle("GET /api/v1/backups", signedIn.demoDenied(), s.backups)
	s.handle("POST /api/v1/backups", signedIn.demoDenied(), s.makeBackup)
	s.handle("GET /api/v1/backups/{name}", signedIn.demoDenied().humansOnly(), s.downloadBackup)
}

type backupsView struct {
	Backups []backup.Info `json:"backups"`
	// Keep is how many the server keeps; 0 when the daily backup is off.
	Keep int `json:"keep"`
	// Folder is where they are on the server, for the owner's own copies.
	Folder string `json:"folder"`
}

func (s *Server) backupsView() (*backupsView, error) {
	if s.Backups == nil {
		return nil, errNoBackups
	}
	list, err := s.Backups.List()
	if err != nil {
		return nil, err
	}
	return &backupsView{Backups: list, Keep: s.Backups.Keep, Folder: s.Backups.DataDir + "/" + backup.Folder}, nil
}

func (s *Server) backups(w http.ResponseWriter, _ *http.Request, _ *visitor) error {
	view, err := s.backupsView()
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

func (s *Server) backupNow(ctx context.Context) (backup.Info, error) {
	if s.Backups == nil {
		return backup.Info{}, errNoBackups
	}
	s.backupMu.Lock()
	defer s.backupMu.Unlock()
	made, err := s.Backups.Make(ctx, s.Now())
	if errors.Is(err, backup.ErrExists) {
		return made, errBackupJust
	}
	if len(made.Missing) > 0 {
		s.Log.Warn("the backup lacks originals of files that are missing or damaged", "originals", len(made.Missing))
	}
	return made, err
}

func (s *Server) makeBackup(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	made, err := s.backupNow(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"backup": made})
	return nil
}

func (s *Server) downloadBackup(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if s.Backups == nil {
		return errNoBackups
	}
	path, err := s.Backups.Path(r.PathValue("name"))
	if errors.Is(err, backup.ErrNoBackup) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	f, err := os.Open(path) // #nosec G304 G703 -- Path accepts only an archive name it made, in its own folder
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+st.Name()+`"`)
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
	return nil
}

// backupper makes the daily backup when it is due, until ctx ends.
func (s *Server) backupper(ctx context.Context) {
	if s.Backups == nil || s.Demo {
		return
	}
	tick := time.NewTicker(backupLook)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobBackup, s.backupIfDue); err != nil && ctx.Err() == nil {
			s.Log.Error("making the daily backup", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *Server) backupIfDue(ctx context.Context) error {
	due, err := s.Backups.Due(s.Now())
	if err != nil || !due {
		return err
	}
	made, err := s.backupNow(ctx)
	if err == nil {
		s.Log.Info("backup made", "name", made.Name, "bytes", made.Size)
	}
	return err
}
