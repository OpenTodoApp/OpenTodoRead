package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/skills"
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
			_, _ = io.WriteString(w, `{"me":{"name":"Ada","email":"a@example.com"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("q") == "sqlite db" && r.URL.Query().Get("show") == "all":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite","read":false}]}`)
		case r.URL.Path == "/api/v1/items/months" && r.URL.Query().Get("folder") == "Sea":
			_, _ = io.WriteString(w, `{"months":[{"month":"2026-12","articles":4},{"month":"2026-03","articles":31}]}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("month") == "2026-03":
			_, _ = io.WriteString(w, `{"items":[{"id":31,"title":"The first ferry","source":"Quay"}]}`)
		case r.URL.Path == "/api/v1/items/7" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"item":{"id":7,"source":"News","title":"Why SQLite","url":"https://x/7","published":"2026-12-20T10:00:00Z","place":11,"content":"<p>One file.</p><p>Two.</p>"}}`)
		case r.URL.Path == "/api/v1/items/7/changes":
			_, _ = io.WriteString(w, `{"versions":[{"id":1}],"from":1,"paragraphs":[{"same":2,"parts":[{"text":"Ten","change":"removed"},{"text":"Twelve","change":"added"},{"text":" files."}]}]}`)
		case r.URL.Path == "/api/v1/items/11/changes":
			_, _ = io.WriteString(w, `{"versions":[],"paragraphs":[]}`)
		case r.URL.Path == "/api/v1/items/11":
			_, _ = io.WriteString(w, `{"item":{"id":11,"title":"Cut","page":"wanted","content":"<p>Two lines […]</p>"}}`)
		case r.URL.Path == "/api/v1/items/11/page" && r.Method == "POST":
			_, _ = io.WriteString(w, `{"item":{"id":11,"title":"Cut","page":"read","content":"<p>All of it.</p>"}}`)
		case r.URL.Path == "/api/v1/items/11/page" && r.Method == "DELETE":
			_, _ = io.WriteString(w, `{"item":{"id":11,"title":"Cut","content":"<p>From the feed.</p>"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("show") == "episodes":
			_, _ = io.WriteString(w, `{"items":[{"id":13,"source":"Pod","title":"The new one","duration":1500}]}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("show") == "listening":
			_, _ = io.WriteString(w, `{"items":[{"id":12,"source":"Pod","title":"The long one","position":3723,"duration":5000}]}`)
		case r.URL.Path == "/api/v1/items/12/transcript" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"state":"none","seconds":5000,"by":"whisper","host":"home:8000"}`)
		case r.URL.Path == "/api/v1/items/12/transcript" && r.Method == "POST":
			_, _ = io.WriteString(w, `{"state":"writing","done":720,"seconds":5000,"by":"whisper","host":"home:8000"}`)
		case r.URL.Path == "/api/v1/items/7/sound" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"state":"none","seconds":600,"characters":9000,"by":"tts","voice":"alba","host":"home"}`)
		case r.URL.Path == "/api/v1/items/7/sound" && r.Method == "POST":
			_, _ = io.WriteString(w, `{"state":"making","seconds":600,"done":120,"by":"tts","voice":"alba","host":"home"}`)
		case r.URL.Path == "/api/v1/items/13/transcript":
			_, _ = io.WriteString(w, `{"state":"none"}`)
		case r.URL.Path == "/api/v1/memory/import" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"waiting":1}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/memory/import"):
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+r.Header.Get("Content-Type")+" "+string(raw))
			_, _ = io.WriteString(w, `{"from":"Pocket","found":3,"added":2,"withText":1,"skipped":1,"feed":40,"waiting":1}`)
		case r.URL.Path == "/api/v1/edition":
			_, _ = io.WriteString(w, `{"since":"2026-12-19T12:00:00Z","stories":[{"story":3,"lead":{"id":8,"source":"Wire","title":"Rates cut"},"also":[{"id":9,"source":"Daily","title":"Bank cuts rates"}],"sources":2}],"more":4}`)
		case r.URL.Path == "/api/v1/edition/done":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/mutes" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"mutes":[{"id":"m1","words":"election","until":"2026-12-30T10:00:00Z","hidden":14},{"id":"m2","words":"crypto","hidden":2}]}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/mutes"):
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.Method+" "+r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"mute":{"id":"m3","words":"world cup","hidden":3},"matches":3,"items":[{"id":7,"title":"The final"}],"back":14}`)
		case r.URL.Path == "/api/v1/watchers" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"watchers":[{"id":"w1","name":"SQLite","words":"sqlite","new":3}]}`)
		case r.URL.Path == "/api/v1/watchers" && r.Method == "POST":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"watcher":{"id":"w2","name":"go release"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("watcher") == "w1" && r.URL.Query().Get("new") == "1":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite"}]}`)
		case r.URL.Path == "/api/v1/watchers/w1" && r.Method == "PATCH":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/push":
			_, _ = io.WriteString(w, `{"key":"k","devices":[{"id":"d1","name":"iPhone","allowedAt":"2026-12-23T09:00:00Z"}]}`)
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
			_, _ = io.WriteString(w, `{"picks":[{"id":7,"source":"News","title":"Why SQLite","why":"Ne parlano 3 delle tue fonti"},{"id":8,"source":"News","title":"Old news","why":"","read":true,"skipped":true}],"by":"rules","upcoming":[{"id":9,"source":"News","title":"Go 1.26","why":"Tra i più recenti"}]}`)
		case r.URL.Path == "/api/v1/today/prompt" || (r.URL.Path == "/api/v1/today" && r.Method == "PUT") || (r.URL.Path == "/api/v1/memory" && r.Method == "POST"):
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.Method+" "+r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"prompt":"databases","ai":true,"kept":{"id":4,"category":"Tech"}}`)
		case r.URL.Path == "/api/v1/memory" && r.URL.Query().Get("pages") == "true":
			_, _ = w.Write([]byte(`{"kept": []}`))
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
		case r.URL.Path == "/api/v1/memory/given-back":
			_, _ = io.WriteString(w, `{"marks":[{"id":1,"quote":"Small lasts","note":"Tell Ada","title":"Why SQLite"}]}`)
		case r.URL.Path == "/api/v1/explore":
			_, _ = io.WriteString(w, `{"unusual":{"id":12,"title":"The lighthouse","source":"Low Tide"},"shelves":[{"folder":"Home","items":[{"id":7,"title":"Bread","source":"Kitchen"}]},{"folder":"","items":[{"id":8,"title":"Loose","source":"Alone"}]}]}`)
		case r.URL.Path == "/api/v1/pins":
			if r.Method == "PUT" {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, string(raw))
			}
			_, _ = io.WriteString(w, `{"pins":[{"kind":"folder","ref":"Home","name":"Home"},{"kind":"watcher","ref":"ab","name":"Harbour"}],"chosen":true}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/queue"):
			_, _ = io.WriteString(w, `{"items":[{"id":9,"title":"Low tide","source":"Pod","duration":1800,"position":600}]}`)
		case r.URL.Path == "/api/v1/halfway":
			_, _ = io.WriteString(w, `{"items":[{"id":12,"title":"The lighthouse","source":"Low Tide","position":3723,"duration":5000},{"id":7,"title":"Bread","source":"Kitchen"}]}`)
		case r.URL.Path == "/api/v1/memory/echoes":
			_, _ = io.WriteString(w, `{"echoes":[{"kept":{"id":4,"title":"Why SQLite"},"item":{"id":9,"title":"SQLite 4","source":"News"}}]}`)
		case r.URL.Path == "/api/v1/today/how" || r.URL.Path == "/api/v1/today/signals":
			if r.Method == "PUT" {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, r.URL.Path+" "+string(raw))
			}
			_, _ = io.WriteString(w, `{"signals":[{"kind":"covered","weight":1.5},{"kind":"recent","weight":0}],"learned":[{"source":"News","weight":1,"more":2,"less":0}],"prompt":"","ai":false}`)
		case r.URL.Path == "/api/v1/sources" || r.URL.Path == "/api/v1/sources/bulk" || r.URL.Path == "/api/v1/sources/follows":
			if r.Method == "POST" {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, r.URL.Path+" "+string(raw))
			}
			_, _ = io.WriteString(w, `{"sources":[{"id":"s1","name":"News","folder":"Notizie","care":"never","weeks":[1,2,3,4,5,6,7,9],"articles30":30,"opened30":0,"weight":-1},{"id":"s2","name":"Blog","folder":"","weeks":[0,0,0,0,0,0,0,1],"articles30":2,"opened30":2,"weight":0,"care":"loved"}],"care":{"all":2,"folders":1,"groups":{"broken":0,"quiet":0,"never":1,"loved":1},"week":{"articles":10,"opened":2,"few":1}}}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/discover"):
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"sites":[{"url":"https://tide.test/feed","title":"Tide","description":"Notes from the quay.","articles":[{"title":"Low water"}],"by":["harbours.test"]}]}`)
		case r.URL.Path == "/api/v1/sources/preview":
			raw, _ := io.ReadAll(r.Body)
			if strings.Contains(string(raw), `"watch"`) {
				_, _ = io.WriteString(w, `{"preview":{"url":"https://shop.test/lamp","title":"Lamp","watch":"price","followed":"price","parts":[{"watch":"price","text":"€49"},{"watch":"page","text":"Lamp\nSold out"}],"following":true}}`)
				return
			}
			if strings.Contains(string(raw), "page.test") {
				_, _ = io.WriteString(w, `{"preview":{"url":"https://page.test/news","title":"Quay","articles":[{"title":"The first ferry"}],"list":"main h2 > a","lists":[{"list":"main h2 > a","count":3,"articles":[{"title":"The first ferry"}]},{"list":"ol > li > a","count":4,"articles":[{"title":"Season tickets"}]}],"following":false}}`)
				return
			}
			_, _ = io.WriteString(w, `{"preview":{"url":"https://c.test/feed","title":"Ocean Daily","perDay":2.4,"minutes":3,"articles":[{"title":"Whales sing","published":"2026-12-21T10:00:00Z"}],"folder":"Natura","alike":["Whale Notes"],"cites":[{"site":"example.org","times":6}],"following":false}}`)
		case r.URL.Path == "/api/v1/atlas" && r.URL.Query().Get("q") == "ann":
			_, _ = io.WriteString(w, `{"names":[{"id":4,"kind":"person","name":"Ann Whale","count":12},{"id":9,"kind":"","name":"Ann","count":2}],"ties":[],"reading":false}`)
		case r.URL.Path == "/api/v1/atlas":
			_, _ = io.WriteString(w, `{"names":[{"id":4,"kind":"person","name":"Ann Whale","count":12}],"ties":[],"reading":true}`)
		case r.URL.Path == "/api/v1/atlas/9" || r.Method == "GET" && r.URL.Path == "/api/v1/atlas/4":
			_, _ = io.WriteString(w, `{"name":{"id":4,"kind":"person","name":"Ann Whale","articles":12,"kept":1,"intro":{"text":"Ann Whale, a sailor, sang.","source":"Ocean Daily"},"beside":[{"id":7,"name":"Pacific"}],"like":[{"id":9,"name":"Ann"}],"marks":[{"quote":"Ann sang","note":"ha","title":"Whales sing"}],"items":[{"id":31,"title":"Whales sing","source":"Ocean Daily","published":"2026-12-21T10:00:00Z","saying":"Ann sang."}],"sources":[{"title":"Ocean Daily","count":9}]}}`)
		case r.URL.Path == "/api/v1/galaxy/themes":
			_, _ = io.WriteString(w, `{"state":"ready","themes":[{"id":4,"parent":-1,"names":["Whales","Ocean"],"articles":12,"unread":5,"kept":1},{"id":9,"parent":4,"names":["Calves"],"articles":8,"unread":2,"kept":0}]}`)
		case r.URL.Path == "/api/v1/galaxy/sources":
			_, _ = io.WriteString(w, `{"state":"ready","sources":[{"id":"s1","name":"Ocean Daily","articles":12,"recent":8,"themes":[{"id":4,"names":["Whales"],"articles":12}],"like":[{"id":"s2","name":"Sea Notes","close":0.9,"themes":[4]}],"same":[{"id":"s2","name":"Sea Notes","articles":6}]}],"leaning":[{"themes":[9],"names":["Calves"],"sources":[{"id":"s1","name":"Ocean Daily"}]},{"themes":[],"collection":"Bread","names":["Bread"],"sources":[]}],"far":[{"id":"space","name":"Space"}]}`)
		case r.URL.Path == "/api/v1/galaxy/close" && r.URL.Query().Get("collection") == "Sea life":
			_, _ = io.WriteString(w, `{"articles":[{"id":33,"title":"Whales rest","source":"Ocean Daily","published":"2026-12-20T10:00:00Z","ties":4}]}`)
		case r.URL.Path == "/api/v1/galaxy/themes/4":
			_, _ = io.WriteString(w, `{"theme":{"id":4,"names":["Whales","Ocean"],"articles":12,"unread":5,"kept":1},"articles":[{"id":31,"title":"Whales sing","source":"Ocean Daily","published":"2026-12-21T10:00:00Z","kept":2}]}`)
		case r.URL.Path == "/api/v1/stats" && r.URL.Query().Get("period") == "7" && r.URL.Query().Get("timezone") == "Europe/Rome":
			_, _ = io.WriteString(w, `{"from":"2026-12-15","to":"2026-12-21","since":"2026-12-18","totals":{"arrived":90,"opened":12,"kept":3,"minutes":40},"before":{"opened":7},"insights":[{"text":"3 sources are never opened."}],"sources":{"all":9,"top":[{"name":"News","arrived":30,"opened":8}]},"asked":{"searches":{"app":4,"cli":1}},"ai":{"tokensIn":1000,"tokensOut":50,"cost":0.42}}`)
		case r.URL.Path == "/api/v1/stats/prices":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.UserAgent()+" "+r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"prices":{}}`)
		case r.URL.Path == "/api/v1/memory/order":
			_, _ = io.WriteString(w, `{"placed":2,"unplaced":1}`)
		case r.URL.Path == "/api/v1/search":
			if r.Method == "PUT" {
				raw, _ := io.ReadAll(r.Body)
				patched = append(patched, r.Method+" "+r.URL.Path+" "+string(raw))
			}
			_, _ = io.WriteString(w, `{"use":"builtin","name":"builtin:multilingual-256","days":365,"articles":{"done":90,"all":120},"kept":{"done":4,"all":4}}`)
		case r.URL.Path == "/api/v1/memory/categories":
			_, _ = io.WriteString(w, `{"categories":[{"path":"Tech","n":1}],"unplaced":2}`)
		case r.URL.Path == "/api/v1/services":
			_, _ = io.WriteString(w, `{"services":[{"name":"notion","connected":true,"account":"Ada's notes","sent":3,"waiting":1,"choices":{"what":"marked","text":false},"refused":[{"id":9,"title":"Odd","why":"too odd"}]},{"name":"folder","connected":false}]}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/services/notion/"):
			body, _ := io.ReadAll(r.Body)
			patched = append(patched, r.Method+" "+r.URL.Path+" "+string(body))
			_, _ = io.WriteString(w, `{"name":"notion","connected":true,"account":"Ada's notes","sent":4,"waiting":0,"choices":{"what":"all","text":true}}`)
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
	if out, err := do("read", "7", "-changes"); err != nil || out != "…\n[-Ten-]{+Twelve+} files.\n" {
		t.Fatalf("read -changes: %v %q", err, out)
	}
	if out, err := do("read", "11", "-changes"); err != nil || !strings.HasPrefix(out, "Nothing changed") {
		t.Fatalf("read -changes of one never edited: %v %q", err, out)
	}
	if out, err := do("read", "7", "-continue"); err != nil || strings.Contains(out, "One file.") || !strings.Contains(out, "\n\nTwo.") {
		t.Fatalf("read -continue: %q %v", out, err)
	}
	if _, err := do("read", "7", "-stopped", "10"); err != nil || strings.Join(patched, ";") != `/api/v1/items/7 {"place":10}` {
		t.Fatalf("read -stopped: %v %v", patched, err)
	}
	patched = nil
	if out, err := do("read", "11"); err != nil || !strings.Contains(out, "All of it.") {
		t.Fatalf("read a cut article: %q %v", out, err)
	}
	if out, err := do("read", "11", "-feed"); err != nil || !strings.Contains(out, "From the feed.") {
		t.Fatalf("read -feed: %q %v", out, err)
	}
	if out, err := do("read", "11", "-page"); err != nil || !strings.Contains(out, "All of it.") {
		t.Fatalf("read -page: %q %v", out, err)
	}
	if _, err := do("read", "11", "-page", "-feed"); err == nil {
		t.Fatal("read -page -feed")
	}
	if _, err := do("mark", "7", "8", "-unread"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(patched, ";") != `/api/v1/items/7 {"read":false};/api/v1/items/8 {"read":false}` {
		t.Fatalf("patched %v", patched)
	}
	if out, err := do("list", "-months", "-folder", "Sea"); err != nil || out != "2026-12  4\n2026-03  31\n" {
		t.Fatalf("list -months: %q %v", out, err)
	}
	if out, err := do("list", "-month", "2026-03"); err != nil || !strings.Contains(out, "The first ferry") {
		t.Fatalf("list -month: %q %v", out, err)
	}
	if out, err := do("listen", "-unread"); err != nil || !strings.Contains(out, "25 min") || !strings.Contains(out, "The new one") {
		t.Fatalf("listen -unread: %q %v", out, err)
	}
	if out, err := do("listen"); err != nil || !strings.Contains(out, "1:02:03") || !strings.Contains(out, "22 min left") {
		t.Fatalf("listen: %q %v", out, err)
	}
	patched = nil
	for _, args := range [][]string{{"listen", "12", "-at", "31:20"}, {"listen", "12", "-at", "0"}, {"listen", "12", "-done"}} {
		if _, err := do(args...); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(patched, ";") != `/api/v1/items/12 {"position":1880};/api/v1/items/12 {"position":0};/api/v1/items/12 {"finished":true}` {
		t.Fatalf("patched %v", patched)
	}
	for _, args := range [][]string{{"listen", "12"}, {"listen", "12", "-at", "soon"}, {"listen", "12", "-at", "1:75"}, {"listen", "12", "-at", "5", "-done"}} {
		if _, err := do(args...); err == nil {
			t.Errorf("%v is accepted", args)
		}
	}
	for _, c := range []struct {
		args []string
		says string
	}{
		{[]string{"transcript", "12"}, "sends the sound of an episode of 83 min to home:8000 (whisper)"},
		{[]string{"transcript", "12", "-write"}, "whisper is writing it: 12 min so far of an episode of 83 min"},
		{[]string{"sound", "7"}, "sends its 9000 characters to home (alba), for about 10 min"},
		{[]string{"sound", "7", "-make"}, "alba is saying it: 2 of about 10 min"},
		{[]string{"transcript", "13"}, "no speech-to-text model is set up"},
	} {
		if out, err := do(c.args...); err != nil || !strings.Contains(out, c.says) {
			t.Fatalf("%v: %q %v", c.args, out, err)
		}
	}
	if _, err := do("transcript", "12", "-write", "-stop"); err == nil {
		t.Error("write and stop together are accepted")
	}
	if out, err := do("edition"); err != nil || !strings.Contains(out, "Rates cut  (2 sources)") || !strings.Contains(out, "And 4 more") {
		t.Fatalf("edition: %q %v", out, err)
	}
	patched = nil
	if out, err := do("edition", "-done"); err != nil || !strings.Contains(out, "2 articles") || strings.Join(patched, ";") != `/api/v1/edition/done {"ids":[8,9]}` {
		t.Fatalf("edition -done: %q %v %v", out, err, patched)
	}
	if out, err := do("mute"); err != nil || !strings.Contains(out, "30 Dec") || !strings.Contains(out, "m2  crypto    until you end it") || !strings.Contains(out, "14 hidden") {
		t.Fatalf("mute: %q %v", out, err)
	}
	patched = nil
	if out, err := do("mute", "-preview", "world", "cup"); err != nil || !strings.Contains(out, "lists: 3") || !strings.Contains(out, "The final") {
		t.Fatalf("mute -preview: %q %v", out, err)
	}
	if out, err := do("mute", "world", "cup"); err != nil || !strings.Contains(out, "Muted world cup until you end it (m3)") {
		t.Fatalf("mute words: %q %v", out, err)
	}
	if out, err := do("mute", "-end", "m1"); err != nil || !strings.Contains(out, "14") {
		t.Fatalf("mute -end: %q %v", out, err)
	}
	if want := `POST /api/v1/mutes/preview {"words":"world cup"};POST /api/v1/mutes {"for":"week","words":"world cup"};DELETE /api/v1/mutes/m1 `; strings.Join(patched, ";") != want {
		t.Fatalf("mute calls: %q", patched)
	}
	if out, err := do("watch"); err != nil || !strings.Contains(out, "w1  3 new  SQLite") {
		t.Fatalf("watch: %q %v", out, err)
	}
	patched = nil
	if out, err := do("watch", "go", "release"); err != nil || !strings.Contains(out, `Watching "go release"`) || patched[0] != `/api/v1/watchers {"words":"go release"}` {
		t.Fatalf("watch words: %q %v %v", out, err, patched)
	}
	patched = nil
	patched = nil
	if _, err := do("watch", "-web", "on", "go", "release"); err != nil || patched[0] != `/api/v1/watchers {"web":true,"words":"go release"}` {
		t.Fatalf("watch -web words: %v %v", err, patched)
	}
	patched = nil
	if out, err := do("watch", "w1", "-web", "off"); err != nil || !strings.Contains(out, "your sources only") || patched[0] != `/api/v1/watchers/w1 {"web":false}` {
		t.Fatalf("watch ID -web: %q %v %v", out, err, patched)
	}
	patched = nil
	if out, err := do("watch", "-news", "w1"); err != nil || !strings.Contains(out, "Why SQLite") || strings.Join(patched, ";") != "/api/v1/watchers/w1/seen" {
		t.Fatalf("watch -news: %q %v %v", out, err, patched)
	}
	patched = nil
	if out, err := do("watch", "w1", "-notify", "on"); err != nil || !strings.Contains(out, "notifies") || strings.Join(patched, ";") != `/api/v1/watchers/w1 {"notify":true}` {
		t.Fatalf("watch -notify: %q %v %v", out, err, patched)
	}
	if _, err := do("watch", "-notify", "on"); err == nil {
		t.Fatal("watch -notify without a watcher")
	}
	if out, err := do("watch", "-devices"); err != nil || !strings.Contains(out, "iPhone  since 2026-12-23") {
		t.Fatalf("watch -devices: %q %v", out, err)
	}
	if out, err := do("today"); err != nil || !strings.Contains(out, "Why SQLite  Ne parlano 3") || !strings.Contains(out, "your signals") || !strings.Contains(out, "9  News  Go 1.26") {
		t.Fatalf("today: %q %v", out, err)
	}
	if out, err := do("today", "-again"); err != nil || !strings.Contains(out, "Why SQLite") {
		t.Fatalf("today -again: %q %v", out, err)
	}
	patched = nil
	if _, err := do("today", "-days", "10"); err != nil {
		t.Fatalf("today -days: %v", err)
	}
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
	patched = nil
	if out, err := do("keep", "https://example.org/post"); err != nil || !strings.Contains(out, "https://example.org/post kept as 4") || patched[0] != `POST /api/v1/memory {"category":"","url":"https://example.org/post"}` {
		t.Fatalf("keep a page: %q %v %v", out, err, patched)
	}
	saved := filepath.Join(t.TempDir(), "pocket.zip")
	if err := os.WriteFile(saved, []byte("PK the file"), 0o600); err != nil {
		t.Fatal(err)
	}
	patched = nil
	if out, err := do("import", saved, "-preview"); err != nil || !strings.Contains(out, "Pocket: 3 links, 1 with their text.\n2 are new. Nothing changed") || patched[0] != "/api/v1/memory/import/preview application/octet-stream PK the file" {
		t.Errorf("import -preview: %q %v %v", out, err, patched)
	} else if !strings.Contains(out, "40 only passed through your feeds") {
		t.Errorf("import -preview: %q", out)
	}
	if out, err := do("import", saved); err != nil || !strings.Contains(out, "2 brought in; 1 wait") || !strings.Contains(out, "1 have no web address") || !strings.HasPrefix(patched[1], "/api/v1/memory/import application") {
		t.Errorf("import: %q %v %v", out, err, patched)
	}
	if _, err := do("import", saved, saved); err != nil || !strings.HasPrefix(patched[2], "/api/v1/memory/import multipart/form-data; boundary=") || strings.Count(patched[2], "PK the file") != 2 {
		t.Errorf("import, two files: %v %v", err, patched)
	}
	if out, err := do("import"); err != nil || out != "1 wait for their text.\n" {
		t.Errorf("import, waiting: %q %v", out, err)
	}
	if _, err := do("keep", "seven"); err == nil {
		t.Fatal("kept what is neither an id nor an address")
	}
	if out, err := do("memory", "-category", "Tech"); err != nil || !strings.Contains(out, "Why SQLite  2 highlights") {
		t.Fatalf("memory: %q %v", out, err)
	}
	if out, err := do("memory", "-category", "Tech", "-no-article"); err != nil || !strings.Contains(out, "Nothing kept here") {
		t.Fatalf("no article: %q %v", out, err)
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
	if out, err := do("services"); err != nil || !strings.Contains(out, "what has a highlight or a note, without its text: 3 there, 1 to go") || !strings.Contains(out, "9  Odd (too odd)") || !strings.Contains(out, "folder   not connected") {
		t.Fatalf("services: %q %v", out, err)
	}
	patched = nil
	if out, err := do("services", "notion", "-what", "all", "-text", "-sync"); err != nil || !strings.Contains(out, "all you keep, with its text: 4 there, 0 to go") || len(patched) != 2 ||
		patched[0] != `PUT /api/v1/services/notion/choices {"text":true,"what":"all"}` || !strings.HasPrefix(patched[1], "POST /api/v1/services/notion/send") {
		t.Fatalf("services notion: %q %v %q", out, err, patched)
	}
	if _, err := do("services", "-sync"); err == nil {
		t.Fatal("services -sync without a name")
	}
	if _, err := do("today", "-weigh", "covered"); err == nil {
		t.Fatal("a weight without a value")
	}
	if out, err := do("sources", "-care", "never"); err != nil || !strings.Contains(out, "2 sources in 1 folders. Last week: 10 articles, 2 opened, 80% of them from 1 sources.") || !strings.Contains(out, "s1  never") || strings.Contains(out, "Blog") {
		t.Fatalf("sources: %q %v", out, err)
	}
	patched = nil
	if _, err := do("sources", "s1", "-pages", "always"); err != nil || patched[0] != `/api/v1/sources/bulk {"every":null,"folder":null,"ids":["s1"],"pages":"always","unfollow":false,"weight":null}` {
		t.Fatalf("sources -pages: %v %v", err, patched)
	}
	for given, want := range map[string]string{"https://text.test/?u={url}": "https://text.test/?u={url}", "off": ""} {
		if _, err := do("sources", "s1", "-text-service", given); err != nil || !strings.Contains(patched[len(patched)-1], `"textService":"`+want+`"`) {
			t.Fatalf("sources -text-service %s: %v %v", given, err, patched)
		}
	}
	if _, err := do("sources", "s1", "-proxy", "maybe"); err == nil {
		t.Fatal("sources -proxy maybe was accepted")
	}
	if _, err := do("sources", "s1", "-proxy", "off"); err != nil || patched[len(patched)-1] != `/api/v1/sources/bulk {"every":null,"folder":null,"ids":["s1"],"proxy":false,"unfollow":false,"weight":null}` {
		t.Fatalf("sources -proxy: %v %v", err, patched)
	}
	if _, err := do("sources", "s1", "-notify", "on"); err != nil || !strings.Contains(patched[len(patched)-1], `"notify":true`) {
		t.Fatalf("sources -notify: %v %v", err, patched)
	}
	if _, err := do("sources", "s1", "-archive", "on"); err != nil || !strings.Contains(patched[len(patched)-1], `"archive":true`) {
		t.Fatalf("sources -archive: %v %v", err, patched)
	}
	patched = nil
	if _, err := do("sources", "s1", "s2", "-weight", "-2"); err != nil || patched[0] != `/api/v1/sources/bulk {"every":null,"folder":null,"ids":["s1","s2"],"unfollow":false,"weight":-2}` {
		t.Fatalf("sources -weight: %v %v", err, patched)
	}
	if _, err := do("sources", "-unfollow"); err == nil {
		t.Fatal("unfollow without ids")
	}
	if out, err := do("preview", "page.test"); err != nil || !strings.Contains(out, "This page has no feed.") || strings.Contains(out, "min each") ||
		!strings.Contains(out, "-list 'ol > li > a'  (4, such as Season tickets)") || !strings.Contains(out, "otr add 'https://page.test/news' -list 'main h2 > a'") {
		t.Fatalf("preview of a page: %q %v", out, err)
	}
	patched = nil
	if _, err := do("add", "page.test", "-list", "main h2 > a", "-folder", "Sea", "-json"); err != nil || len(patched) != 1 || !strings.Contains(patched[0], `"folder":"Sea","list":"main h2 \u003e a"`) {
		t.Fatalf("add a page: %v %v", err, patched)
	}
	patched = nil
	if out, err := do("find", "the", "sea", "-in", "it"); err != nil || !strings.Contains(out, "Tide  https://tide.test/feed") || !strings.Contains(out, "Recommended by harbours.test") ||
		len(patched) != 1 || patched[0] != `/api/v1/discover {"about":"the sea","lang":"it"}` {
		t.Fatalf("find: %v %q %v", err, out, patched)
	}
	patched = nil
	if _, err := do("find", "-refuse", "https://tide.test/feed"); err != nil || len(patched) != 1 || !strings.Contains(patched[0], "refused") {
		t.Fatalf("find -refuse: %v %v", err, patched)
	}
	patched = nil
	if _, err := do("follows", "@a@b.example", "-only", "@c@d.example", "-folder", "Sea", "-json"); err != nil || len(patched) != 1 || !strings.Contains(patched[0], `"account":"@a@b.example","all":false,"folder":"Sea","only":["@c@d.example"]`) {
		t.Fatalf("follows: %v %v", err, patched)
	}
	// A password comes from standard input, never from the arguments.
	stdin = strings.NewReader("low tide\n")
	defer func() { stdin = os.Stdin }()
	patched = nil
	if out, err := do("preview", "shop.test/lamp", "-watch", "page"); err != nil || !strings.Contains(out, "price  (watched now)\n  €49") || !strings.Contains(out, "\n  Sold out\n") || !strings.Contains(out, "otr add 'https://shop.test/lamp' -watch 'price'") {
		t.Fatalf("preview -watch: %q %v", out, err)
	}
	patched = nil
	if _, err := do("add", "shop.test/lamp", "-watch", "price", "-notify", "on", "-json"); err != nil || len(patched) != 1 || !strings.Contains(patched[0], `"notify":true`) || !strings.Contains(patched[0], `"watch":"price"`) {
		t.Fatalf("add -watch: %v %v", patched, err)
	}
	patched = nil
	if _, err := do("add", "page.test", "-login", "ann", "-json"); err != nil || len(patched) != 1 || !strings.Contains(patched[0], `"login":{"name":"ann","password":"low tide"}`) {
		t.Fatalf("add with a login: %v %v", err, patched)
	}
	for _, wrong := range [][]string{{"sources", "-login", "ann"}, {"sources", "s1", "-login", "ann", "-no-login"}, {"sources", "s1", "-login", "ann", "-unfollow"}} {
		if _, err := do(wrong...); err == nil {
			t.Fatalf("%v was accepted", wrong)
		}
	}
	if out, err := do("preview", "c.test"); err != nil || !strings.Contains(out, "About 2.4 articles a day, 3 min each.") || !strings.Contains(out, "Fits in Natura, with Whale Notes.") || !strings.Contains(out, "otr add https://c.test/feed") {
		t.Fatalf("preview: %q %v", out, err)
	}
	if out, err := do("order"); err != nil || out != "2 placed; 1 not placed yet.\n" {
		t.Fatalf("order: %q %v", out, err)
	}
	if out, err := do("highlights"); err != nil || !strings.Contains(out, "“Small lasts”\n  Why SQLite (1)\n  Your note: Tell Ada") {
		t.Fatalf("highlights: %q %v", out, err)
	}
	if out, err := do("explore"); err != nil || !strings.HasPrefix(out, "Out of the ordinary\n  12  The lighthouse · Low Tide\n\nHome\n") || !strings.Contains(out, "In no folder\n  8") {
		t.Fatalf("explore: %q %v", out, err)
	}
	if out, err := do("pins"); err != nil || !strings.Contains(out, "folder:Home") || !strings.Contains(out, "Harbour") {
		t.Fatalf("pins: %q %v", out, err)
	}
	patched = nil
	if _, err := do("pins", "-pin", "label:Later on"); err != nil || !strings.HasSuffix(patched[0], `{"kind":"label","ref":"Later on"}]}`) {
		t.Fatalf("pins -pin: %v %v", err, patched)
	}
	patched = nil
	if _, err := do("pins", "-rm", "folder:Home"); err != nil || patched[0] != `{"pins":[{"kind":"watcher","ref":"ab","name":"Harbour"}]}` {
		t.Fatalf("pins -rm: %v %v", err, patched)
	}
	for _, args := range [][]string{{"queue"}, {"queue", "9", "-next"}, {"queue", "9", "-remove"}, {"queue", "-fill", "30"}, {"queue", "-clear"}} {
		if out, err := do(args...); err != nil || !strings.Contains(out, "20:00") || !strings.Contains(out, "Low tide") {
			t.Fatalf("%v: %q %v", args, out, err)
		}
	}
	if out, err := do("halfway"); err != nil || !strings.Contains(out, "heard to 1:02:03") || !strings.Contains(out, "half read") {
		t.Fatalf("halfway: %q %v", out, err)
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
	patched = nil
	if out, err := do("search", "-use", "words"); err != nil || !strings.Contains(out, "built into Read") || !strings.Contains(out, "90 of 120") ||
		len(patched) != 1 || patched[0] != `PUT /api/v1/search {"use":"words"}` {
		t.Fatalf("search: %q %v %v", out, err, patched)
	}
	if out, err := do("atlas"); err != nil || !strings.Contains(out, "person  Ann Whale") || !strings.Contains(out, "still to be read") {
		t.Fatalf("atlas: %q %v", out, err)
	}
	if out, err := do("atlas", "ann", "whale"); err != nil || !strings.Contains(out, "12 articles, 1 kept") || !strings.Contains(out, "“Ann Whale, a sailor, sang.”") ||
		!strings.Contains(out, "With: Pacific (7)") || !strings.Contains(out, "Not to be confused with: Ann (9)") || !strings.Contains(out, "Ocean Daily (9)") {
		t.Fatalf("atlas ann whale: %q %v", out, err)
	}
	patched = nil
	if _, err := do("atlas", "4", "-is", "none", "-same", "9"); err != nil || len(patched) != 1 || patched[0] != `/api/v1/atlas/4 {"kind":"","sameAs":9}` {
		t.Fatalf("atlas 4 -is none -same 9: %v %v", patched, err)
	}
	if _, err := do("atlas", "ann", "-hide"); err == nil {
		t.Fatal("atlas corrected a name that is not a number")
	}
	if out, err := do("galaxy"); err != nil || !strings.Contains(out, "Whales, Ocean") || !strings.Contains(out, "  Calves") {
		t.Fatalf("galaxy: %q %v", out, err)
	}
	if out, err := do("galaxy", "4"); err != nil || !strings.Contains(out, "12 articles, 5 unread, 1 kept") || !strings.Contains(out, "2026-12-21  Ocean Daily  Whales sing") {
		t.Fatalf("galaxy 4: %q %v", out, err)
	}
	if out, err := do("galaxy", "-label", "Sea life"); err != nil || !strings.Contains(out, "Whales rest") {
		t.Fatalf("galaxy -label: %q %v", out, err)
	}
	worlds, err := do("galaxy", "-sources")
	for _, want := range []string{"Ocean Daily  Whales", "Sea Notes", "6 of 8 articles of Ocean Daily are in Sea Notes too", "Calves: Ocean Daily", "Bread: nobody for three months", "Space"} {
		if err != nil || !strings.Contains(worlds, want) {
			t.Fatalf("galaxy -sources without %q: %q %v", want, worlds, err)
		}
	}
	if _, err := do("galaxy", "-sources", "4"); err == nil {
		t.Fatal("galaxy -sources took a theme")
	}
	if _, err := do("galaxy", "whales"); err == nil {
		t.Fatal("galaxy took a word for a theme")
	}
	t.Setenv("TZ", "Europe/Rome")
	if out, err := do("stats", "-period", "7"); err != nil || !strings.Contains(out, "counted since 2026-12-18") || !strings.Contains(out, "• 3 sources are never opened.") ||
		!strings.Contains(out, "12") || !strings.Contains(out, "(7 before)") || !strings.Contains(out, "about 0.42 at your prices") {
		t.Fatalf("stats: %q %v", out, err)
	}
	patched = nil
	if _, err := do("stats", "-prices", "gpt=x=3:15"); err != nil || patched[0] != `otr/dev /api/v1/stats/prices {"prices":{"gpt=x":{"in":3,"out":15}}}` {
		t.Fatalf("stats -prices: %v %v", err, patched)
	}
	if _, err := do("stats", "-prices", "gpt"); err == nil {
		t.Fatal("a price without numbers was taken")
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

// Rules, later, labels, summaries and fetching are in the CLI too.
func TestCLIRulesLaterLabels(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		sent = append(sent, r.Method+" "+r.URL.RequestURI()+" "+strings.TrimSpace(string(raw)))
		switch {
		case r.URL.Path == "/api/v1/status":
			_, _ = io.WriteString(w, `{"me":{"name":"Ada"}}`)
		case r.URL.Path == "/api/v1/passage":
			_, _ = io.WriteString(w, `{"text":"A quay is where boats stop."}`)
		case r.URL.Path == "/api/v1/items/7/translation":
			_, _ = io.WriteString(w, `{"translation":{"title":"Perché SQLite","content":"<p>Un file.</p>","translated":2,"total":2,"by":"m"}}`)
		case r.URL.Path == "/api/v1/files":
			_, _ = io.WriteString(w, `{"item":{"id":32,"title":"`+r.URL.Query().Get("name")+`"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("show") == "later":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite","later":"someday"}]}`)
		case r.URL.Path == "/api/v1/rules" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"rules":[{"id":"r1","field":"title","words":["funding"],"except":["seed"],"action":"label","label":"Money","hits":4},{"id":"r9","words":[],"when":[{"field":"kind","values":["podcast"]},{"field":"longer","minutes":40},{"field":"source","not":true,"values":["s1"]}],"then":[{"do":"later","until":"weekend"},{"do":"label","label":"Long"}],"paused":true,"hits":2}]}`)
		case r.URL.Path == "/api/v1/rules" && r.Method == "POST", strings.HasPrefix(r.URL.Path, "/api/v1/rules/r1") && r.Method == "PATCH":
			_, _ = io.WriteString(w, `{"rule":{"id":"r2","field":"title","words":["crypto"],"action":"read"},"applied":3}`)
		case r.URL.Path == "/api/v1/rules/preview":
			_, _ = io.WriteString(w, `{"matches":12,"days":30,"items":[{"id":9,"title":"Crypto again","source":"Wire"}]}`)
		case r.URL.Path == "/api/v1/suggestions":
			_, _ = io.WriteString(w, `{"suggestions":[{"key":"s1:crypto","source":"Wire","word":"crypto","skipped":6}]}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/labels") && r.Method != "GET" && !strings.HasSuffix(r.URL.Path, "/keep"):
			_, _ = io.WriteString(w, `{"label":"Tech/Databases","changed":4,"undo":"CODE"}`)
		case r.URL.Path == "/api/v1/labels":
			_, _ = io.WriteString(w, `{"labels":[{"label":"Money","unread":2},{"label":"Space","unread":3,"temporary":true}]}`)
		case strings.HasSuffix(r.URL.Path, "/ai-labels") && r.Method == "DELETE":
			_, _ = io.WriteString(w, `{"removed":2}`)
		case r.URL.Path == "/api/v1/items/7/ai-labels":
			_, _ = io.WriteString(w, `{"aiLabels":[{"label":"Money"},{"label":"Space","temporary":true}]}`)
		case r.URL.Path == "/api/v1/items/8/ai-labels":
			_, _ = io.WriteString(w, `{"aiLabels":[]}`)
		case r.URL.Path == "/api/v1/summary/prompt":
			_, _ = io.WriteString(w, `{"prompt":"One sentence.","default":"Points.","custom":true}`)
		case strings.HasSuffix(r.URL.Path, "/summary"):
			if r.Header.Get("Prefer") == "respond-async" && len(sent) == 1 { // a slow AI
				w.Header().Set("Preference-Applied", "respond-async")
				w.WriteHeader(http.StatusAccepted)
				return
			}
			_, _ = io.WriteString(w, `{"summary":"• One file."}`)
		case r.URL.Path == "/api/v1/ai/wait":
			if r.Method == "PUT" {
				_, _ = io.WriteString(w, `{"minutes":30}`)
			} else {
				_, _ = io.WriteString(w, `{"minutes":3}`)
			}
		case r.URL.Path == "/api/v1/health":
			_, _ = io.WriteString(w, `{"version":"0.2.0","uptimeSeconds":3661,"ready":false,"checks":{"database":"ok","fetcher":"late"},
				"requests":{"count":12,"failed":1,"medianMs":4.2,"p95Ms":80},"database":{"bytes":2097152,"walBytes":0,"articles":900,"kept":7},
				"diskFreeBytes":5368709120,"sources":{"all":20,"failing":1,"due":3,"lagSeconds":600,"troubled":[{"id":"s1","name":"Il\nPost","error":"timeout","failures":4}]},
				"search":[{"index":"articles","items":900,"vectors":1200,"bytes":1048576}],
				"jobs":[{"name":"fetch","runs":3,"failures":2,"lastRun":"2027-01-01T03:00:00Z","lastSeconds":1.5,"lastError":"database is locked"},{"name":"mail"}],"memoryBytes":52428800}`)
		case r.URL.Path == "/api/v1/backups" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"backups":[{"name":"read-20270101-030000.tar.gz","size":2097152,"createdAt":"2027-01-01T03:00:00Z"}],"keep":7,"folder":"/data/backups"}`)
		case r.URL.Path == "/api/v1/backups" && r.Method == "POST":
			_, _ = io.WriteString(w, `{"backup":{"name":"read-20270102-030000.tar.gz","size":1048576,"createdAt":"2027-01-02T03:00:00Z"}}`)
		case r.URL.Path == "/api/v1/memory/export":
			_, _ = io.WriteString(w, `{"format":"opentodoread-memory","kept":[]}`+r.URL.Query().Get("format"))
		case r.URL.Path == "/api/v1/saved":
			_, _ = io.WriteString(w, `{"item":{"id":31,"title":"The harbour"}}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	t.Setenv("LANG", "it_IT.UTF-8")
	do := func(args ...string) string {
		t.Helper()
		sent = nil
		var out bytes.Buffer
		if err := run(t.Context(), args, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	if out := strings.Join(strings.Fields(do("rules")), " "); !strings.Contains(out, "r1 funding but not seed in title → label Money 4 caught") {
		t.Fatalf("rules: %q", out)
	}
	if out := do("rules", "-field", "title", "-action", "read", "crypto"); !strings.Contains(out, "It acted on 3 unread articles now.") || sent[0] != `POST /api/v1/rules {"id":"","sourceId":"","field":"title","words":["crypto"],"action":"read","hits":0}` {
		t.Fatalf("add rule: %q %v", out, sent)
	}
	if out := do("rules", "-preview", "-action", "read", "crypto"); !strings.Contains(out, "would have caught 12 articles") || !strings.HasPrefix(sent[0], "POST /api/v1/rules/preview ") {
		t.Fatalf("preview: %q %v", out, sent)
	}
	if do("rules", "-change", "r1", "-action", "read", "crypto"); !strings.HasPrefix(sent[0], "PATCH /api/v1/rules/r1 ") || strings.Contains(sent[0], "except") {
		t.Fatalf("change: %v", sent)
	}
	if do("rules", "-action", "read", "crypto", "-not", "wallet", "-not", "art"); !strings.Contains(sent[0], `"words":["crypto"],"except":["wallet","art"]`) {
		t.Fatalf("a rule with words left out: %v", sent)
	}
	if do("rules", "-change", "r1", "-action", "read", "crypto", "-not", ""); !strings.Contains(sent[0], `"except":[""]`) {
		t.Fatalf("nothing left out any more: %v", sent)
	}
	if out := strings.Join(strings.Fields(do("rules")), " "); !strings.Contains(out, "r9 kind podcast and longer than 40 min and no source s1 → later weekend, label Long 2 caught, paused") {
		t.Fatalf("a rule with conditions: %q", out)
	}
	if do("rules", "-if", `title=sqlite,"a, b"`, "-if", "not-kind=podcast", "-if", "longer=10", "-do", "label=Databases", "-do", "keep"); sent[0] !=
		`POST /api/v1/rules {"then":[{"do":"label","label":"Databases"},{"do":"keep"}],"when":[{"field":"title","values":["sqlite","\"a, b\""]},{"field":"kind","not":true,"values":["podcast"]},{"field":"longer","minutes":10}]}` {
		t.Fatalf("add a rule with conditions: %v", sent)
	}
	if do("rules", "-if", "paid=yes", "-if", "paid=no", "-do", "read"); sent[0] != `POST /api/v1/rules {"then":[{"do":"read"}],"when":[{"field":"paid"},{"field":"paid","not":true}]}` {
		t.Fatalf("a rule on a paywall: %v", sent)
	}
	if do("rules", "-if", "paid=yes", "-preview"); !strings.Contains(sent[0], `"ask":true`) {
		t.Fatalf("its preview looks at no page: %v", sent)
	}
	if do("rules", "-pause", "r1"); sent[0] != `PATCH /api/v1/rules/r1 {"paused":true}` {
		t.Fatalf("pause: %v", sent)
	}
	for _, wrong := range [][]string{{"-if", "title"}, {"-if", "longer=x", "-do", "read"}, {"-if", "paid=perhaps", "-do", "read"}, {"-if", "title=x"}, {"-if", "title=x", "-do", "read", "word"}, {"-if", "title=x", "-do", "label"}} {
		if err := run(t.Context(), append([]string{"rules"}, wrong...), io.Discard); err == nil {
			t.Fatalf("%v is a rule", wrong)
		}
	}
	if do("rules", "-rm", "r1"); sent[0] != "DELETE /api/v1/rules/r1 " {
		t.Fatalf("rm: %v", sent)
	}
	if out := do("rules", "-suggestions"); !strings.Contains(out, `s1:crypto  "crypto" in Wire: 6 skipped without opening`) {
		t.Fatalf("suggestions: %q", out)
	}
	if do("rules", "-dismiss", "s1:crypto"); sent[0] != `POST /api/v1/suggestions/dismiss {"key":"s1:crypto"}` {
		t.Fatalf("dismiss: %v", sent)
	}
	if err := run(t.Context(), []string{"rules", "crypto"}, io.Discard); err == nil {
		t.Fatal("a rule without an action")
	}
	words := filepath.Join(t.TempDir(), "said.vtt")
	if err := os.WriteFile(words, []byte("WEBVTT"), 0o600); err != nil {
		t.Fatal(err)
	}
	if do("later", "youtu.be/x", "-transcript", words); !slices.Contains(sent, `POST /api/v1/saved {"transcript":"WEBVTT","url":"youtu.be/x"}`) {
		t.Fatalf("a video with its words: %v", sent)
	}
	if out := do("later", "example.org/post", "-until", "someday"); !strings.Contains(out, "31\tThe harbour") || !slices.Contains(sent, `POST /api/v1/saved {"url":"example.org/post"}`) ||
		!slices.Contains(sent, `PATCH /api/v1/items/31 {"later":"someday"}`) {
		t.Fatalf("a page for later: %q %v", out, sent)
	}
	book := filepath.Join(t.TempDir(), "harbour.epub")
	if err := os.WriteFile(book, []byte("PK"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := do("later", book); !strings.Contains(out, "32\tharbour.epub") {
		t.Errorf("later FILE: %q %v", out, sent)
	}
	if out := do("explain", "7", "the", "quay", "-question", "Why?"); out != "A quay is where boats stop.\n" || !strings.Contains(sent[0], `"do":"ask"`) ||
		!strings.Contains(sent[0], `"item":7`) || !strings.Contains(sent[0], `"quote":"the quay"`) {
		t.Errorf("explain: %q %v", out, sent)
	}
	if out := do("translate", "7"); out != "Perché SQLite\nm\n\nUn file.\n" {
		t.Errorf("translate: %q", out)
	}
	if out := do("later"); !strings.Contains(out, "7  someday  News  Why SQLite") {
		t.Fatalf("later: %q", out)
	}
	if out := do("later", "7", "8"); out != "2 put off until you have time.\n" || sent[0] != `PATCH /api/v1/items/7 {"later":"someday"}` {
		t.Fatalf("later ids: %q %v", out, sent)
	}
	if do("later", "-until", "tomorrow", "7"); !strings.Contains(sent[0], `T08:00:00`) {
		t.Fatalf("tomorrow: %v", sent)
	}
	if out := do("later", "-until", "", "7"); out != "1 back in the unread.\n" || sent[0] != `PATCH /api/v1/items/7 {"later":""}` {
		t.Fatalf("back: %q %v", out, sent)
	}
	if do("label", "Money", "7"); sent[0] != "PUT /api/v1/items/7/labels/Money " {
		t.Fatalf("label: %v", sent)
	}
	if do("label", "-undo", "Money", "7"); sent[0] != "DELETE /api/v1/items/7/labels/Money " {
		t.Fatalf("unlabel: %v", sent)
	}
	if out := do("labels"); !strings.Contains(out, "Money  2 unread") || !strings.Contains(out, "Space  3 unread  temporary, by the AI") {
		t.Fatalf("labels: %q", out)
	}
	if out := do("labels", "-keep", "Space"); out != "Space is yours.\n" || sent[0] != "POST /api/v1/labels/Space/keep " {
		t.Fatalf("keep a label: %q %v", out, sent)
	}
	for _, x := range []struct {
		sent, out string
		args      []string
	}{
		{`POST /api/v1/labels {"hue":"teal","label":"Tech"}`, "Tech/Databases\n", []string{"-make", "-hue", "teal", "Tech"}},
		{`PATCH /api/v1/labels/Tech%2FDB {"merge":false,"to":"Tech/Databases"}`, "Tech/DB is now Tech/Databases, with 4 in it.\n", []string{"-rename", "Tech/DB", "Tech/Databases"}},
		{`PATCH /api/v1/labels/DB {"merge":true,"to":"Tech/Databases"}`, "DB is now Tech/Databases, with 4 in it.\n", []string{"-merge", "DB", "Tech/Databases"}},
		{`PATCH /api/v1/labels/Tech {"hue":""}`, "", []string{"-hue", "", "Tech"}},
		{`PUT /api/v1/labels {"labels":["B","A"]}`, "In your order.\n", []string{"-arrange", "B", "A"}},
		{`DELETE /api/v1/labels/Tech `, "To take it back: otr change undo CODE\n", []string{"-remove", "Tech"}},
	} {
		if out := do(append([]string{"labels"}, x.args...)...); sent[0] != x.sent || !strings.Contains(out, x.out) {
			t.Fatalf("labels %v: %q %v", x.args, out, sent)
		}
	}
	if out := do("collect", "7", "8"); out != "7  Money, Space (temporary)\n8  no label fits\n" || sent[0] != "POST /api/v1/items/7/ai-labels " {
		t.Fatalf("collect: %q %v", out, sent)
	}
	if out := do("collect", "-undo", "7"); out != "7  2 taken off\n" || sent[0] != "DELETE /api/v1/items/7/ai-labels " {
		t.Fatalf("collect undo: %q %v", out, sent)
	}
	if out := do("summary"); out != "One sentence.\n" || sent[0] != "GET /api/v1/summary/prompt " {
		t.Fatalf("summary prompt %q %v", out, sent)
	}
	if out := do("summary", "-prompt", "One sentence."); out != "One sentence.\n" || sent[0] != `PUT /api/v1/summary/prompt {"prompt":"One sentence."}` {
		t.Fatalf("summary -prompt %q %v", out, sent)
	}
	if out := do("wait"); out != "Read waits up to 3 minutes for the AI.\n" || sent[0] != "GET /api/v1/ai/wait " {
		t.Fatalf("wait: %q %v", out, sent)
	}
	if out := do("wait", "30"); !strings.Contains(out, "30 minutes") || sent[0] != `PUT /api/v1/ai/wait {"minutes":30}` {
		t.Fatalf("wait 30: %q %v", out, sent)
	}
	if out := do("summary", "7"); out != "• One file.\n" || sent[0] != `POST /api/v1/items/7/summary {"lang":"it"}` || len(sent) != 2 || sent[1] != sent[0] {
		t.Fatalf("summary: %q %v", out, sent)
	}
	if do("summary", "7", "-in", "uk", "-again"); sent[0] != `POST /api/v1/items/7/summary {"lang":"it","language":"uk","refresh":true}` {
		t.Fatalf("summary again in Ukrainian: %v", sent)
	}
	if do("fetch"); sent[0] != "POST /api/v1/sources/refresh " {
		t.Fatalf("fetch: %v", sent)
	}
	if do("fetch", "s1"); sent[0] != "POST /api/v1/sources/s1/refresh " {
		t.Fatalf("fetch one: %v", sent)
	}
	if out := do("health"); !strings.Contains(out, "NOT READY, fetcher late: version 0.2.0, up 1h1m1s, 50.0 MB") ||
		!strings.Contains(out, "s1  Il Post: timeout (4 times)") || !strings.Contains(out, "FAILED 2 times: database is locked") ||
		!strings.Contains(out, "mail      not yet") || !strings.Contains(out, "5.0 GB free") {
		t.Fatalf("health: %q", out)
	}
	if out := do("backups"); !strings.Contains(out, "newest 7 kept, in /data/backups") || !strings.Contains(out, "read-20270101-030000.tar.gz  2.0 MB") {
		t.Fatalf("backups: %q", out)
	}
	if out := do("backup"); !strings.HasPrefix(out, "Made ") || sent[0] != "POST /api/v1/backups " {
		t.Fatalf("backup: %q %v", out, sent)
	}
	to := filepath.Join(t.TempDir(), "m.zip")
	if out := do("export", "-markdown", "-o", to); !strings.HasPrefix(out, "Wrote "+to) || sent[0] != "GET /api/v1/memory/export?format=markdown " {
		t.Fatalf("export: %q %v", out, sent)
	}
	if got, _ := os.ReadFile(to); !strings.HasSuffix(string(got), "markdown") {
		t.Fatalf("exported %q", got)
	}
}

func TestLaterUntil(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) // a Monday
	for when, want := range map[string]string{"tonight": "2026-12-21T19:00:00Z", "tomorrow": "2026-12-22T08:00:00Z",
		"weekend": "2026-12-26T09:00:00Z", "someday": "someday", "": "", "2026-12-24T18:00:00+01:00": "2026-12-24T18:00:00+01:00"} {
		if got, err := laterUntil(when, now); err != nil || got != want {
			t.Errorf("%q: %q %v", when, got, err)
		}
	}
	if _, err := laterUntil("soon", now); err == nil {
		t.Error("soon")
	}
	if _, err := laterUntil("tonight", now.Add(10*time.Hour)); err == nil {
		t.Error("tonight in the evening")
	}
}

func TestCLIMail(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		sent = append(sent, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(raw)))
		_, _ = io.WriteString(w, `{"connected":true,"address":"me@example.com","folder":"INBOX","mode":"senders",
			"senders":[{"address":"email@stratechery.com","name":"Stratechery","perWeek":4,"lastSubject":"Apple","following":true},
			{"address":"crew@morningbrew.com","name":"Morning Brew","perWeek":5,"lastSubject":"Mercato","dismissed":true}]}`)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	do := func(args ...string) string {
		t.Helper()
		sent = nil
		var out bytes.Buffer
		if err := run(t.Context(), args, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}
	if got := do("mail"); !strings.Contains(got, "✓ Stratechery <email@stratechery.com>  4.0 a week  «Apple»") ||
		!strings.Contains(got, "× Morning Brew") || sent[0] != "GET /api/v1/mail " {
		t.Fatalf("mail: %q %v", got, sent)
	}
	do("mail", "-follow", "email@stratechery.com, a@b.example", "-dismiss", "crew@morningbrew.com", "-folder", "Lettere")
	if sent[0] != `POST /api/v1/mail/senders {"dismiss":["crew@morningbrew.com"],"folder":"Lettere","follow":["email@stratechery.com","a@b.example"]}` {
		t.Fatalf("follow: %v", sent)
	}
	do("mail", "-check")
	if sent[0] != "POST /api/v1/mail/check " {
		t.Fatalf("check: %v", sent)
	}
}

// otr skill prints the agents' guides without signing in, and the CLI guide covers every command, as usage does.
func TestSkill(t *testing.T) {
	t.Setenv("OTR_URL", "")
	t.Setenv("OTR_TOKEN", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	for args, want := range map[string]string{"skill": skills.CLI, "skill -mcp": skills.MCP} {
		var out bytes.Buffer
		if err := run(context.Background(), strings.Fields(args), &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Errorf("otr %s does not print its skill", args)
		}
	}
	var out bytes.Buffer
	if err := run(context.Background(), []string{"skill", "-json"}, &out); err != nil {
		t.Fatal(err)
	}
	var got struct{ Name, Content string }
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Name != skills.CLIName || got.Content != skills.CLI {
		t.Errorf("otr skill -json: %v %q", err, got.Name)
	}

	commands := regexp.MustCompile(`(?m)^  otr ([a-z]+)`)
	inUsage := map[string]bool{"help": true}
	for _, m := range commands.FindAllStringSubmatch(usage, -1) {
		inUsage[m[1]] = true
	}
	inSkill := map[string]bool{}
	for _, m := range regexp.MustCompile("`?otr ([a-z]+)").FindAllStringSubmatch(skills.CLI, -1) {
		inSkill[m[1]] = true
	}
	for c := range inSkill {
		if !inUsage[c] {
			t.Errorf("the CLI skill names otr %s, which is not a command", c)
		}
	}
	for c := range inUsage {
		if !inSkill[c] && c != "version" {
			t.Errorf("the CLI skill does not say when to use otr %s", c)
		}
	}
}
