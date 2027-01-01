package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
)

// Who may read an article, as its own site says on the article's page (content.Access). It is noted whenever a page is
// read, and looked for when a rule with the condition paid waits for it (OpenSpec change paid-articles). item_pages.access is
// content.AccessPaid, content.AccessFree, or one of these; empty is a page nobody looked at.
const (
	AccessSilent = "silent" // the page does not say: on most sites everyone reads
	AccessShut   = "shut"   // there is no page, or it does not open for Read: not known
	accessLater  = "later"  // it did not answer; it is asked once more after lookPause
)

const (
	lookPause = time.Hour
	// A source whose last quietAfter pages said nothing is taken to say nothing, and one of its pages is looked at every
	// quietFor, in case that changed: most sites have no paywall, and some open to no server.
	quietAfter = 10
	quietFor   = 7 * 24 * time.Hour
)

// accessKnown is the condition that it was looked for who may read the article of page p.
const accessKnown = "coalesce(p.access, '') NOT IN ('', 'later')"

// foundAccess is the access as rules and lists take it: empty while it may still be found.
func foundAccess(access string) string {
	if access == accessLater {
		return ""
	}
	return access
}

// Looks says whether the rule needs the article's page looked at: it has a condition on who may read it.
func (r *Rule) Looks() bool {
	return slices.ContainsFunc(r.When, func(c Condition) bool { return c.Field == "paid" })
}

// waits says whether the rule cannot act on an article with this access yet, though it meets what is known of it.
func (r *Rule) waits(access string) bool { return r.Asks() || r.Looks() && access == "" }

// ToLook lists the articles whose page a rule waits for, the newest first. What the person read meanwhile, or grew old,
// waits no more.
func (s *Store) ToLook(ctx context.Context, now time.Time, limit int) ([]int64, error) {
	rules, err := s.Rules(ctx)
	if err != nil {
		return nil, err
	}
	var looking []string
	for _, r := range rules {
		if !r.Paused && r.Waiting > 0 && r.Looks() {
			looking = append(looking, r.ID)
		}
	}
	if len(looking) == 0 {
		return nil, nil
	}
	if err := s.endOldWaits(ctx, now); err != nil {
		return nil, err
	}
	return s.ids(ctx, `SELECT i.id FROM items i `+itemPage+`
		WHERE i.id IN (SELECT item_id FROM rule_waiting WHERE rule_id IN (SELECT value FROM json_each(?)))
		AND (coalesce(p.access, '') = '' OR p.access = 'later' AND p.looked_at <= ?)
		ORDER BY i.published DESC, i.id DESC LIMIT ?`, asJSON(looking), now.Add(-lookPause).Unix(), limit)
}

func (s *Store) ids(ctx context.Context, query string, args ...any) ([]int64, error) {
	rows, err := s.rd.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		all = append(all, id)
	}
	return all, rows.Err()
}

// QuietAccess is what to take for an article of a source whose pages never say who may read them, without asking for one
// more; empty for any other source, and when it is time to look again.
func (s *Store) QuietAccess(ctx context.Context, sourceID string, now time.Time) (access string, err error) {
	var n, quiet int
	var last int64
	err = s.rd.QueryRowContext(ctx, `WITH seen AS (SELECT p.access, p.looked_at FROM items i `+itemPage+`
		WHERE i.source_id = ? AND p.looked_at > 0 AND `+accessKnown+` ORDER BY p.looked_at DESC, i.id DESC LIMIT ?)
		SELECT count(*), coalesce(sum(access IN ('silent', 'shut')), 0), coalesce(max(looked_at), 0),
		coalesce((SELECT access FROM seen LIMIT 1), '') FROM seen`, sourceID, quietAfter).Scan(&n, &quiet, &last, &access)
	if err != nil || n < quietAfter || quiet < n || last <= now.Add(-quietFor).Unix() {
		return "", err
	}
	return access, nil
}

// SetAccess notes what was found of who may read an article: what content.Access says of its page, where empty is a page
// that does not say; then the rules that waited for it act, or not.
func (s *Store) SetAccess(ctx context.Context, id int64, access string, now time.Time) error {
	if access == "" {
		access = AccessSilent
	}
	return s.setAccess(ctx, id, access, now.Unix(), now)
}

// TakeAccess is SetAccess for a page nobody asked for: access is from QuietAccess, or AccessShut where there is no page.
func (s *Store) TakeAccess(ctx context.Context, id int64, access string, now time.Time) error {
	return s.setAccess(ctx, id, access, 0, now)
}

// NoAccess notes that an article's page did not open. settled says that it would not another time; otherwise it is
// asked once more later. What was known before stays.
func (s *Store) NoAccess(ctx context.Context, id int64, settled bool, now time.Time) error {
	var was string
	err := s.rd.QueryRowContext(ctx, "SELECT access FROM item_pages WHERE item_id = ?", id).Scan(&was)
	if err != nil && !errors.Is(err, sql.ErrNoRows) || foundAccess(was) != "" {
		return err
	}
	access := accessLater
	if settled || was == accessLater {
		access = AccessShut
	}
	return s.setAccess(ctx, id, access, now.Unix(), now)
}

func (s *Store) setAccess(ctx context.Context, id int64, access string, looked int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		// An article that went meanwhile is skipped.
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_pages (item_id, access, looked_at) SELECT id, ?, ? FROM items WHERE id = ?
			ON CONFLICT DO UPDATE SET access = excluded.access, looked_at = excluded.looked_at`, access, looked, id); err != nil || foundAccess(access) == "" {
			return err
		}
		rows, err := tx.QueryContext(ctx, "SELECT "+ruleColumns+` FROM rules WHERE paused = 0
			AND id IN (SELECT rule_id FROM rule_waiting WHERE item_id = ?) ORDER BY created_at, rowid`, id)
		if err != nil {
			return err
		}
		rules, err := allRules(rows)
		if err != nil {
			return err
		}
		for i := range rules {
			if err := settleLooked(ctx, tx, &rules[i], id, access, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// settleLooked has a rule that waited for the page of an article act on it, unless the page says that it must not, or the
// person read or opened it meanwhile, as opening one may be what reads its page. The article was found to meet the other conditions when it began to wait, except what it is about: for that
// it goes on waiting, for the AI.
func settleLooked(ctx context.Context, tx *sql.Tx, r *Rule, id int64, access string, now time.Time) error {
	if !r.Looks() {
		return nil
	}
	takes := !slices.ContainsFunc(r.When, func(c Condition) bool { return c.Field == "paid" && !c.met(&Arrival{Access: access}) })
	if takes && r.Asks() {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM rule_waiting WHERE rule_id = ? AND item_id = ?", r.ID, id); err != nil || !takes {
		return err
	}
	var taken bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM item_states WHERE item_id = ? AND (read_at > 0 OR opened_at > 0))", id).Scan(&taken); err != nil || taken {
		return err
	}
	if err := applyRule(ctx, tx, r, id, now); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE rules SET hits = hits + 1 WHERE id = ?", r.ID)
	return err
}

// isPaid is the condition that the site of the article of page p says that it is for those who pay.
const isPaid = "coalesce(p.access, '') = '" + content.AccessPaid + "'"
