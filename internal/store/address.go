package store

import (
	"context"
	"database/sql"
	"net/url"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
)

// CleanAddress is the address of a web page as it is kept: with https when no scheme was written, and without a name
// and password, the place in the page, and what only counts who came from where. false when it is no page's address.
func CleanAddress(address string) (string, bool) {
	address = strings.TrimSpace(address)
	if address == "" || len(address) > 2000 {
		return "", false
	}
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		(!strings.Contains(u.Hostname(), ".") && !strings.Contains(u.Hostname(), ":") && u.Hostname() != "localhost") {
		return "", false
	}
	u.User, u.Host = nil, strings.ToLower(u.Host)
	if !strings.HasPrefix(u.Fragment, "!") && !strings.HasPrefix(u.Fragment, "/") { // those are pages, not places in one
		u.Fragment, u.RawFragment = "", ""
	}
	var asked []string
	for _, p := range strings.Split(u.RawQuery, "&") {
		if name, _, _ := strings.Cut(strings.ToLower(p), "="); p != "" && !counts(name) {
			asked = append(asked, p)
		}
	}
	u.RawQuery, u.ForceQuery = strings.Join(asked, "&"), false
	return u.String(), true
}

// counts says that a parameter of an address only counts visits.
func counts(name string) bool {
	switch name {
	case "fbclid", "gclid", "dclid", "msclkid", "igshid", "mc_cid", "mc_eid":
		return true
	}
	return strings.HasPrefix(name, "utm_")
}

// addressKey is the same for the addresses of one page: with http or https, with or without the last slash.
func addressKey(address string) string {
	clean, ok := CleanAddress(address)
	if !ok {
		return ""
	}
	_, rest, _ := strings.Cut(clean, "://")
	path, query, asked := strings.Cut(rest, "?")
	if path = strings.TrimRight(path, "/"); asked {
		return path + "?" + query
	}
	return path
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// sameAddress finds the rows of a table whose url is the page at address, oldest first. The index on url narrows the
// rows to the addresses that begin the same; addressKey then compares them.
func sameAddress(ctx context.Context, db querier, table, address string) ([]int64, error) {
	key := addressKey(address)
	if key == "" {
		return nil, nil
	}
	start, _, _ := strings.Cut(key, "?")
	// #nosec G202 -- table is a constant of this package's callers; values are parameters
	rows, err := db.QueryContext(ctx, "SELECT id, url FROM "+table+` WHERE (url >= ? AND url < ?) OR (url >= ? AND url < ?) ORDER BY id`,
		"https://"+start, "https://"+start+"\U0010FFFF", "http://"+start, "http://"+start+"\U0010FFFF")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		var found string
		if err := rows.Scan(&id, &found); err != nil {
			return nil, err
		}
		if addressKey(found) == key {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

// ItemsAt are the articles whose page is at address, oldest first.
func (s *Store) ItemsAt(ctx context.Context, address string) ([]int64, error) {
	return sameAddress(ctx, s.rd, "items", address)
}

// KeptAt is the thing kept whose page is at address; ErrNotFound when there is none.
func (s *Store) KeptAt(ctx context.Context, address string) (*Kept, error) {
	ids, err := sameAddress(ctx, s.rd, "memory", address)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, ErrNotFound
	}
	return s.KeptOne(ctx, ids[0])
}

// AddressTitle is what a page is called when nothing else is known of it: its site and its path.
func AddressTitle(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	return content.Line(Site(address)+strings.TrimRight(u.Path, "/"), 300)
}

// Site is the name of a page's site when the page does not say it.
func Site(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}
