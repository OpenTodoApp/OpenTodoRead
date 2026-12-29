package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// threePapers follows three sources in two folders that all carry one piece of news, each an hour after the other, and
// each an article of its own.
func threePapers(t *testing.T, s *Server) (b *browser, sources map[string]string) {
	b = &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	sources = map[string]string{}
	at := s.Now().Add(-6 * time.Hour)
	for i, p := range []struct{ name, folder, title, text, own string }{
		{"Daily", "News", "SQLite 3.50 released with faster JSON functions", "The SQLite team released version 3.50, with faster JSON functions and a new query planner for large databases.", "Crows remember human faces for years"},
		{"Weekly", "News", "New SQLite release speeds up JSON", "SQLite 3.50 is out: JSON functions are faster and the query planner handles large databases better.", "The ocean floor mapped deeper than ever"},
		{"Hourly", "Tech", "SQLite 3.50 is out with faster JSON", "The new release of SQLite, 3.50, makes JSON functions faster and plans queries on large databases better.", "A chess engine in two kilobytes"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			when := at.Add(time.Duration(i) * time.Hour).Format(time.RFC1123Z)
			fmt.Fprintf(w, `<rss version="2.0"><channel><title>%[1]s</title><item><title>%[2]s</title><guid>%[1]s-news</guid><pubDate>%[5]s</pubDate><description>%[3]s</description></item>
				<item><title>%[4]s</title><guid>%[1]s-own</guid><pubDate>%[5]s</pubDate><description>%[4]s.</description></item></channel></rss>`, p.name, p.title, p.text, p.own, when)
		}))
		t.Cleanup(srv.Close)
		src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": srv.URL, "folder": p.folder})["source"].(map[string]any)
		sources[p.name] = src["id"].(string)
	}
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	return b, sources
}

// rows are the sources of the rows about SQLite of a list, each with those of its versions.
func rows(b *browser, query string) (news []string, all []map[string]any) {
	for _, x := range b.must(200, "GET", "/api/v1/items"+query, nil)["items"].([]any) {
		it := x.(map[string]any)
		all = append(all, it)
		if !about(it["title"].(string)) {
			continue
		}
		row := it["source"].(string)
		if versions, ok := it["versions"].([]any); ok {
			for _, v := range versions {
				row += " " + v.(map[string]any)["source"].(string)
			}
		}
		news = append(news, row)
	}
	return news, all
}

func about(title string) bool {
	return title == "SQLite 3.50 released with faster JSON functions" || title == "New SQLite release speeds up JSON" || title == "SQLite 3.50 is out with faster JSON"
}

func TestEachNewsOnce(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b, sources := threePapers(t, s)
	expect := func(what, query string, want ...string) []map[string]any {
		t.Helper()
		got, all := rows(b, query)
		if !slices.Equal(got, want) {
			t.Errorf("%s: rows %q, not %q", what, got, want)
		}
		return all
	}
	unread := func() (n int) {
		for _, x := range b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any) {
			n += int(x.(map[string]any)["unread"].(float64))
		}
		return n
	}

	// The newest has the row, with the others under it; the first when the list starts from the oldest.
	all := expect("unread", "", "Hourly Weekly Daily")
	if len(all) != 4 || unread() != 6 {
		t.Fatalf("%d rows and %d unread, of three sources with two articles each", len(all), unread())
	}
	expect("from the oldest", "?order=oldest", "Daily Hourly Weekly")
	expect("a search", "?show=all&q=sqlite", "Hourly Weekly Daily")
	expect("a folder", "?folder=News", "Weekly Hourly Daily")
	expect("a source", "?source="+sources["Daily"], "Daily Hourly Weekly")

	// A page at a time, each row comes once.
	seen, next := 0, ""
	for page := "?limit=1"; page != ""; page = next {
		body := b.must(200, "GET", "/api/v1/items"+page, nil)
		seen += len(body["items"].([]any))
		next = ""
		if n, ok := body["next"].(string); ok {
			next = "?limit=1&before=" + n
		}
	}
	if seen != 4 {
		t.Errorf("%d rows over the pages", seen)
	}

	// Reading one version is knowing the news: the others do not come back, in any list, and are not counted.
	var id float64
	for _, it := range all {
		if it["source"] == "Hourly" && about(it["title"].(string)) {
			id = it["versions"].([]any)[1].(map[string]any)["id"].(float64)
		}
	}
	item := fmt.Sprintf("/api/v1/items/%.0f", id)
	b.must(204, "PATCH", item, map[string]any{"read": true})
	expect("unread, once read", "")
	expect("another folder, once read", "?folder=Tech")
	expect("all, once read", "?show=all", "Daily Hourly Weekly")
	if n := unread(); n != 3 {
		t.Errorf("%d unread once the news is read", n)
	}
	// Taken back, the news is as new as before.
	b.must(204, "PATCH", item, map[string]any{"state": "new"})
	expect("unread, taken back", "", "Hourly Weekly Daily")
	// Put off, it waits there and nowhere else.
	b.must(204, "PATCH", item, map[string]any{"later": "someday"})
	expect("unread, put off", "")
	expect("later", "?show=later", "Daily Hourly Weekly")
	b.must(204, "PATCH", item, map[string]any{"state": "new"})

	// What a rule marks read was seen by nobody: the news stays, with a version less to have the row.
	b.must(201, "POST", "/api/v1/rules", map[string]any{"when": []any{map[string]any{"field": "source", "values": []string{sources["Hourly"]}}}, "then": []any{map[string]any{"do": "read"}}})
	expect("unread, after a rule", "", "Weekly Hourly Daily")

	// Marked by their ids, as a program does, the articles take their versions with them.
	for _, it := range func() []map[string]any { _, all := rows(b, ""); return all }() {
		b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": []any{it["id"]}})
	}
	if _, left := rows(b, ""); len(left) != 0 {
		t.Errorf("left unread: %v", left)
	}
}

func TestEveryArticleOnItsRow(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b, _ := threePapers(t, s)
	if on := b.must(200, "GET", "/api/v1/appearance", nil)["newsOnce"]; on != true {
		t.Fatalf("each news once is %v at first", on)
	}
	b.must(200, "PATCH", "/api/v1/appearance", map[string]any{"newsOnce": false})
	news, all := rows(b, "")
	if fmt.Sprint(news) != "[Hourly Weekly Daily]" || len(news) != 3 || len(all) != 6 {
		t.Errorf("rows %q of %d", news, len(all))
	}
}

// The five have one version of a news, and none of the others comes after them.
func TestTheFiveHaveANewsOnce(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b, _ := threePapers(t, s)
	today := b.must(200, "GET", "/api/v1/today", nil)
	n := 0
	for _, list := range []string{"picks", "upcoming"} {
		for _, x := range today[list].([]any) {
			if about(x.(map[string]any)["title"].(string)) {
				n++
			}
		}
	}
	if n != 1 {
		t.Errorf("the news is there %d times: %v", n, today)
	}
	// Refused in one version, it does not come back in another.
	var id float64
	for _, x := range today["picks"].([]any) {
		if it := x.(map[string]any); about(it["title"].(string)) {
			id = it["id"].(float64)
		}
	}
	// Under To read in another version, it does not stand below the five a second time.
	for _, x := range today["picks"].([]any) {
		if it := x.(map[string]any); it["id"] == id {
			other := it["versions"].([]any)[0].(map[string]any)["id"].(float64)
			b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%.0f", other), map[string]any{"later": "someday"})
			if w := b.must(200, "GET", "/api/v1/today", nil)["waiting"]; w != nil {
				t.Errorf("the news waits below itself: %v", w)
			}
			b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%.0f", other), map[string]any{"state": "new", "later": ""})
		}
	}
	all, err := s.candidates(t.Context(), "en")
	if err != nil || len(all) != 4 {
		t.Fatalf("%d candidates, %v", len(all), err)
	}
	b.must(200, "POST", fmt.Sprintf("/api/v1/today/feedback/%.0f", id), map[string]any{"more": false})
	if all, err = s.candidates(t.Context(), "en"); err != nil || len(all) != 3 {
		t.Errorf("%d candidates after refusing the news, %v", len(all), err)
	}
}

// An article joins a story only when it is on the same news as half of it, and vectors alone do not say so.
func TestSameNews(t *testing.T) {
	for _, c := range []struct {
		vectors    float32
		one, other string
		want       bool
	}{
		{0.63, "Putin admits Russian missile crossed into Finland", "Putin admits Russian cruise missile entered Finnish airspace", true},
		{0.79, "How to get started with the new iPhone you got for Christmas", "Got a new iPhone? How to get free temporary iCloud storage", false},
		{0.45, "Everything we know about the US attack on Cuba", "Trump claims Cuba posed a threat as he defends airstrikes", false},
		{0.93, "", "", true},
	} {
		if _, got := sameNews(c.vectors, 0.75, embed.TitleOf(c.one), embed.TitleOf(c.other)); got != c.want {
			t.Errorf("%q and %q at %.2f: %v", c.one, c.other, c.vectors, got)
		}
	}
}
