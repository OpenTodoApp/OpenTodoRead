package store

import (
	"context"
	"time"
)

// Month is a month of a list, as "2026-03", and how many of its articles are of it.
type Month struct {
	Month    string `json:"month"`
	Articles int    `json:"articles"`
}

// monthForm is how a month is written.
const monthForm = "2006-01"

// aQuarter is the least by which the clocks of two places differ, in seconds: what falls in the same one is of the same
// month everywhere.
const aQuarter = 15 * 60

// Months are the months a list has articles of, by the moment it is ordered by, in zone, the last first. A collection in
// its own order goes by publication.
func (s *Store) Months(ctx context.Context, q Query, zone *time.Location) ([]Month, error) {
	q.ByPlace, q.Before = false, nil
	from, args := q.where()
	key, _, _ := q.key()
	all := []Month{}
	// #nosec G202 -- a fixed key and the filter of Query.where, whose values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var quarter int64
		var n int
		if err := scan(&quarter, &n); err != nil {
			return err
		}
		month := time.Unix(quarter*aQuarter, 0).In(zone).Format(monthForm)
		if len(all) == 0 || all[len(all)-1].Month != month {
			all = append(all, Month{Month: month})
		}
		all[len(all)-1].Articles += n
		return nil
	}, "SELECT ("+key+") / 900 AS quarter, count(*) "+from+" GROUP BY quarter ORDER BY quarter DESC", args...)
	return all, err
}

// StartAt has the list begin with a month, written "2026-03", in zone: with its last article, or its first when the
// oldest come first.
func (q *Query) StartAt(month string, zone *time.Location) error {
	first, err := time.ParseInLocation(monthForm, month, zone)
	if err != nil {
		return err
	}
	q.Before = &Cursor{Key: first.AddDate(0, 1, 0).Unix()}
	if _, _, way := q.key(); way == "ASC" {
		q.Before.Key = first.Unix()
	}
	return nil
}
