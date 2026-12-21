package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	var patched []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer otr_test" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":{"code":"token","message":"This token is not valid any more."}}`)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/status":
			_, _ = io.WriteString(w, `{"me":{"name":"Ada","email":"a@example.com","role":"owner"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("q") == "sqlite db" && r.URL.Query().Get("show") == "all":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite","read":false}]}`)
		case r.URL.Path == "/api/v1/items/7" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"item":{"id":7,"source":"News","title":"Why SQLite","url":"https://x/7","published":"2026-12-20T10:00:00Z","content":"<p>One file.</p><p>Two.</p>"}}`)
		case r.URL.Path == "/api/v1/edition":
			_, _ = io.WriteString(w, `{"since":"2026-12-19T12:00:00Z","stories":[{"story":3,"lead":{"id":8,"source":"Wire","title":"Rates cut"},"also":[{"id":9,"source":"Daily","title":"Bank cuts rates"}],"sources":2}],"more":4}`)
		case r.URL.Path == "/api/v1/edition/done":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/watchers" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"watchers":[{"id":"w1","name":"SQLite","words":"sqlite","new":3}]}`)
		case r.URL.Path == "/api/v1/watchers" && r.Method == "POST":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"watcher":{"id":"w2","name":"go release"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("watcher") == "w1" && r.URL.Query().Get("new") == "1":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite"}]}`)
		case r.URL.Path == "/api/v1/watchers/w1/seen":
			patched = append(patched, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/today/ideas":
			_, _ = io.WriteString(w, `{"proposals":[{"key":"source:s1:-1","kind":"source","source":"News","count":2},{"key":"rule:funding","kind":"rule","word":"funding","count":2}]}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/today/ideas/"):
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"applied":3}`)
		case r.URL.Path == "/api/v1/today/prompt/draft":
			_, _ = io.WriteString(w, `{"prompt":"More databases."}`)
		case r.URL.Path == "/api/v1/today" && r.Method == "GET", r.URL.Path == "/api/v1/today/again", strings.HasPrefix(r.URL.Path, "/api/v1/today/feedback/"):
			if r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/api/v1/today/feedback/") {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, r.URL.Path+" "+string(raw))
			}
			_, _ = io.WriteString(w, `{"picks":[{"id":7,"source":"News","title":"Why SQLite","why":"Ne parlano 3 delle tue fonti"}],"by":"rules"}`)
		case r.URL.Path == "/api/v1/today/prompt" || (r.URL.Path == "/api/v1/today" && r.Method == "PUT") || (r.URL.Path == "/api/v1/memory" && r.Method == "POST"):
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.Method+" "+r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"prompt":"databases","ai":true,"kept":{"id":4,"category":"Tech"}}`)
		case r.URL.Path == "/api/v1/memory" && r.URL.Query().Get("category") == "Tech":
			_, _ = io.WriteString(w, `{"kept":[{"id":4,"title":"Why SQLite","source":"News","category":"Tech","markCount":2}]}`)
		case r.URL.Path == "/api/v1/memory/4" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"kept":{"id":4,"title":"Why SQLite","source":"News","category":"Tech","note":"for the talk","content":"<p>One file.</p>","marks":[{"quote":"One file","note":"cite"}]}}`)
		case r.URL.Path == "/api/v1/memory/4/related":
			_, _ = io.WriteString(w, `{"related":[{"id":5,"title":"Postgres too"}],"echoes":[{"kept":{"id":4,"title":"Why SQLite"},"item":{"id":9,"title":"SQLite 4","source":"News"}}]}`)
		case r.URL.Path == "/api/v1/memory/ask":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.Method+" "+r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"subject":"sqlite","kept":[{"id":4,"title":"Why SQLite","source":"News","category":"Tech","keptAt":"2026-12-01T10:00:00Z"}],"quotes":[{"quote":"One file","note":"cite","title":"Why SQLite","keptId":4}],"counts":{"kept":1,"quotes":1,"notes":1},"first":"2026-12-01T10:00:00Z","last":"2026-12-01T10:00:00Z","fresh":[{"id":9,"title":"SQLite 4","source":"News"}],"answer":"One file [1].","cited":[{"n":1,"id":4,"title":"Why SQLite","source":"News"}]}`)
		case r.URL.Path == "/api/v1/memory/echoes":
			_, _ = io.WriteString(w, `{"echoes":[{"kept":{"id":4,"title":"Why SQLite"},"item":{"id":9,"title":"SQLite 4","source":"News"}}]}`)
		case r.URL.Path == "/api/v1/today/how" || r.URL.Path == "/api/v1/today/signals":
			if r.Method == "PUT" {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, r.URL.Path+" "+string(raw))
			}
			_, _ = io.WriteString(w, `{"signals":[{"kind":"covered","weight":1.5},{"kind":"recent","weight":0}],"learned":[{"source":"News","weight":1,"more":2,"less":0}],"prompt":"","ai":false}`)
		case r.URL.Path == "/api/v1/sources" || r.URL.Path == "/api/v1/sources/bulk":
			if r.Method == "POST" {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, r.URL.Path+" "+string(raw))
			}
			_, _ = io.WriteString(w, `{"sources":[{"id":"s1","name":"News","folder":"Notizie","care":"never","weeks":[1,2,3,4,5,6,7,9],"articles30":30,"opened30":0,"weight":-1},{"id":"s2","name":"Blog","folder":"","weeks":[0,0,0,0,0,0,0,1],"articles30":2,"opened30":2,"weight":0,"care":"loved"}],"care":{"all":2,"folders":1,"groups":{"broken":0,"quiet":0,"never":1,"loved":1},"week":{"articles":10,"opened":2,"few":1}}}`)
		case r.URL.Path == "/api/v1/sources/preview":
			_, _ = io.WriteString(w, `{"preview":{"url":"https://c.test/feed","title":"Ocean Daily","perDay":2.4,"minutes":3,"articles":[{"title":"Whales sing","published":"2026-12-21T10:00:00Z"}],"folder":"Natura","alike":["Whale Notes"],"cites":[{"site":"example.org","times":6}],"following":false}}`)
		case r.URL.Path == "/api/v1/memory/order":
			_, _ = io.WriteString(w, `{"placed":2,"unplaced":1}`)
		case r.URL.Path == "/api/v1/memory/categories":
			_, _ = io.WriteString(w, `{"categories":[{"path":"Tech","n":1}],"unplaced":2}`)
		case r.URL.Path == "/api/v1/opentodo" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"linked":true,"url":"https://todo.test","account":"Ada","sent":3,"open":1,"choices":{"moments":["later"],"shape":"each","link":"read","projectName":"Da leggere","back":true,"forth":true,"labels":[]},"passages":[{"item":7,"title":"Why SQLite","kind":"opentodo","at":"2026-12-21T10:00:00Z"}]}`)
		case r.URL.Path == "/api/v1/opentodo/choices":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.Method+" "+r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{}`)
		case r.URL.Path == "/api/v1/opentodo/sync":
			_, _ = io.WriteString(w, `{"sent":2,"doneHere":1,"doneThere":0}`)
		case r.URL.Path == "/api/v1/items/7/opentodo":
			_, _ = io.WriteString(w, `{"sent":true,"task":"https://todo.test/task/t1"}`)
		case r.Method == "PATCH":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("OTR_URL", "")
	t.Setenv("OTR_TOKEN", "")

	do := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := run(t.Context(), args, &out)
		return out.String(), err
	}
	if _, err := do("list"); err == nil || !strings.Contains(err.Error(), "otr login") {
		t.Fatalf("not signed in: %v", err)
	}
	if _, err := do("login", srv.URL, "otr_wrong"); err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Fatalf("wrong token: %v", err)
	}
	out, err := do("login", srv.URL+"/some/page", "otr_test")
	if err != nil || !strings.Contains(out, "Ada") {
		t.Fatalf("login: %q %v", out, err)
	}
	p, _ := configPath()
	if st, err := os.Stat(p); err != nil || st.Mode().Perm() != 0o600 || filepath.Base(filepath.Dir(p)) != "otr" {
		t.Fatalf("config %v %v", st, err)
	}

	if out, err := do("list", "sqlite", "db"); err != nil || !strings.Contains(out, "7") || !strings.Contains(out, "Why SQLite") {
		t.Fatalf("list: %q %v", out, err)
	}
	if out, err := do("read", "7"); err != nil || !strings.Contains(out, "One file.\nTwo.") || !strings.Contains(out, "20 December 2026") {
		t.Fatalf("read: %q %v", out, err)
	}
	if _, err := do("mark", "7", "8", "-unread"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(patched, ";") != `/api/v1/items/7 {"read":false};/api/v1/items/8 {"read":false}` {
		t.Fatalf("patched %v", patched)
	}
	if out, err := do("edition"); err != nil || !strings.Contains(out, "Rates cut  (2 sources)") || !strings.Contains(out, "And 4 more") {
		t.Fatalf("edition: %q %v", out, err)
	}
	patched = nil
	if out, err := do("edition", "-done"); err != nil || !strings.Contains(out, "2 articles") || strings.Join(patched, ";") != `/api/v1/edition/done {"ids":[8,9]}` {
		t.Fatalf("edition -done: %q %v %v", out, err, patched)
	}
	if out, err := do("watch"); err != nil || !strings.Contains(out, "w1  3 new  SQLite") {
		t.Fatalf("watch: %q %v", out, err)
	}
	patched = nil
	if out, err := do("watch", "go", "release"); err != nil || !strings.Contains(out, `Watching "go release"`) || patched[0] != `/api/v1/watchers {"words":"go release"}` {
		t.Fatalf("watch words: %q %v %v", out, err, patched)
	}
	patched = nil
	if out, err := do("watch", "-news", "w1"); err != nil || !strings.Contains(out, "Why SQLite") || strings.Join(patched, ";") != "/api/v1/watchers/w1/seen" {
		t.Fatalf("watch -news: %q %v %v", out, err, patched)
	}
	if out, err := do("today"); err != nil || !strings.Contains(out, "Why SQLite  Ne parlano 3") || !strings.Contains(out, "your signals") {
		t.Fatalf("today: %q %v", out, err)
	}
	if out, err := do("today", "-again"); err != nil || !strings.Contains(out, "Why SQLite") {
		t.Fatalf("today -again: %q %v", out, err)
	}
	patched = nil
	if out, err := do("today", "-prompt", "databases"); err != nil || !strings.Contains(out, "-again") || patched[0] != `PUT /api/v1/today/prompt {"prompt":"databases"}` {
		t.Fatalf("today -prompt: %q %v %v", out, err, patched)
	}
	patched = nil
	if _, err := do("today", "-pick", "7:on SQLite", "-pick", "9"); err != nil || patched[0] != `PUT /api/v1/today {"picks":[{"id":7,"why":"on SQLite"},{"id":9,"why":""}]}` {
		t.Fatalf("today -pick: %v %v", err, patched)
	}
	patched = nil
	if _, err := do("today", "-less", "7"); err != nil || patched[0] != `/api/v1/today/feedback/7 {"more":false}` {
		t.Fatalf("today -less: %v %v", err, patched)
	}
	if out, err := do("today", "-proposals"); err != nil || !strings.Contains(out, "fewer from News") || !strings.Contains(out, `"funding" in the title`) {
		t.Fatalf("today -proposals: %q %v", out, err)
	}
	patched = nil
	if out, err := do("today", "-accept", "rule:funding"); err != nil || !strings.Contains(out, "3 unread") || patched[0] != `/api/v1/today/ideas/rule:funding {"accept":true}` {
		t.Fatalf("today -accept: %q %v %v", out, err, patched)
	}
	if out, err := do("today", "-draft"); err != nil || !strings.Contains(out, "More databases.") {
		t.Fatalf("today -draft: %q %v", out, err)
	}
	patched = nil
	if out, err := do("keep", "7", "-category", "Tech"); err != nil || !strings.Contains(out, "7 kept as 4 (Tech)") || patched[0] != `POST /api/v1/memory {"category":"Tech","itemId":7}` {
		t.Fatalf("keep: %q %v %v", out, err, patched)
	}
	if out, err := do("memory", "-category", "Tech"); err != nil || !strings.Contains(out, "Why SQLite  2 highlights") {
		t.Fatalf("memory: %q %v", out, err)
	}
	if out, err := do("kept", "4"); err != nil || !strings.Contains(out, "“One file”\n    cite") || !strings.Contains(out, "Note: for the talk") {
		t.Fatalf("kept: %q %v", out, err)
	}
	if out, err := do("kept", "4"); err != nil || !strings.Contains(out, "Related in your memory:\n  5  Postgres too") || !strings.Contains(out, "New about it:\n  9  SQLite 4 · News") {
		t.Fatalf("kept related: %q %v", out, err)
	}
	patched = nil
	if out, err := do("today", "-weigh", "covered=1.5, recent=0"); err != nil || !strings.Contains(out, "covered  1.5") || !strings.Contains(out, "News: weight +1, 2 more") || patched[0] != `/api/v1/today/signals {"covered":1.5,"recent":0}` {
		t.Fatalf("today -weigh: %q %v %v", out, err, patched)
	}
	if out, err := do("opentodo"); err != nil || !strings.Contains(out, "Linked to https://todo.test as Ada. 3 sent, 1 open.") || !strings.Contains(out, "in Da leggere") || !strings.Contains(out, "opentodo  7  Why SQLite") {
		t.Fatalf("opentodo: %q %v", out, err)
	}
	if out, err := do("opentodo", "-sync"); err != nil || !strings.Contains(out, "2 sent, 1 read here") {
		t.Fatalf("opentodo -sync: %q %v", out, err)
	}
	if out, err := do("opentodo", "7"); err != nil || !strings.Contains(out, "7: https://todo.test/task/t1") {
		t.Fatalf("opentodo ID: %q %v", out, err)
	}
	patched = nil
	if _, err := do("opentodo", "-shape", "day", "-moments", "later,five", "-forth=false"); err != nil || len(patched) != 1 ||
		!strings.Contains(patched[0], `"shape":"day"`) || !strings.Contains(patched[0], `"moments":["later","five"]`) || !strings.Contains(patched[0], `"forth":false`) || !strings.Contains(patched[0], `"back":true`) {
		t.Fatalf("opentodo choices: %v %v", err, patched)
	}
	if _, err := do("today", "-weigh", "covered"); err == nil {
		t.Fatal("a weight without a value")
	}
	if out, err := do("sources", "-care", "never"); err != nil || !strings.Contains(out, "2 sources in 1 folders. Last week: 10 articles, 2 opened, 80% of them from 1 sources.") || !strings.Contains(out, "s1  never") || strings.Contains(out, "Blog") {
		t.Fatalf("sources: %q %v", out, err)
	}
	patched = nil
	if _, err := do("sources", "s1", "s2", "-weight", "-2"); err != nil || patched[0] != `/api/v1/sources/bulk {"every":null,"folder":null,"ids":["s1","s2"],"unfollow":false,"weight":-2}` {
		t.Fatalf("sources -weight: %v %v", err, patched)
	}
	if _, err := do("sources", "-unfollow"); err == nil {
		t.Fatal("unfollow without ids")
	}
	if out, err := do("preview", "c.test"); err != nil || !strings.Contains(out, "About 2.4 articles a day, 3 min each.") || !strings.Contains(out, "Fits in Natura, with Whale Notes.") || !strings.Contains(out, "otr add https://c.test/feed") {
		t.Fatalf("preview: %q %v", out, err)
	}
	if out, err := do("order"); err != nil || out != "2 placed; 1 not placed yet.\n" {
		t.Fatalf("order: %q %v", out, err)
	}
	if out, err := do("echoes"); err != nil || !strings.Contains(out, `follows up 4 "Why SQLite"`) {
		t.Fatalf("echoes: %q %v", out, err)
	}
	patched = nil
	if out, err := do("know", "-ai", "sqlite"); err != nil || !strings.Contains(out, `About "sqlite" you kept 1, with 1 highlights and 1 notes`) || !strings.Contains(out, "[1] Why SQLite · News (otr kept 4)") || !strings.Contains(out, "“One file” (Why SQLite)") || !strings.Contains(out, "9  SQLite 4 · News") || !strings.Contains(patched[0], `"answer":true`) {
		t.Fatalf("know: %q %v %v", out, err, patched)
	}
	if _, err := do("know"); err == nil {
		t.Fatal("know without a subject")
	}
	if out, err := do("categories"); err != nil || !strings.Contains(out, "1  Tech") || !strings.Contains(out, "2  (not placed") {
		t.Fatalf("categories: %q %v", out, err)
	}
	patched = nil
	if _, err := do("place", "4", "-category", "Science"); err != nil || patched[0] != `/api/v1/memory/4 {"category":"Science"}` {
		t.Fatalf("place: %v %v", err, patched)
	}
	if _, err := do("mark", "seven"); err == nil {
		t.Fatal("a word taken as an id")
	}
	out, err = do("mcp")
	var snippet map[string]any
	if err != nil || json.Unmarshal([]byte(out[:strings.Index(out, "\n\n")]), &snippet) != nil || !strings.Contains(out, srv.URL+"/mcp") {
		t.Fatalf("mcp: %q %v", out, err)
	}
	if out, err := do("version"); err != nil || out != "dev\n" {
		t.Fatalf("version: %q %v", out, err)
	}
	if _, err := do("nothing"); err == nil {
		t.Fatal("an unknown command")
	}
}
