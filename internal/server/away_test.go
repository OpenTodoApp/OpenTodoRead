package server

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func TestWelcomeBack(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	left := time.Now().Add(-9 * 24 * time.Hour).Truncate(time.Second)
	at := func(days float64) time.Time { return left.Add(time.Duration(days * 24 * float64(time.Hour))) }
	be := func(days float64) {
		s.Now = func() time.Time { return at(days) }
		s.Fetcher.Now = s.Now // or the feeds arrive when the test runs, a second after the person is back
	}

	// They open Today and leave. Three papers carry one piece of news on
	// the first day, and a busy source writes ten times a day.
	be(0.3)
	b, sources := threePapers(t, s)
	busy := sources["Daily"]
	add := func(src, guid string, when time.Time) int64 {
		t.Helper()
		if _, err := s.Store.AddItems(t.Context(), src, []store.NewItem{{GUID: guid, URL: "https://example.com/" + guid, Title: guid, Text: guid, Published: when}}, when); err != nil {
			t.Fatal(err)
		}
		id, err := s.Store.ItemOf(t.Context(), src, guid)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	be(0)
	today := func() map[string]any { return b.must(200, "GET", "/api/v1/today", nil) }
	if got := today(); got["away"] != nil {
		t.Fatalf("someone never seen is not back: %v", got["away"])
	}
	older := add(busy, "older", at(-1))
	var late int64
	for day := range 8 {
		for n := range 10 {
			id := add(busy, fmt.Sprintf("busy-%d-%d", day, n), at(float64(day)+0.4+float64(n)/100))
			if day == 5 && n == 0 {
				late = id
			}
		}
	}
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	unread := func() (ids []int64) {
		for _, id := range b.must(200, "GET", "/api/v1/items/ids?show=unread", nil)["ids"].([]any) {
			ids = append(ids, int64(id.(float64)))
		}
		return ids
	}
	ids := func(today map[string]any) (ids []int64) {
		for _, p := range today["picks"].([]any) {
			ids = append(ids, int64(p.(map[string]any)["id"].(float64)))
		}
		return ids
	}

	// An agent that looks every day is not them, and a weekend is no absence.
	be(2.5)
	if got := today(); got["away"] != nil {
		t.Fatalf("two days and a half: %v", got["away"])
	}
	be(8.9)
	if out, _ := tool(t, agent, "get_today", nil); out["away"] != nil {
		t.Fatalf("an agent came back: %v", out["away"])
	}
	be(9)

	// Switched off, it is a day as any other; on again, they are back.
	b.must(200, "PATCH", "/api/v1/appearance", map[string]bool{"welcomeBack": false})
	ahead := today()
	if ahead["away"] != nil {
		t.Fatalf("switched off: %v", ahead["away"])
	}
	b.must(200, "PATCH", "/api/v1/appearance", map[string]bool{"welcomeBack": true})
	got := today()
	away, ok := got["away"].(map[string]any)
	if !ok || away["days"] != 7.0 || away["since"] != at(2.5).UTC().Format(time.RFC3339) || len(ids(got)) != 5 {
		t.Fatalf("back: %v, %v", got["away"], ids(got))
	}

	// Asked for more days, the news of the first one is among the five, once, and says how many cover it.
	got = b.must(200, "POST", "/api/v1/today/again?days=9", nil)
	news, reasons := 0, []string{}
	for _, p := range got["picks"].([]any) {
		p := p.(map[string]any)
		if about(p["title"].(string)) {
			news++
		}
		reasons = append(reasons, p["reason"].(string))
	}
	if news != 1 || reasons[0] != "covered" {
		t.Errorf("the news of the first day: %d times, %v", news, reasons)
	}
	first := ids(got)
	if again := today(); !slices.Equal(ids(again), first) {
		t.Errorf("the choice did not stand: %v, not %v", ids(again), first)
	}

	// Five more are others of the same days.
	second := ids(b.must(200, "POST", "/api/v1/today/again", nil))
	if len(second) != 5 || slices.ContainsFunc(second, func(id int64) bool { return slices.Contains(first, id) }) {
		t.Errorf("five more: %v after %v", second, first)
	}

	// The rest is skipped, but the five, what they put off and what came before they left; and it can be taken back.
	if slices.Contains(second, late) {
		t.Fatal("the one put off is among the five")
	}
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", late), map[string]string{"later": "someday"})
	was := unread()
	rest := today()["away"].(map[string]any)["rest"].(float64)
	(&browser{t: t, s: s}).must(401, "POST", "/api/v1/today/skip-rest", nil)
	done := b.must(200, "POST", "/api/v1/today/skip-rest", nil)
	if done["changed"] != rest || rest < 50 {
		t.Errorf("skipped %v of %v", done["changed"], rest)
	}
	want := append(slices.Clone(second), older)
	if now := unread(); len(now) != len(want) || slices.ContainsFunc(want, func(id int64) bool { return !slices.Contains(now, id) }) {
		t.Errorf("left to read %v, not %v", now, want)
	}
	if it := b.must(200, "GET", "/api/v1/items?show=later", nil)["items"].([]any); len(it) != 1 {
		t.Errorf("put off: %v", it)
	}
	if now := today(); !slices.Equal(ids(now), second) || now["away"].(map[string]any)["rest"] != 0.0 {
		t.Errorf("after skipping: %v %v", ids(now), now["away"])
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	if now := unread(); !slices.Equal(now, was) {
		t.Errorf("taken back: %d to read, not %d", len(now), len(was))
	}

	// The same for an agent.
	out, failed := tool(t, agent, "skip_rest", nil)
	if failed || out["changed"] != rest {
		t.Errorf("skip_rest: %v", out)
	}
	if out, failed := tool(t, agent, "get_today", map[string]any{"days": 30}); failed || out["away"].(map[string]any)["days"] != 30.0 {
		t.Errorf("get_today with days: %v", out["away"])
	}
	if out, failed := tool(t, agent, "get_today", map[string]any{"days": 0}); !failed {
		t.Errorf("no days: %v", out)
	}
	for _, days := range []string{"0", "366", "x"} {
		b.must(400, "POST", "/api/v1/today/again?days="+days, nil)
	}

	// The next day is as any other.
	be(10)
	if got := today(); got["away"] != nil {
		t.Errorf("the next day: %v", got["away"])
	}
	b.must(409, "POST", "/api/v1/today/skip-rest", nil)

	// Who did something with an article elsewhere was not away.
	be(14)
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", older), map[string]bool{"read": true})
	be(15)
	if got := today(); got["away"] != nil {
		t.Errorf("reading elsewhere is being here: %v", got["away"])
	}
}
