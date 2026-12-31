package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A list says which months it has articles of, and begins with one of them, in the calendar of the person.
func TestMonths(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/items/months", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})["source"].(map[string]any)["id"].(string)
	var items []store.NewItem
	for _, at := range []string{"2026-11-30T23:30:00Z", "2026-11-03T08:00:00Z", "2026-09-10T08:00:00Z", "2025-02-01T08:00:00Z"} {
		day, _ := time.Parse(time.RFC3339, at)
		items = append(items, store.NewItem{GUID: at, Title: "Of " + at[:10], Published: day})
	}
	if _, err := s.Store.AddItems(t.Context(), src, items, now); err != nil {
		t.Fatal(err)
	}
	months := func(query string) (all []string) {
		t.Helper()
		for _, m := range b.must(200, "GET", "/api/v1/items/months?q=title:of&"+query, nil)["months"].([]any) {
			m := m.(map[string]any)
			all = append(all, fmt.Sprintf("%v %v", m["month"], m["articles"]))
		}
		return all
	}
	titles := func(query string) (all []string) {
		t.Helper()
		for _, it := range b.must(200, "GET", "/api/v1/items?q=title:of&"+query, nil)["items"].([]any) {
			all = append(all, strings.TrimPrefix(it.(map[string]any)["title"].(string), "Of "))
		}
		return all
	}
	same := func(what string, got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", what, got, want)
		}
	}
	same("months", months("show=all"), "2026-11 2", "2026-09 1", "2025-02 1")
	same("in Rome November ends an hour earlier", months("show=all&timezone=Europe/Rome"), "2026-12 1", "2026-11 1", "2026-09 1", "2025-02 1")
	same("from November", titles("show=all&month=2026-11"), "2026-11-30", "2026-11-03", "2026-09-10", "2025-02-01")
	same("from November in Rome", titles("show=all&month=2026-11&timezone=Europe/Rome"), "2026-11-03", "2026-09-10", "2025-02-01")
	same("from a month with nothing", titles("show=all&month=2026-10"), "2026-09-10", "2025-02-01")
	same("on from September", titles("show=all&month=2026-09&order=oldest"), "2026-09-10", "2026-11-03", "2026-11-30")
	same("nothing touched", months("show=recent"))
	for _, wrong := range []string{"month=March", "month=2026-13", "month=2026-11&timezone=Mars"} {
		b.must(400, "GET", "/api/v1/items?show=all&"+wrong, nil)
	}
	b.must(400, "GET", "/api/v1/items/months?timezone=Mars", nil)

	// By the day it was touched, for the lists that go by it.
	id := b.must(200, "GET", "/api/v1/items?show=all&q=title:of&month=2025-02", nil)["items"].([]any)[0].(map[string]any)["id"]
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", id), nil)
	same("touched in December", months("show=recent"), "2026-12 1")

	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, wrong := tool(t, agent, "list_months", map[string]any{"show": "all", "query": "title:of"}); wrong || !strings.Contains(fmt.Sprint(got), "2025-02") {
		t.Errorf("list_months: %v", got)
	}
	got, wrong := tool(t, agent, "list_articles", map[string]any{"show": "all", "query": "title:of", "month": "2026-09"})
	if text := fmt.Sprint(got); wrong || strings.Contains(text, "2026-11-03") || !strings.Contains(text, "2026-09-10") {
		t.Errorf("list_articles from a month: %v", got)
	}
}
