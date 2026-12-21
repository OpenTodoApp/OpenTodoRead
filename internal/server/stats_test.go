package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The statistics count what happened, by the person's days, from the app, the command line and agents alike.
func TestStats(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds := caringFeeds(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	empty := b.must(200, "GET", "/api/v1/stats", nil)
	if empty["period"] != "30" || len(empty["days"].([]any)) != 30 || empty["since"] != nil || len(empty["insights"].([]any)) != 0 {
		t.Fatalf("empty %v", empty)
	}
	a := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/a"})["source"].(map[string]any)["id"].(string)
	items := b.must(200, "GET", "/api/v1/items?show=all&source="+a, nil)["items"].([]any)
	first := items[0].(map[string]any)["id"]
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", first), nil)
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", first), nil) // reading it again is not another article
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", items[1].(map[string]any)["id"]), nil)
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": first, "category": "Natura"})["kept"].(map[string]any)
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept["id"]), map[string]any{"quote": "Whales migrate"})

	// A search made as the person types is one search; a list, and the next page, are none.
	for _, q := range []string{"whal", "whale", "whales"} {
		b.must(200, "GET", "/api/v1/items?show=all&q="+q, nil)
	}
	b.must(200, "GET", "/api/v1/memory?q=ocean", nil)
	b.must(200, "GET", "/api/v1/items?show=all&q=ocean&before=99999999999.5", nil)
	b.must(200, "POST", "/api/v1/memory/ask", map[string]any{"subject": "whales"})
	token := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)
	agent := &browser{t: t, s: s, token: token}
	tool(t, agent, "search_memory", map[string]any{"q": "whales"})
	agent.must(200, "GET", "/api/v1/items?q=sea", nil)

	s.usedModel(ai.Use{Task: ai.TaskSummary, Model: "m-1", Tokens: ai.Tokens{In: 2_000_000, Out: 100_000}})
	s.usedModel(ai.Use{Task: ai.TaskAsk, Model: "m-1", Tokens: ai.Tokens{In: 500_000, Out: 0}})
	b.must(400, "PUT", "/api/v1/stats/prices", map[string]any{"prices": map[string]any{"m-1": map[string]any{"in": -1, "out": 1}}})
	b.must(200, "PUT", "/api/v1/stats/prices", map[string]any{"prices": map[string]any{"m-1": map[string]any{"in": 2, "out": 10}}})
	if err := s.Store.NoteSize(t.Context(), s.Now()); err != nil {
		t.Fatal(err)
	}

	st, err := s.statsOf(t.Context(), "7", "Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	// Two of the six articles came out in the last 48 hours: the rest is the archive the source brought.
	if st.Totals.Opened != 2 || st.Totals.Kept != 1 || st.Totals.Arrived != 2 || st.Totals.Minutes < 2 || len(st.Days) != 7 || st.Before != nil {
		t.Fatalf("totals %+v before %+v", st.Totals, st.Before)
	}
	last := st.Days[6]
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	if last.Date != s.Now().In(tokyo).Format(time.DateOnly) || last.Opened != 2 || last.Memory != 1 || st.Week[(int(s.Now().In(tokyo).Weekday())+6)%7][s.Now().In(tokyo).Hour()] != 2 {
		t.Fatalf("today %+v", last)
	}
	if len(st.Sources.Top) != 1 || st.Sources.Top[0].Opened != 2 || st.Sources.Top[0].Name == "" {
		t.Fatalf("sources %+v", st.Sources)
	}
	if st.Memory.All != 1 || st.Memory.Highlights != 1 || len(st.Memory.Subjects) != 1 || st.Memory.Subjects[0].Fresh != 1 {
		t.Fatalf("memory %+v", st.Memory)
	}
	if fmt.Sprint(st.Asked.Searches) != "map[api:1 app:2 mcp:1]" || st.Asked.Memory["app"] != 1 || st.Asked.Calls != 1 || st.Asked.Tools[0].Name != "search_memory" {
		t.Fatalf("asked %+v", st.Asked)
	}
	if st.AI.Requests != 2 || st.AI.In != 2_500_000 || st.AI.Cost == nil || *st.AI.Cost != 6 || st.AI.Tasks[0].Name != ai.TaskSummary {
		t.Fatalf("ai %+v", st.AI)
	}
	if st.Server.Fetches != 1 || st.Server.Failed != 0 || st.Server.Bytes == 0 || st.Server.GrewSince == "" {
		t.Fatalf("server %+v", st.Server)
	}

	b.must(200, "GET", "/api/v1/stats?period=all&timezone=Europe/Rome", nil)
	for _, bad := range []string{"period=8", "timezone=Mars/Base", "timezone=../../etc/passwd", "timezone=Local"} {
		b.must(400, "GET", "/api/v1/stats?"+bad, nil)
	}
	if out, bad := tool(t, agent, "reading_stats", map[string]any{"period": "365"}); bad || out["insights"] == nil || len(out["days"].([]any)) != 0 {
		t.Fatalf("reading_stats %v", out)
	}
	if out, bad := tool(t, agent, "set_ai_prices", map[string]any{"prices": map[string]any{}}); bad || len(out["prices"].(map[string]any)) != 0 {
		t.Fatalf("set_ai_prices %v", out)
	}
}

// The period before is counted when the counting had begun by then, and the days follow the clock of the person.
func TestStatsAgainstThePeriodBefore(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 4, 2, 12, 0, 0, 0, time.UTC) // the clocks change in Rome on 29 March
	s.Now = func() time.Time { return now }
	for d := range 14 {
		if err := s.Store.Note(t.Context(), now.AddDate(0, 0, -d), store.ActOpened, "s", 1+d/7, 3); err != nil {
			t.Fatal(err)
		}
	}
	st, err := s.statsOf(t.Context(), "7", "Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	if st.Totals.Opened != 7 || st.Before == nil || st.Before.Opened != 14 || st.From != "2026-03-27" || st.To != "2026-04-02" {
		t.Fatalf("%+v before %+v, %s to %s", st.Totals, st.Before, st.From, st.To)
	}
	for _, d := range st.Days {
		if d.Opened != 1 {
			t.Fatalf("days %+v", st.Days)
		}
	}
	if all, err := s.statsOf(t.Context(), "all", "Europe/Rome"); err != nil || len(all.Days) != 14 || all.Totals.Opened != 21 {
		t.Fatalf("all: %d days, %v", len(all.Days), err)
	}
}

func TestInsights(t *testing.T) {
	v := &statsView{Totals: statsTotals{Arrived: 1000, Opened: 100}, Before: &statsTotals{Opened: 200},
		Five: statsFive{Chosen: 100, Opened: 20}, Sources: statsSources{All: 20, Never: 5, Broken: 2, Top: []statsSource{{Opened: 40}, {Opened: 12}, {Opened: 8}}}}
	v.Week[0][7], v.Week[2][8], v.Week[3][22] = 30, 28, 42
	kinds := func(v *statsView, subjects ...store.Subject) (out []string) {
		for _, i := range insightsOf(v, subjects, 300) {
			if i.Text == "" || strings.Contains(i.Text, "%!") {
				t.Errorf("text %q", i.Text)
			}
			out = append(out, i.Kind)
		}
		return out
	}
	if got := kinds(v, store.Subject{Count: 9, Fresh: 9}, store.Subject{Category: "Tech", Count: 8, Fresh: 4}); !slices.Equal(got, []string{"never", "hours", "subject", "broken", "five_poor", "few", "fewer"}) {
		t.Errorf("noticed %v", got)
	}
	if i := insightsOf(v, nil, 300); i[1].From != 7 || i[1].Until != 9 || i[1].Percent != 58 || i[0].Percent != 30 {
		t.Errorf("%+v", i[:2])
	}
	// Little to count is nothing to say.
	if got := kinds(&statsView{Totals: statsTotals{Arrived: 9, Opened: 3}}); got != nil {
		t.Errorf("noticed %v", got)
	}
}
