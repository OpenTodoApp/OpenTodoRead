package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What fills the time best: whole pieces first, one from a source, and a part of what is long when little else is there.
func TestFill(t *testing.T) {
	one := func(id int64, minutes int, worth float64, group string, long bool) piece {
		why := whyNew
		if worth == 3 {
			why = whyBegun
		}
		return piece{item: &store.Item{ID: id}, Minutes: minutes, worth: worth, group: group, Long: long, Why: why}
	}
	for _, c := range []struct {
		name    string
		minutes int
		list    []piece
		want    string
	}{
		{"begun first, then what fits", 15, []piece{one(1, 9, 1.8, "a", false), one(2, 4, 1.7, "b", false), one(3, 6, 3, "3", true), one(4, 30, 2, "c", false)}, "3:6 1:9"},
		{"one from a source", 20, []piece{one(1, 9, 1.8, "a", false), one(2, 8, 1.7, "a", false), one(3, 7, 1, "b", false)}, "1:9 3:7"},
		{"part of what is long", 20, []piece{one(1, 50, 3, "1", true)}, "1:20/50"},
		{"a part only of what is long", 20, []piece{one(1, 50, 3, "1", false)}, ""},
		{"a part after what is whole", 20, []piece{one(1, 50, 1.6, "a", true), one(2, 12, 2.6, "2", true)}, "2:12 1:8/50"},
		{"no scrap of a part", 15, []piece{one(1, 50, 1.6, "a", true), one(2, 12, 2.6, "2", true)}, "2:12"},
		{"nothing", 15, nil, ""},
	} {
		var got []string
		for _, p := range fill(c.list, c.minutes) {
			s := fmt.Sprintf("%d:%d", p.item.ID, p.Minutes)
			if p.Of > 0 {
				s += fmt.Sprintf("/%d", p.Of)
			}
			got = append(got, s)
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %v, not %s", c.name, got, c.want)
		}
	}
	// An hour of a full server is chosen at once.
	var many []piece
	for i := range 200 {
		many = append(many, one(int64(i), 1+i%40, 1+float64(i%17)/10, fmt.Sprint(i%90), i%3 == 0))
	}
	start := time.Now()
	if got := takes(fill(many, 180)); got > 180 || got < 170 {
		t.Errorf("%d minutes of 180", got)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("took %s", d)
	}
}

func TestSitting(t *testing.T) {
	text := func(minutes int) string { return "<p>" + strings.Repeat("words ", minutes*230+10) + "</p>" }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pod" {
			fmt.Fprint(w, `<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Pod</title>
			<item><title>Long talk</title><guid>e1</guid><description>Notes.</description><itunes:duration>3600</itunes:duration><enclosure url="/1.mp3" type="audio/mpeg" length="1"/></item></channel></rss>`)
			return
		}
		n := strings.TrimPrefix(r.URL.Path, "/")
		var minutes int
		_, _ = fmt.Sscan(n, &minutes)
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>S%[1]s</title><item><title>A%[1]s</title><guid>a</guid><description><![CDATA[%[2]s]]></description></item></channel></rss>`, n, text(minutes))
	}))
	t.Cleanup(srv.Close)
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/sitting?minutes=15", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	for _, at := range []string{"/4", "/9", "/12", "/30", "/pod"} {
		id := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": srv.URL + at})["source"].(map[string]any)["id"].(string)
		b.must(200, "POST", "/api/v1/sources/"+id+"/refresh", nil)
	}
	ids := map[string]int64{}
	for _, show := range []string{"all", "episodes"} {
		for _, it := range b.must(200, "GET", "/api/v1/items?show="+show, nil)["items"].([]any) {
			it := it.(map[string]any)
			ids[it["title"].(string)] = int64(it["id"].(float64))
		}
	}
	ask := func(q string) (got []string) {
		t.Helper()
		sum := 0
		r := b.must(200, "GET", "/api/v1/sitting?"+q, nil)
		for _, p := range r["pieces"].([]any) {
			p := p.(map[string]any)
			sum += int(p["minutes"].(float64))
			got = append(got, fmt.Sprintf("%s %s %v", p["as"], p["item"].(map[string]any)["title"], p["minutes"]))
		}
		if sum != int(r["takes"].(float64)) || sum > int(r["minutes"].(float64)) {
			t.Errorf("%s: %d minutes: %v", q, sum, r)
		}
		return got
	}
	is := func(q string, want ...string) {
		t.Helper()
		if got := ask(q); !slices.Equal(got, want) {
			t.Errorf("%s: %q, not %q", q, got, want)
		}
	}
	patch := func(title string, change map[string]any) {
		t.Helper()
		b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%d", ids[title]), change)
	}

	// The one of 12 minutes, left at its half, comes first and takes what is left of it.
	patch("A12", map[string]any{"state": "started"})
	patch("A12", map[string]any{"place": 6 * 230 * 6})
	got := ask("minutes=15&for=read")
	if len(got) != 2 || !strings.HasPrefix(got[0], "read A12 ") || got[1] != "read A9 9" && got[1] != "read A4 4" {
		t.Errorf("15 minutes to read: %q", got)
	}
	// An hour's episode gives a part, from where it was left; faster, more of it.
	patch("Long talk", map[string]any{"position": 600})
	is("minutes=20&for=listen", "listen Long talk 20")
	if p := b.must(200, "GET", "/api/v1/sitting?minutes=20&for=listen&speed=2", nil)["pieces"].([]any)[0].(map[string]any); p["of"] != 25.0 || p["why"] != "begun" {
		t.Errorf("at twice the speed: %v", p)
	}
	is("minutes=30&for=listen&speed=2", "listen Long talk 25")
	// Reading first, then listening.
	if got := ask("minutes=30"); len(got) < 2 || !strings.HasPrefix(got[0], "read ") || got[len(got)-1][:7] != "listen " {
		t.Errorf("both: %q", got)
	}
	// What is read, or put off until another day, is not there.
	patch("A12", map[string]any{"read": true})
	patch("A9", map[string]any{"later": s.Now().Add(48 * time.Hour).Format(time.RFC3339)})
	is("minutes=15&for=read", "read A4 4")
	is("minutes=5&for=listen&voice=true&speed=3", "listen Long talk 5")
	// Heard, an article by a voice is all there is to hear.
	patch("Long talk", map[string]any{"read": true})
	is("minutes=20&for=listen")
	if got := ask("minutes=20&for=listen&voice=true"); len(got) != 1 || !strings.HasPrefix(got[0], "listen A4") {
		t.Errorf("by a voice: %q", got)
	}
	for _, bad := range []string{"", "minutes=3", "minutes=181", "minutes=15&for=dance", "minutes=15&speed=9", "minutes=15&speed=NaN"} {
		b.must(400, "GET", "/api/v1/sitting?"+bad, nil)
	}

	token := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "agent"})["secret"].(string)
	out, isBad := tool(t, &browser{t: t, s: s, token: token}, "prepare_sitting", map[string]any{"minutes": 15})
	if isBad || !strings.Contains(fmt.Sprint(out), "A4") {
		t.Errorf("prepare_sitting: %v", out)
	}
}
