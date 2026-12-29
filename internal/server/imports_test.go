package server

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

func packed(t *testing.T, files ...string) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i := 0; i < len(files); i += 2 {
		w, err := z.Create(files[i])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(w, files[i+1])
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

const importPath = "/api/v1/memory/import"

func TestImportPocket(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := s.Now()
	s.Now = func() time.Time { return now }
	asked, busy := map[string]int{}, true
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		switch {
		case r.URL.Path == "/harbour":
			fmt.Fprint(w, webPage)
		case strings.HasPrefix(r.URL.Path, "/busy"):
			if busy {
				http.Error(w, "slow down", http.StatusTooManyRequests)
				return
			}
			fmt.Fprint(w, webPage)
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	// The same server by another name is another site.
	other := strings.Replace(site.URL, "127.0.0.1", "localhost", 1)
	file := packed(t, "part_000000.csv", "title,url,time_added,tags,status\n"+
		"The port I remember,"+site.URL+"/harbour?utm_source=pocket,1400000000,sea/ports|work,unread\n"+
		site.URL+"/gone,"+site.URL+"/gone,1400000001,,archive\n"+
		"Kept before,"+site.URL+"/kept,1400000002,,unread\n"+
		"Busy one,"+other+"/busy/1,1400000004,,unread\n"+
		"Busy two,"+other+"/busy/2,1400000003,,unread\n"+
		"No page,javascript:alert(1),1400000005,,unread\n",
		"annotations/part_000000.json", `[{"url":"`+site.URL+`/harbour?utm_source=pocket","title":"","highlights":[{"quote":"By four, the boats are back","created_at":1400000100},{"quote":"Words the page has no more","created_at":1400000200}]},
			{"url":"`+site.URL+`/gone","title":"","highlights":[{"quote":"What was there","created_at":1400000300}]}]`)

	b := &browser{t: t, s: s}
	b.must(401, "GET", importPath, nil)
	b.must(401, "POST", importPath, file)
	b.must(401, "POST", importPath+"/preview", file)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(400, "POST", importPath, "not a file of theirs")
	before := b.must(201, "POST", "/api/v1/memory", map[string]any{"url": site.URL + "/kept", "category": "Mine"})["kept"].(map[string]any)

	// Told first, with nothing changed.
	p := b.must(200, "POST", importPath+"/preview", file)
	if p["from"] != "Pocket" || p["found"] != 5.0 || p["added"] != 4.0 || p["withText"] != 0.0 || p["skipped"] != 1.0 || p["waiting"] != 0.0 {
		t.Fatalf("preview %v", p)
	}
	list := func() map[string]map[string]any {
		t.Helper()
		all := map[string]map[string]any{}
		for _, k := range b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any) {
			k := k.(map[string]any)
			all[strings.TrimPrefix(strings.TrimPrefix(k["url"].(string), site.URL), other)] = k
		}
		return all
	}
	if n := len(list()); n != 1 {
		t.Fatalf("%d kept by a preview", n)
	}

	if r := b.must(200, "POST", importPath, file); r["added"] != 4.0 || r["waiting"] != 4.0 {
		t.Fatalf("import %v", r)
	}
	all := list()
	h := all["/harbour"]
	if len(all) != 5 || h["title"] != "The port I remember" || h["category"] != "Pocket/sea ports" || h["waiting"] != true || h["linkOnly"] != true ||
		!strings.HasPrefix(h["keptAt"].(string), "2014-05-13") {
		t.Fatalf("kept %v", all)
	}
	if k := all["/kept"]; k["id"] != before["id"] || k["category"] != "Mine" || k["waiting"] != nil {
		t.Fatalf("kept before: %v", k)
	}
	// Statistics count from when Read was first used, not from the first link saved in Pocket.
	if c, err := s.Store.Count(t.Context(), now); err != nil || c.First.Year() < 2020 {
		t.Fatalf("counted since %v %v", c.First, err)
	}

	// The pages are read later. The person's title stays, and what they marked is found in the text or goes in the note.
	if err := s.waitingPass(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	one := b.must(200, "GET", fmt.Sprintf("/api/v1/memory/%v", h["id"]), nil)["kept"].(map[string]any)
	marks := one["marks"].([]any)
	if one["title"] != "The port I remember" || one["author"] != "Ada Reyes" || one["waiting"] != nil || !strings.Contains(one["content"].(string), "cannery") || strings.Contains(one["content"].(string), "alert") {
		t.Fatalf("read: %v", one)
	}
	if len(marks) != 1 || marks[0].(map[string]any)["quote"] != "By four the boats are back" || !strings.HasPrefix(marks[0].(map[string]any)["createdAt"].(string), "2014") {
		t.Fatalf("highlights: %v", marks)
	}
	if one["note"] != "#sea/ports #work\n\n“Words the page has no more”" {
		t.Fatalf("note: %q", one["note"])
	}
	gone := list()["/gone"]
	if gone["linkOnly"] != true || gone["waiting"] != nil || gone["note"] != "“What was there”" || gone["title"] != "127.0.0.1/gone" {
		t.Fatalf("gone: %v", gone)
	}
	// A site that asks for fewer requests gets one, and is left alone for an hour.
	if asked["/busy/1"]+asked["/busy/2"] != 1 || b.must(200, "GET", importPath, nil)["waiting"] != 2.0 {
		t.Fatalf("asked %v", asked)
	}
	busy = false
	pass := func() {
		t.Helper()
		if err := s.waitingPass(t.Context(), 0); err != nil {
			t.Fatal(err)
		}
	}
	if pass(); asked["/busy/1"]+asked["/busy/2"] != 1 {
		t.Fatalf("asked again at once: %v", asked)
	}
	now = now.Add(61 * time.Minute)
	if pass(); b.must(200, "GET", importPath, nil)["waiting"] != 0.0 {
		t.Fatalf("still waiting; asked %v", asked)
	}

	// The same file again changes nothing.
	was := fmt.Sprint(b.must(200, "GET", "/api/v1/memory/export", nil)["kept"])
	if r := b.must(200, "POST", importPath, file); r["added"] != 0.0 || r["waiting"] != 0.0 {
		t.Fatalf("again: %v", r)
	}
	if is := fmt.Sprint(b.must(200, "GET", "/api/v1/memory/export", nil)["kept"]); is != was {
		t.Fatalf("again changed it:\n%s\n%s", was, is)
	}
}

func TestImportOmnivore(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/memory", map[string]any{"url": "http://127.0.0.1:1/link", "title": "Only a link until now"})
	text := strings.Repeat("The tide turns twice a day, and the <a href=\"/moon\">moon</a>, not the wind, decides when. ", 4)
	meta := func(slug, url string) string {
		return fmt.Sprintf(`{"slug":%q,"title":"Tides","author":"Ada","url":%q,"labels":["sea"],"savedAt":"2024-10-18T20:44:54.069Z","publishedAt":null}`, slug, url)
	}
	file := packed(t, "metadata_0_to_3.json", "["+meta("tides", "https://a.example/tides")+","+meta("link", "http://127.0.0.1:1/link")+","+meta("short", "http://127.0.0.1:1/short")+"]",
		"content/tides.html", `<div><p onclick="alert(1)">`+text+`</p><script>alert(2)</script></div>`, "highlights/tides.md", "> the [moon](https://a.example/moon), not the wind \n\nWho knew",
		"content/link.html", "<p>"+text+"</p>", "content/short.html", "<p>Loading</p>")
	r := b.must(200, "POST", importPath, file)
	if r["from"] != "Omnivore" || r["found"] != 3.0 || r["added"] != 2.0 || r["withText"] != 3.0 || r["waiting"] != 1.0 {
		t.Fatalf("import %v", r)
	}
	for _, k := range b.must(200, "GET", "/api/v1/memory?q=tide", nil)["kept"].([]any) {
		one := b.must(200, "GET", fmt.Sprintf("/api/v1/memory/%v", k.(map[string]any)["id"]), nil)["kept"].(map[string]any)
		if one["linkOnly"] != nil {
			if one["url"] == "http://127.0.0.1:1/short" {
				continue // a notice is no text: its page is read
			}
			t.Fatalf("without its text: %v", one)
		}
		if html := one["content"].(string); strings.Contains(html, "alert") || !strings.Contains(html, "https://a.example/moon") && one["url"] == "https://a.example/tides" {
			t.Fatalf("content %q", html)
		}
		if one["url"] == "https://a.example/tides" {
			m := one["marks"].([]any)
			if one["category"] != "Omnivore/sea" || len(m) != 1 || m[0].(map[string]any)["quote"] != "the moon, not the wind" || m[0].(map[string]any)["note"] != "Who knew" {
				t.Fatalf("kept %v", one)
			}
		}
	}
}

func TestAnAgentImportsLinks(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.token = b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)
	in := map[string]any{"from": "Instapaper", "links": []map[string]any{{"url": "https://a.example/1", "title": "One", "tags": []string{"sea"}, "savedAt": "2020-01-02T03:04:05Z"}, {"url": "nonsense"}}}
	call := func(args map[string]any) string {
		t.Helper()
		return fmt.Sprint(b.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "import_links", "arguments": args}})["result"])
	}
	in["preview"] = true
	if out := call(in); !strings.Contains(out, `"added": 1`) || !strings.Contains(out, `"waiting": 0`) {
		t.Fatalf("preview %s", out)
	}
	in["preview"] = false
	if out := call(in); !strings.Contains(out, `"added": 1`) || !strings.Contains(out, `"skipped": 1`) {
		t.Fatalf("import %s", out)
	}
	if out := call(map[string]any{}); !strings.Contains(out, `"waiting": 1`) {
		t.Fatalf("waiting %s", out)
	}
	if out := call(map[string]any{"links": in["links"]}); !strings.Contains(out, "isError:true") {
		t.Fatalf("from nowhere: %s", out)
	}
	k := b.must(200, "GET", "/api/v1/memory?category=Instapaper", nil)["kept"].([]any)
	if len(k) != 1 || k[0].(map[string]any)["category"] != "Instapaper/sea" {
		t.Fatalf("kept %v", k)
	}
}

func TestImportOnTheDemoAndPrivateAddresses(t *testing.T) {
	d, _ := demoServer(t)
	v := &browser{t: t, s: d}
	v.must(200, "POST", "/api/v1/demo", nil)
	v.must(403, "POST", importPath, "url,time_added\nhttps://a.example/,1\n")
	v.must(403, "POST", importPath+"/preview", "url,time_added\nhttps://a.example/,1\n")
	v.must(403, "POST", partsPath, "url,time_added\nhttps://a.example/,1\n")

	s := newServer(t, "http://localhost:8080", false)
	asked := 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { asked++; fmt.Fprint(w, webPage) }))
	defer site.Close()
	s.Client = outbound.New("test", false) // the local network is not allowed, as by default
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(200, "POST", importPath, "url,time_added\n"+site.URL+"/router,1\n")
	if err := s.waitingPass(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	if n := b.must(200, "GET", importPath, nil)["waiting"]; n != 0.0 || asked != 0 {
		t.Fatalf("waiting %v, asked %d", n, asked)
	}
}

// A link kept without its text gets it on trying again, and stays one thing, even when its address now leads elsewhere.
func TestALinkThatLeadsElsewhereStaysOne(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	down := true
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case down:
			http.NotFound(w, r)
		case r.URL.Path == "/old":
			http.Redirect(w, r, "/new", http.StatusMovedPermanently)
		default:
			fmt.Fprint(w, webPage)
		}
	}))
	defer site.Close()
	k, err := s.keepPage(t.Context(), site.URL+"/old", "Old", "")
	if err != nil || !k.LinkOnly {
		t.Fatalf("%+v %v", k, err)
	}
	down = false
	again, err := s.keepPage(t.Context(), site.URL+"/old", "", "")
	if err != nil || again.ID != k.ID || again.LinkOnly || again.Title != "The harbour wakes" {
		t.Fatalf("%+v %v", again, err)
	}
}
