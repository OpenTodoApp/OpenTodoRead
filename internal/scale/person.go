package scale

import (
	"context"
	"math"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The store's functions as the generator calls them: Read has one person, the owner (since #65). A release whose store
// differs has its own copy of this file in compat/, named after the release, with the same functions.

type person struct{ st *store.Store }

func setUp(ctx context.Context, st *store.Store, email, password string, now time.Time) (person, error) {
	_, err := st.SetOwner(ctx, email, "Owner", password, now)
	return person{st}, err
}

func addRule(ctx context.Context, p person, r *store.Rule, now time.Time) error {
	_, err := p.st.AddRule(ctx, r, now)
	return err
}

func subscribe(ctx context.Context, p person, url, title, site, folder string, now time.Time) (string, error) {
	src, err := p.st.Subscribe(ctx, url, title, site, folder, now)
	if err != nil {
		return "", err
	}
	return src.ID, nil
}

func addItems(ctx context.Context, p person, sourceID string, items []store.NewItem, now time.Time) (int, error) {
	return p.st.AddItems(ctx, sourceID, items, now)
}

// list lists unread (or all) articles, newest first, published before before when it is set.
func list(ctx context.Context, p person, unread bool, now, before time.Time, limit int) ([]store.Item, error) {
	q := store.Query{Unread: unread, Now: now, Limit: limit}
	if !before.IsZero() {
		q.Before = &store.Cursor{Key: before.Unix(), ID: math.MaxInt64}
	}
	return p.st.Items(ctx, q)
}

func item(ctx context.Context, p person, id int64) (*store.Item, error) { return p.st.Item(ctx, id) }

func setState(ctx context.Context, p person, id int64, read, saved *bool, now time.Time) error {
	if read != nil {
		if err := p.st.SetRead(ctx, id, *read, now); err != nil {
			return err
		}
	}
	if saved == nil || !*saved {
		return nil
	}
	it, err := p.st.Item(ctx, id) // what releases up to 0.3 called saved is kept now
	if err != nil {
		return err
	}
	_, err = p.st.Keep(ctx, it, "", "", now)
	return err
}

func keep(ctx context.Context, p person, it *store.Item, _, category, placedBy string, now time.Time) (int64, error) {
	k, err := p.st.Keep(ctx, it, category, placedBy, now)
	if err != nil {
		return 0, err
	}
	return k.ID, nil
}

func addMark(ctx context.Context, p person, kept int64, quote, note string, now time.Time) error {
	_, err := p.st.AddMark(ctx, kept, quote, 0, note, now)
	return err
}

// Stored counts the articles in the database.
func Stored(ctx context.Context, st *store.Store, now time.Time) (int, error) {
	return st.CountItems(ctx, store.Query{Now: now})
}
