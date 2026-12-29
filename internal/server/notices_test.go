package server

import (
	"fmt"
	"testing"
	"time"
)

func TestSourcesNotifyEachArticle(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	service := newPushService(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)["id"].(string)
	there := allow(t, s, b, service)

	// The phone is another sign-in: its app has the widget's key, and is a device once the person allows it.
	phone := &browser{t: t, s: s}
	phone.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	app := &browser{t: t, s: s, token: phone.must(200, "POST", "/api/v1/widget/key", nil)["key"].(string)}

	clock := time.Now()
	s.Now = func() time.Time { return clock }
	arrive := func(count int32) {
		t.Helper()
		n.Store(count)
		b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	}
	pass := func() []pushed {
		t.Helper()
		clock = clock.Add(tellPass)
		if err := s.tellPass(t.Context()); err != nil {
			t.Fatal(err)
		}
		got, _ := service.taken(t, there)
		return got
	}
	upTo := any(nil)
	news := func() []any {
		t.Helper()
		path := "/api/v1/widget/news"
		if upTo != nil {
			path += fmt.Sprintf("?after=%v", upTo)
		}
		r := app.must(200, "GET", path, nil)
		if r["on"] == true {
			upTo = r["upTo"]
		}
		return r["news"].([]any)
	}
	notify := func(who *browser, status int, on bool) map[string]any {
		t.Helper()
		return who.must(status, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "notify": on})
	}

	// Off until turned on, and then not for what was there before.
	arrive(8)
	if got := pass(); len(got) != 0 {
		t.Fatalf("it does not notify: %v", got)
	}
	notify(&browser{t: t, s: s}, 401, true)
	if list := notify(b, 200, true)["sources"].([]any); list[0].(map[string]any)["notify"] != true {
		t.Fatalf("source %v", list[0])
	}
	if got := pass(); len(got) != 0 {
		t.Fatalf("there before: %v", got)
	}

	// Not allowed: the key says nothing. Allowed: it starts from now.
	arrive(9)
	if got := pass(); len(got) != 1 {
		t.Fatalf("notified %v", got)
	}
	if r := app.must(200, "GET", "/api/v1/widget/news?after=0", nil); r["on"] != false || len(r["news"].([]any)) != 0 {
		t.Fatalf("not allowed: %v", r)
	}
	if d := phone.must(200, "PUT", "/api/v1/push/device", map[string]any{"app": true})["device"].(map[string]any); d["app"] != true || d["here"] != true {
		t.Fatalf("device %v", d)
	}
	phone.must(404, "POST", "/api/v1/push/test", nil)
	if got := news(); len(got) != 0 {
		t.Fatalf("before it was allowed: %v", got)
	}

	// Each article is its own notification, the newest last; the app asks for the same, once.
	arrive(11)
	got := pass()
	if len(got) != 2 || got[0].Title != "News" || got[0].Body != "Startup 9 raises funding round" || got[1].Body != "Startup 10 raises funding round" ||
		got[0].Item == 0 || got[0].Source != "" || got[0].Watcher != "" {
		t.Fatalf("notified %+v", got)
	}
	before := upTo
	told := news()
	if len(told) != 2 || told[1].(map[string]any)["body"] != got[1].Body || told[1].(map[string]any)["item"] != float64(got[1].Item) || told[1].(map[string]any)["tag"] != fmt.Sprintf("item-%d", got[1].Item) {
		t.Fatalf("the app is told %v", told)
	}
	if again := news(); len(again) != 0 {
		t.Fatalf("told twice: %v", again)
	}
	// An answer that was lost is there again, without what was read meanwhile.
	upTo = before
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": []int64{got[0].Item}})
	if told := news(); len(told) != 1 || told[0].(map[string]any)["body"] != got[1].Body {
		t.Fatalf("read meanwhile: %v", told)
	}

	// Many together are one, which opens the source.
	arrive(16)
	if got := pass(); len(got) != 1 || got[0].Source != src || got[0].Item != 0 || got[0].Body != "Startup 15 raises funding round (+4)" {
		t.Fatalf("many: %+v", got)
	}
	if told := news(); len(told) != 1 || told[0].(map[string]any)["source"] != src {
		t.Fatalf("many in the app: %v", told)
	}

	// Not on a muted subject.
	b.must(201, "POST", "/api/v1/mutes", map[string]any{"words": "funding", "for": "week"})
	arrive(17)
	if got := pass(); len(got) != 0 {
		t.Fatalf("muted: %v", got)
	}

	// Removed from the other device, the app is told to stop. It goes with its sign-in too.
	devices := b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any)
	if len(devices) != 2 || devices[1].(map[string]any)["sentAt"] == nil {
		t.Fatalf("devices %v", devices)
	}
	b.must(204, "DELETE", "/api/v1/push/devices/"+devices[1].(map[string]any)["id"].(string), nil)
	if r := app.must(200, "GET", "/api/v1/widget/news?after=0", nil); r["on"] != false {
		t.Fatalf("removed: %v", r)
	}
	b.must(401, "GET", "/api/v1/widget/news", nil)
}

func TestTheAppIsToldWhatWatchersFound(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)["id"].(string)
	b.must(200, "PUT", "/api/v1/push/device", map[string]any{"app": true})
	app := &browser{t: t, s: s, token: b.must(200, "POST", "/api/v1/widget/key", nil)["key"].(string)}
	id := b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": "funding", "name": "Money", "notify": true})["watcher"].(map[string]any)["id"].(string)
	clock := time.Now()
	s.Now = func() time.Time { return clock }
	for _, count := range []int32{8, 9} {
		n.Store(count)
		b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
		clock = clock.Add(tellEvery + time.Minute)
		if err := s.tellPass(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	news := func() []any { return app.must(200, "GET", "/api/v1/widget/news?after=0", nil)["news"].([]any) }
	if got := news(); len(got) != 1 || got[0].(map[string]any)["watcher"] != id || got[0].(map[string]any)["tag"] != id || got[0].(map[string]any)["body"] != "Startup 8 raises funding round (+2)" {
		t.Fatalf("the last of the watcher: %v", got)
	}
	b.must(204, "POST", "/api/v1/watchers/"+id+"/seen", nil)
	if got := news(); len(got) != 0 {
		t.Fatalf("already seen: %v", got)
	}
}

// A source just followed has not been read yet: what its first fetch brings was there before.
func TestASourceNotFetchedYetNotifiesAfterItsFirstFetch(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	ctx := t.Context()
	src, err := s.Store.Subscribe(ctx, feeds.URL, "News", "", "", s.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Store.NotifySource(ctx, src.ID, true); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{0, 2} {
		n.Store(int32(6 + 2*i))
		one, err := s.Store.Source(ctx, src.ID)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Fetcher.One(ctx, *one); err != nil {
			t.Fatal(err)
		}
		list, err := s.Store.SourcesToTell(ctx)
		if err != nil || len(list) != 1 {
			t.Fatal(list, err)
		}
		if first := list[0].From < 0; first != (want == 0) {
			t.Fatalf("fetch %d: from %d", i, list[0].From)
		}
		if err := s.tellPass(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Store.NotifySource(ctx, "nope", true); err == nil {
		t.Fatal("a source not followed")
	}
}
