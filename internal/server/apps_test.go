package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// rssClient is another RSS app, which speaks the Google Reader API.
type rssClient struct {
	t    *testing.T
	s    *Server
	base string // "" or FreshRSS's folder
	auth string
}

func (a *rssClient) send(method, target string, form url.Values) *httptest.ResponseRecorder {
	a.t.Helper()
	r := httptest.NewRequest(method, a.base+target, strings.NewReader(form.Encode()))
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if a.auth != "" {
		r.Header.Set("Authorization", "GoogleLogin auth="+a.auth)
	}
	w := httptest.NewRecorder()
	a.s.ServeHTTP(w, r)
	return w
}

func (a *rssClient) must(status int, method, target string, form url.Values) string {
	a.t.Helper()
	w := a.send(method, target, form)
	if w.Code != status {
		a.t.Fatalf("%s %s: %d, want %d: %s", method, target, w.Code, status, w.Body)
	}
	return w.Body.String()
}

func (a *rssClient) get(target string) map[string]any {
	a.t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(a.must(200, "GET", "/reader/api/0/"+target, nil)), &out); err != nil {
		a.t.Fatal(err)
	}
	return out
}

// ids of a stream, as the app gets them.
func (a *rssClient) ids(query string) []string {
	a.t.Helper()
	ids := []string{}
	for _, ref := range a.get("stream/items/ids?output=json&n=100&" + query)["itemRefs"].([]any) {
		ids = append(ids, ref.(map[string]any)["id"].(string))
	}
	return ids
}

func (a *rssClient) signIn(password string) {
	a.t.Helper()
	body := a.must(200, "POST", "/accounts/ClientLogin", url.Values{"Email": {"ada"}, "Passwd": {password}})
	_, auth, _ := strings.Cut(body, "\nAuth=")
	a.auth = strings.TrimSpace(auth)
}

const (
	gRead    = "user/-/state/com.google/read"
	gStarred = "user/-/state/com.google/starred"
	gAll     = "user/-/state/com.google/reading-list"
)

// withApp is a server with an owner, the test feed followed in the folder Tech, and an app password.
func withApp(t *testing.T) (*Server, *browser, *rssClient, string) {
	t.Helper()
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "ada@example.com", "name": "Ada", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml", "folder": "Tech"})
	made := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "phone", "app": true})
	return s, b, &rssClient{t: t, s: s}, made["secret"].(string)
}

func TestAppPasswordOpensOnlyTheReaderAPI(t *testing.T) {
	s, b, app, password := withApp(t)
	token := b.must(201, "POST", "/api/v1/tokens", map[string]any{"name": "cli"})["secret"].(string)

	// Signed out, with the app's cookie, with a token, or with a wrong password: nothing.
	for name, header := range map[string][2]string{"nothing": {"X", ""}, "cookie": {"Cookie", b.cookie}, "token": {"Authorization", "Bearer " + token},
		"token as password": {"Authorization", "GoogleLogin auth=" + token}, "app password as token": {"Authorization", "Bearer " + password},
		"wrong": {"Authorization", "GoogleLogin auth=nope"}} {
		for _, rt := range s.routes {
			method, path, _ := strings.Cut(rt.pattern, " ")
			if !strings.HasPrefix(path, appAPI) {
				continue
			}
			r := httptest.NewRequest(method, strings.Replace(path, "{stream...}", gAll, 1), nil)
			r.Header.Set(header[0], header[1])
			w := httptest.NewRecorder()
			if s.ServeHTTP(w, r); w.Code != 401 {
				t.Errorf("%s with %s: %d", rt.pattern, name, w.Code)
			}
		}
	}
	for _, wrong := range []string{"", "nope", token, "a long password", password + "<script>"} {
		app.must(401, "POST", "/accounts/ClientLogin", url.Values{"Email": {"ada@example.com"}, "Passwd": {wrong}})
	}
	app.must(200, "POST", "/accounts/ClientLogin?Email=ada&Passwd="+password, nil) // as FeedFlow signs in

	// However it is typed, and in either kind of form.
	app.signIn(strings.ToUpper(strings.ReplaceAll(password, "-", " ")))
	if app.auth != password {
		t.Errorf("the answer is not the password as it was made: %q", app.auth)
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("Email", "ada")
	_ = form.WriteField("Passwd", password)
	_ = form.Close()
	r := httptest.NewRequest("POST", "/api/greader.php/accounts/ClientLogin", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	if s.ServeHTTP(w, r); w.Code != 200 || !strings.Contains(w.Body.String(), "\nAuth="+password) {
		t.Fatalf("multipart: %d %s", w.Code, w.Body)
	}
	if me := app.get("user-info"); me["userEmail"] != "ada@example.com" {
		t.Fatalf("user %v", me)
	}

	// It opens nothing else.
	as := &browser{t: t, s: s, token: password}
	as.must(401, "GET", "/api/v1/items", nil)
	as.must(401, "POST", "/mcp", nil)
	for _, path := range []string{"/api/v1/items", "/api/v1/tokens", "/mcp"} {
		if w := app.send("GET", path, nil); w.Code != 401 && w.Code != 405 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	// FreshRSS's folder leads to these routes and to no other.
	app.base = "/api/greader.php"
	app.must(200, "GET", "", nil)
	app.must(200, "GET", "/reader/api/0/token", nil)
	app.must(401, "GET", "/api/v1/items", nil)
	for _, twice := range []string{"/api/greader.php/api/greader.php", "/api/greader.php/", "/"} {
		app.base = twice
		app.must(200, "GET", "/reader/api/0/token", nil)
	}
	app.base = ""

	// The list says what each is, and removing it signs the app out.
	var id string
	for _, v := range b.must(200, "GET", "/api/v1/tokens", nil)["tokens"].([]any) {
		if v := v.(map[string]any); v["app"] == true {
			id = v["id"].(string)
			if v["used"] == nil {
				t.Error("not marked as used")
			}
		}
	}
	b.must(204, "DELETE", "/api/v1/tokens/"+id, nil)
	app.must(401, "GET", "/reader/api/0/token", nil)
}

func TestAppSignInIsSlowedDown(t *testing.T) {
	_, _, app, _ := withApp(t)
	for range 10 {
		app.must(401, "POST", "/accounts/ClientLogin", url.Values{"Passwd": {"guess"}})
	}
	app.must(429, "POST", "/accounts/ClientLogin", url.Values{"Passwd": {"guess"}})
}

func TestAppsOnTheDemo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "POST", "/api/v1/tokens", map[string]any{"name": "x", "app": true})
	app := &rssClient{t: t, s: s}
	app.must(403, "POST", "/accounts/ClientLogin", url.Values{"Passwd": {"x"}})
	app.must(401, "GET", "/reader/api/0/subscription/list", nil)
}

func TestAnAppReads(t *testing.T) {
	s, b, app, password := withApp(t)
	app.signIn(password)
	app.base = "/api/greader.php"

	sub := app.get("subscription/list?output=json")["subscriptions"].([]any)[0].(map[string]any)
	feed := sub["id"].(string)
	if sub["title"] != "Test feed" || fmt.Sprint(sub["categories"]) != "[map[id:user/-/label/Tech label:Tech]]" {
		t.Fatalf("source %v", sub)
	}
	all := app.ids("s=" + gAll)
	if len(all) != 2 || len(all[0]) != 16 {
		t.Fatalf("ids %v", all)
	}

	// Whole articles, by any way of writing an id, and with images an app can load by itself.
	hex := fmt.Sprintf("tag:google.com,2005:reader/item/%016x", appItemBase+1)
	out := map[string]any{}
	body := app.must(200, "POST", "/reader/api/0/stream/items/contents", url.Values{"i": {hex, all[0], all[0], "0", "nope"}})
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	items := out["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items %s", body)
	}
	one := items[0].(map[string]any)
	text := one["summary"].(map[string]any)["content"].(string)
	if one["id"] != hex || one["title"] != "One" || strings.Contains(text, "/api/v1/image") || !strings.Contains(text, `src="http://127.0.0.1`) {
		t.Errorf("article %v", one)
	}
	if one["origin"].(map[string]any)["streamId"] != feed || !strings.Contains(fmt.Sprint(one["categories"]), "label/Tech") || strings.Contains(fmt.Sprint(one["categories"]), gRead+"]") {
		t.Errorf("article %v", one)
	}
	if out := app.must(200, "POST", "/reader/api/0/stream/items/contents", url.Values{}); !json.Valid([]byte(out)) {
		t.Errorf("no articles: %s", out)
	}

	// The same streams, whole and in pages, from the oldest too.
	for _, stream := range []string{gAll, feed, "user/-/label/Tech", "user/1/label/Tech", ""} {
		if n := len(app.get("stream/contents/" + stream + "?n=10")["items"].([]any)); n != 2 {
			t.Errorf("%q: %d", stream, n)
		}
	}
	page := app.get("stream/contents?n=1&r=o&s=" + gAll)
	next := app.get("stream/contents?n=1&r=o&s=" + gAll + "&c=" + page["continuation"].(string))
	if a, b := page["items"].([]any)[0].(map[string]any)["title"], next["items"].([]any)[0].(map[string]any)["title"]; a == b {
		t.Errorf("pages %v %v", a, b)
	}
	// What is new since the app's last look is what arrived since then, however old it is.
	now := time.Now()
	if got := app.ids(fmt.Sprintf("s=%s&ot=%d", gAll, now.Add(-time.Hour).Unix())); len(got) != 2 {
		t.Errorf("since an hour ago %v", got)
	}
	if got := app.ids(fmt.Sprintf("s=%s&ot=%d", gAll, now.Add(time.Hour).Unix())); len(got) != 0 {
		t.Errorf("since later %v", got)
	}
	for _, unknown := range []string{"feed/none", "user/-/state/com.google/whatever", "nonsense"} {
		app.must(404, "GET", "/reader/api/0/stream/items/ids?s="+unknown, nil)
	}
	if got := app.ids("s=user/-/label/Nothing"); len(got) != 0 {
		t.Errorf("an unknown label lists %v", got)
	}

	// What is put off is not among the unread here either, and marking it unread brings it back.
	b.must(204, "PATCH", "/api/v1/items/1", map[string]any{"later": "someday"})
	if got := app.ids("s=" + gAll + "&xt=" + gRead); len(got) != 1 {
		t.Errorf("unread %v", got)
	}
	if got := app.ids("s=" + gAll + "&xt=user/-/state/com.google/unread"); len(got) != 1 {
		t.Errorf("read %v", got)
	}
	if n := app.get("unread-count?output=json")["max"]; n != float64(1) {
		t.Errorf("count %v", n)
	}
	app.must(200, "POST", "/reader/api/0/edit-tag", url.Values{"i": {hex}, "r": {gRead}, "T": {"x"}})
	if it, err := s.Store.Item(t.Context(), 1); err != nil || !it.UnreadAt(now) {
		t.Errorf("still put off: %v %v", it, err)
	}
}

func TestAnAppChangesThings(t *testing.T) {
	s, b, app, password := withApp(t)
	app.signIn(password)
	item := func(id int) map[string]any {
		return b.must(200, "GET", fmt.Sprintf("/api/v1/items/%d", id), nil)["item"].(map[string]any)
	}
	id := func(n int) string { return fmt.Sprint(appItemBase + n) }
	mark := func(form url.Values) { t.Helper(); app.must(200, "POST", "/reader/api/0/edit-tag", form) }
	opened := func(n int64) bool {
		it, err := s.Store.Item(t.Context(), n)
		return err == nil && it.Opened
	}

	// Read one by one counts as opened; many at once does not.
	mark(url.Values{"i": {id(1), id(2)}, "a": {gRead}})
	if opened(1) || opened(2) || len(app.ids("s="+gRead)) != 2 {
		t.Error("marked together")
	}
	mark(url.Values{"i": {id(1), id(2)}, "r": {gRead}})
	mark(url.Values{"i": {id(1)}, "a": {gRead}})
	if !opened(1) || item(1)["read"] != true || item(2)["read"] == true {
		t.Error("marked alone")
	}

	// Starred is kept in the memory; taking the star off keeps what the person wrote there.
	mark(url.Values{"i": {id(1), id(2), id(99)}, "a": {gStarred}})
	kept := int64(item(1)["kept"].(float64))
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/memory/%d", kept), map[string]any{"note": "mine"})
	mark(url.Values{"i": {id(1), id(2)}, "r": {gStarred}})
	if item(1)["kept"] == nil || item(2)["kept"] != nil {
		t.Errorf("kept %v %v", item(1)["kept"], item(2)["kept"])
	}
	if got := app.ids("s=" + gStarred); len(got) != 1 || got[0] != id(1) {
		t.Errorf("starred %v", got)
	}

	// A label is a collection, unless it is a folder's.
	mark(url.Values{"i": {id(2)}, "a": {"user/-/label/To quote"}})
	if got := app.ids("s=user/-/label/To%20quote"); len(got) != 1 || got[0] != id(2) {
		t.Errorf("collection %v", got)
	}
	if tags := fmt.Sprint(app.get("tag/list?output=json")["tags"]); !strings.Contains(tags, "map[id:user/-/label/Tech type:folder]") || !strings.Contains(tags, "map[id:user/-/label/To quote type:tag]") {
		t.Errorf("tags %s", tags)
	}
	app.must(400, "POST", "/reader/api/0/disable-tag", url.Values{"s": {"user/-/label/To quote"}})
	app.must(400, "POST", "/reader/api/0/edit-tag", url.Values{"i": {id(2)}, "a": {"user/-/label/" + strings.Repeat("é", labelMost+1)}})
	mark(url.Values{"i": {id(2)}, "a": {"user/-/label/" + strings.Repeat("é", labelMost)}})
	mark(url.Values{"i": {id(2)}, "r": {"user/-/label/" + strings.Repeat("é", labelMost)}})

	// All read, up to when the app last looked.
	mark(url.Values{"i": {id(1), id(2)}, "r": {gRead}})
	past := fmt.Sprint(time.Now().Add(-time.Hour).UnixMicro())
	app.must(200, "POST", "/reader/api/0/mark-all-as-read", url.Values{"s": {gAll}, "ts": {past}})
	if n := len(app.ids("s=" + gAll + "&xt=" + gRead)); n != 2 {
		t.Errorf("what arrived later was marked: %d", n)
	}
	app.must(400, "POST", "/reader/api/0/mark-all-as-read", url.Values{})
	app.must(200, "POST", "/reader/api/0/mark-all-as-read", url.Values{"s": {"user/-/label/Tech"}})
	if n := len(app.ids("s=" + gAll + "&xt=" + gRead)); n != 0 {
		t.Errorf("%d left", n)
	}
}

func TestAnAppChangesSources(t *testing.T) {
	_, b, app, password := withApp(t)
	app.signIn(password)
	source := func() map[string]any {
		return b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)
	}
	feed := "feed/" + source()["id"].(string)
	address := source()["url"].(string)
	edit := func(status int, form url.Values) {
		t.Helper()
		app.must(status, "POST", "/reader/api/0/subscription/edit", form)
	}

	edit(200, url.Values{"ac": {"edit"}, "s": {feed}, "t": {"Mine"}})
	if source()["name"] != "Mine" || source()["folder"] != "Tech" {
		t.Errorf("renamed %v", source())
	}
	// Out of another folder leaves it where it is.
	edit(200, url.Values{"ac": {"edit"}, "s": {feed}, "r": {"user/-/label/Other"}})
	edit(200, url.Values{"ac": {"edit"}, "s": {"feed/" + address}, "a": {"user/-/label/News"}, "r": {"user/-/label/Tech"}})
	if source()["name"] != "Mine" || source()["folder"] != "News" {
		t.Errorf("moved %v", source())
	}
	app.must(200, "POST", "/reader/api/0/rename-tag", url.Values{"s": {"user/-/label/News"}, "dest": {"user/-/label/Daily"}})
	if source()["folder"] != "Daily" {
		t.Errorf("folder %v", source())
	}
	app.must(200, "POST", "/reader/api/0/disable-tag", url.Values{"s": {"user/-/label/Daily"}})
	if source()["folder"] != "" {
		t.Errorf("folder %v", source())
	}
	edit(400, url.Values{"ac": {"explode"}, "s": {feed}})
	edit(400, url.Values{"ac": {"edit"}})
	edit(404, url.Values{"ac": {"edit"}, "s": {"feed/none"}})

	edit(200, url.Values{"ac": {"unsubscribe"}, "s": {feed}})
	if n := len(app.get("subscription/list")["subscriptions"].([]any)); n != 0 {
		t.Errorf("%d followed", n)
	}
	// From a site's address, as in the app.
	added := app.must(200, "POST", "/reader/api/0/subscription/quickadd", url.Values{"quickadd": {strings.TrimSuffix(address, "feed.xml")}})
	if !strings.Contains(added, `"streamId":"`+feed+`"`) {
		t.Errorf("added %s", added)
	}
	if out := app.must(200, "POST", "/reader/api/0/subscription/quickadd", url.Values{"quickadd": {"not an address"}}); !strings.Contains(out, `"numResults":0`) {
		t.Errorf("nonsense added: %s", out)
	}
	edit(200, url.Values{"ac": {"subscribe"}, "s": {"feed/" + address}, "a": {"user/-/label/Back"}, "t": {"Again"}})
	if source()["folder"] != "Back" || source()["name"] != "Again" {
		t.Errorf("followed again %v", source())
	}
}

// A list longer than what is read at once comes whole and in order.
func TestAnAppAsksForManyArticles(t *testing.T) {
	s, _, app, password := withApp(t)
	app.signIn(password)
	subs, err := s.Store.Subscriptions(t.Context(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	many := make([]store.NewItem, 3*appWhole+7)
	for i := range many {
		many[i] = store.NewItem{GUID: fmt.Sprint("many", i), URL: fmt.Sprint("http://site/many/", i), Content: "<p>text</p>"}
	}
	if _, err := s.Store.AddItems(t.Context(), subs[0].ID, many, time.Now()); err != nil {
		t.Fatal(err)
	}
	w := app.send("GET", "/reader/api/0/stream/contents/"+gAll+"?n=1000", nil)
	var out struct{ Items []appItem }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK || len(out.Items) != len(many)+2 {
		t.Fatalf("%d articles, %d, %v", len(out.Items), w.Code, err)
	}
	for i := 1; i < len(out.Items); i++ {
		if out.Items[i].ID >= out.Items[i-1].ID || out.Items[i].Title == "" {
			t.Fatalf("article %d: %v after %v", i, out.Items[i], out.Items[i-1].ID)
		}
	}
}

func TestAnAppDoesNotListWhatIsMuted(t *testing.T) {
	s, b, app, password := withApp(t)
	app.signIn(password)
	it, err := s.Store.Item(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	see := func(when string, want int) {
		t.Helper()
		unread, all := app.ids("s="+gAll+"&xt="+gRead), app.ids("s="+gAll)
		if n := app.get("unread-count?output=json")["max"]; len(unread) != want || len(all) != want || n != float64(want) {
			t.Errorf("%s: unread %v, all %v, count %v, want %d", when, unread, all, n, want)
		}
	}
	see("before", 2)
	mute := b.must(201, "POST", "/api/v1/mutes", map[string]string{"words": `title:"` + it.Title + `"`, "for": "week"})["mute"].(map[string]any)
	see("muted", 1)

	// Marking everything read in the app does not touch what it does not show.
	app.must(200, "POST", "/reader/api/0/mark-all-as-read", url.Values{"s": {gAll}})
	b.must(200, "DELETE", "/api/v1/mutes/"+mute["id"].(string), nil)
	if got := app.ids("s=" + gAll + "&xt=" + gRead); len(got) != 1 {
		t.Errorf("after the mute ended, unread %v", got)
	}
}
