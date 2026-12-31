package store

import "strings"

// One way to file (OpenSpec change one-way-to-file). A collection holds the articles put in it (item_labels) and the
// things kept in it (the category of memory), and what is in the collections below it: "Tecnologia" has what is in
// "Tecnologia/Database". Where something was filed stays where it was written; what is here reads both as one.

// within is the condition that the collection in the column named is one, or below it, with withinArgs. The range finds
// what begins with the name and a slash in an index, "0" being the character after "/".
func within(column string) string {
	return "(" + column + " = ? OR (" + column + " > ? AND " + column + " < ?))"
}

func withinArgs(name string) []any { return []any{name, name + "/", name + "0"} }

// itemWithin is the condition that the item whose id is the column named is in a collection, with itemWithinArgs.
func itemWithin(id string) string {
	return "(" + id + " IN (SELECT l.item_id FROM item_labels l WHERE " + within("l.label") + ") OR " +
		id + " IN (SELECT c.item_id FROM memory c WHERE c.item_id > 0 AND " + within("c.category") + "))"
}

func itemWithinArgs(name string) []any { return append(withinArgs(name), withinArgs(name)...) }

// keptWithin is the condition that the kept thing m is in a collection, with itemWithinArgs.
var keptWithin = "(" + within("m.category") + " OR (m.item_id > 0 AND m.item_id IN (SELECT l.item_id FROM item_labels l WHERE " +
	within("l.label") + ")))"

// filedByHand is the condition that the person put the item whose id is the column named in a collection themselves.
func filedByHand(id string) string {
	return "EXISTS (SELECT 1 FROM item_labels h WHERE h.item_id = " + id + " AND h.rule_id = '' AND h.by_ai = 0)"
}

// unplaced is the condition that the kept thing m is in no collection the person knows of.
var unplaced = "(m.category = '' AND NOT (m.item_id > 0 AND " + filedByHand("m.item_id") + "))"

// collectionsOf are the collections the item whose id is the column named is in, by name, as JSON.
func collectionsOf(id string) string {
	return `coalesce((SELECT json_group_array(label) FROM (SELECT label FROM item_labels WHERE item_id = ` + id + `
	 UNION SELECT category FROM memory WHERE item_id = ` + id + ` AND item_id > 0 AND category != '' ORDER BY 1)), '[]')`
}

// used are the collections there are, each with the item or 0 in it, once.
const used = `(SELECT label, item_id FROM item_labels UNION SELECT category, item_id FROM memory WHERE category != '')`

// parents are the collections above a name: of "a/b/c", "a" and "a/b".
func parents(name string) (all []string) {
	for i, r := range name {
		if r == '/' && i > 0 {
			all = append(all, name[:i])
		}
	}
	return all
}

// byName compares names of collections as a list shows them: what is below one comes right after it.
func byName(a, b string) int {
	key := func(s string) string { return strings.ReplaceAll(strings.ToLower(s), "/", "\x01") }
	if c := strings.Compare(key(a), key(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}
