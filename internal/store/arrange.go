package store

import (
	"context"
	"database/sql"
	"slices"
	"strings"
)

// Shows is what the list of a source or a folder can show.
var Shows = []string{"unread", "all", StateRead}

// arranged is the order of the subscriptions sub of the sources s, with the ways w of their folders: the person's own,
// then by name.
const arranged = `w.place IS NULL, w.place, sub.folder COLLATE NOCASE, sub.folder,
	sub.place IS NULL, sub.place, coalesce(nullif(sub.title, ''), s.title) COLLATE NOCASE`

// Folder is a folder with the ids of its sources, in the person's order; without a name, the sources in none.
type Folder struct {
	Name    string   `json:"folder"`
	Sources []string `json:"sources"`
}

// Arrange puts the folders, and the sources in each, in the order given; a source goes into the folder it is named in.
// What is not named keeps its order after what is. With nothing named, all go by name again.
func (s *Store) Arrange(ctx context.Context, folders []Folder) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if len(folders) == 0 {
			_, err := tx.ExecContext(ctx, "UPDATE subscriptions SET place = NULL; UPDATE folder_ways SET place = NULL")
			return err
		}
		all, err := foldersOf(ctx, tx)
		if err != nil {
			return err
		}
		named := map[string]bool{}
		for _, f := range folders {
			for _, id := range f.Sources {
				if !slices.ContainsFunc(all, func(a Folder) bool { return slices.Contains(a.Sources, id) }) {
					return ErrNotFound
				}
				named[id] = true
			}
		}
		next := slices.Clone(folders)
		for _, f := range all {
			rest := slices.DeleteFunc(f.Sources, func(id string) bool { return named[id] })
			at := slices.IndexFunc(next, func(n Folder) bool { return n.Name == f.Name })
			if at < 0 {
				next = append(next, Folder{Name: f.Name, Sources: rest})
			} else {
				next[at].Sources = slices.Concat(next[at].Sources, rest)
			}
		}
		for i, f := range next {
			name := strings.TrimSpace(f.Name)
			if _, err := tx.ExecContext(ctx, `INSERT INTO folder_ways (folder, place) VALUES (?, ?)
				ON CONFLICT (folder) DO UPDATE SET place = excluded.place`, name, i); err != nil {
				return err
			}
			for j, id := range f.Sources {
				if _, err := tx.ExecContext(ctx, "UPDATE subscriptions SET folder = ?, place = ? WHERE source_id = ?", name, j, id); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func foldersOf(ctx context.Context, tx *sql.Tx) (all []Folder, err error) {
	rows, err := tx.QueryContext(ctx, `SELECT sub.folder, sub.source_id FROM subscriptions sub JOIN sources s ON s.id = sub.source_id
		LEFT JOIN folder_ways w ON w.folder = sub.folder ORDER BY `+arranged)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var folder, id string
		if err := rows.Scan(&folder, &id); err != nil {
			return nil, err
		}
		if len(all) == 0 || all[len(all)-1].Name != folder {
			all = append(all, Folder{Name: folder})
		}
		last := &all[len(all)-1]
		last.Sources = append(last.Sources, id)
	}
	return all, rows.Err()
}

// SetShows remembers what the person wants the list of a source, or else of a folder, to show: one of Shows.
func (s *Store) SetShows(ctx context.Context, sourceID, folder, shows string) error {
	if sourceID != "" {
		return affected(s.db.ExecContext(ctx, "UPDATE subscriptions SET shows = ? WHERE source_id = ?", shows, sourceID))
	}
	return affected(s.db.ExecContext(ctx, `INSERT INTO folder_ways (folder, shows)
		SELECT ?, ? WHERE EXISTS (SELECT 1 FROM subscriptions WHERE folder = ? AND folder != '')
		ON CONFLICT (folder) DO UPDATE SET shows = excluded.shows`, folder, shows, folder))
}

// FolderShows is what the person chose for the lists of their folders, by name.
func (s *Store) FolderShows(ctx context.Context) (map[string]string, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT folder, shows FROM folder_ways
		WHERE shows != '' AND folder IN (SELECT folder FROM subscriptions)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	shows := map[string]string{}
	for rows.Next() {
		var folder, show string
		if err := rows.Scan(&folder, &show); err != nil {
			return nil, err
		}
		shows[folder] = show
	}
	return shows, rows.Err()
}
