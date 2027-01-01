package store

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

// The collections a person shares as a feed (OpenSpec: collections, "Sharing a collection as a feed"). The secret in a
// feed's address is a random id and its signature with a key kept outside the database (package secrets), so a copy of
// the database opens no feed and the person can still be shown the address again.

const (
	shareKey = "share_key"
	// shareID and shareSign are the characters of the two halves of the secret, 128 bits each.
	shareID, shareSign = 22, 22
	// ShareMost is how many articles a shared feed has, the last put in the collection first.
	ShareMost = 50
)

// Share is a collection shared as a feed.
type Share struct {
	Label string
	// Secret is what the feed's address holds: whoever has it reads the feed.
	Secret string
	// Whole says that the feed has whole articles, not only how they begin.
	Whole bool
	Since time.Time
	// all says that the feed has all that the collection holds. One shared before what is kept was in collections has
	// only the articles put in it by its very name, or it would tell more than the person chose to.
	all bool
}

// SharedItem is an article as a shared feed gives it: nothing the person did with it or called it is here.
type SharedItem struct {
	ID                         int64
	URL, Title, Author, Source string
	Summary                    string
	// Content is empty unless the collection is shared whole.
	Content          string
	Published, Added time.Time
}

func (s *Store) shareSecret(ctx context.Context, id string) (string, error) {
	key, err := s.Key(ctx, shareKey)
	if err != nil {
		return "", err
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte(id))
	return id + base64.RawURLEncoding.EncodeToString(m.Sum(nil))[:shareSign], nil
}

const shareColumns = "SELECT label, id, whole, shared_at, all_in FROM shared_labels WHERE "

func (s *Store) scanShare(ctx context.Context, row *sql.Row) (*Share, error) {
	var sh Share
	var id string
	var since int64
	err := row.Scan(&sh.Label, &id, &sh.Whole, &since, &sh.all)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	sh.Since = time.Unix(since, 0).UTC()
	sh.Secret, err = s.shareSecret(ctx, id)
	return &sh, err
}

// Shared is how a collection is shared; ErrNotFound when it is not.
func (s *Store) Shared(ctx context.Context, label string) (*Share, error) {
	return s.scanShare(ctx, s.rd.QueryRowContext(ctx, shareColumns+"label = ?", label))
}

// idOf is the half of a secret that finds what is shared; ErrNotFound when this server did not make the secret.
func (s *Store) idOf(ctx context.Context, secret string) (string, error) {
	if len(secret) != shareID+shareSign {
		return "", ErrNotFound
	}
	want, err := s.shareSecret(ctx, secret[:shareID])
	if err != nil {
		return "", err
	}
	if subtle.ConstantTimeCompare([]byte(want), []byte(secret)) != 1 {
		return "", ErrNotFound
	}
	return secret[:shareID], nil
}

// SharedAt is the collection whose feed's address holds this secret; ErrNotFound when none does, or no longer.
func (s *Store) SharedAt(ctx context.Context, secret string) (*Share, error) {
	id, err := s.idOf(ctx, secret)
	if err != nil {
		return nil, err
	}
	return s.scanShare(ctx, s.rd.QueryRowContext(ctx, shareColumns+"id = ?", id))
}

// ShareLabel shares a collection, or changes what its feed has when it is shared already; a nil whole keeps that, and
// is an excerpt at first. The collection becomes the person's own. ErrNotFound when no article and no rule uses it.
func (s *Store) ShareLabel(ctx context.Context, label string, whole *bool, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var there bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM `+used+` WHERE label = ?1 OR (label > ?1 || '/' AND label < ?1 || '0'))
			OR EXISTS (SELECT 1 FROM rules, json_each(rules.actions) a WHERE a.value ->> 'do' = 'label' AND a.value ->> 'label' = ?1)
			OR EXISTS (SELECT 1 FROM shared_labels WHERE label = ?1) OR EXISTS (SELECT 1 FROM collections WHERE label = ?1)`, label).Scan(&there); err != nil {
			return err
		}
		if !there {
			return ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO shared_labels (label, id, whole, shared_at, all_in) VALUES (?1, ?2, coalesce(?3, 0), ?4, 1)
			ON CONFLICT (label) DO UPDATE SET whole = coalesce(?3, whole)`, label, NewID(), whole, now.Unix()); err != nil {
			return err
		}
		return ownLabel(ctx, tx, label, now)
	})
}

// RenewShare gives a shared collection another address; the one it had ends.
func (s *Store) RenewShare(ctx context.Context, label string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE shared_labels SET id = ? WHERE label = ?", NewID(), label)
	return affected(res, err)
}

// UnshareLabel ends the feed of a collection.
func (s *Store) UnshareLabel(ctx context.Context, label string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM shared_labels WHERE label = ?", label)
	return affected(res, err)
}

// SharedItems are the articles of a shared feed, the last put in the collection first. Newsletters stay out: they were
// sent to the person, with their own links in them. So do saved pages, which may be as only the person sees them.
func (s *Store) SharedItems(ctx context.Context, sh *Share) ([]SharedItem, error) {
	// #nosec G202 -- fixed SQL; the values are parameters
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, i.url, i.title, i.author, s.title, i.summary,
		CASE WHEN ?1 THEN `+itemContent+` ELSE '' END, i.published, max(l.added_at, i.published) AS added
		FROM (SELECT item_id, max(added_at) AS added_at FROM (
			SELECT item_id, added_at FROM item_labels WHERE label = ?2 OR (?3 AND label > ?2 || '/' AND label < ?2 || '0')
			UNION ALL SELECT item_id, kept_at FROM memory WHERE ?3 AND item_id > 0 AND (category = ?2 OR (category > ?2 || '/' AND category < ?2 || '0')))
			GROUP BY item_id) l JOIN items i ON i.id = l.item_id `+itemJoins+`
		WHERE s.url LIKE 'http%' AND `+visible+`
		ORDER BY added DESC, i.id DESC LIMIT ?4`, sh.Whole, sh.Label, sh.all, ShareMost)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []SharedItem
	for rows.Next() {
		var it SharedItem
		var published, added int64
		if err := rows.Scan(&it.ID, &it.URL, &it.Title, &it.Author, &it.Source, &it.Summary, &it.Content, &published, &added); err != nil {
			return nil, err
		}
		it.Published, it.Added = time.Unix(published, 0).UTC(), time.Unix(added, 0).UTC()
		all = append(all, it)
	}
	return all, rows.Err()
}

// SharedPage is the secret of the page of something kept that the person shares, and since when; ErrNotFound when it
// is not shared.
func (s *Store) SharedPage(ctx context.Context, keptID int64) (secret string, since time.Time, err error) {
	var id string
	var at int64
	err = s.rd.QueryRowContext(ctx, "SELECT id, shared_at FROM shared_memory WHERE memory_id = ?", keptID).Scan(&id, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return "", since, ErrNotFound
	} else if err != nil {
		return "", since, err
	}
	secret, err = s.shareSecret(ctx, id)
	return secret, time.Unix(at, 0).UTC(), err
}

// PageAt is the kept thing whose page has this secret; ErrNotFound when none does, or no longer.
func (s *Store) PageAt(ctx context.Context, secret string) (keptID int64, err error) {
	id, err := s.idOf(ctx, secret)
	if err != nil {
		return 0, err
	}
	err = s.rd.QueryRowContext(ctx, "SELECT memory_id FROM shared_memory WHERE id = ?", id).Scan(&keptID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return keptID, err
}

// SharePage shares the page of something kept. One shared already keeps its address, unless another is asked for.
func (s *Store) SharePage(ctx context.Context, keptID int64, renew bool, now time.Time) error {
	return affected(s.db.ExecContext(ctx, `INSERT INTO shared_memory (memory_id, id, shared_at) SELECT id, ?2, ?3 FROM memory WHERE id = ?1
		ON CONFLICT (memory_id) DO UPDATE SET id = iif(?4, excluded.id, id)`, keptID, NewID(), now.Unix(), renew))
}

// UnsharePage ends the page of something kept.
func (s *Store) UnsharePage(ctx context.Context, keptID int64) error {
	return affected(s.db.ExecContext(ctx, "DELETE FROM shared_memory WHERE memory_id = ?", keptID))
}
