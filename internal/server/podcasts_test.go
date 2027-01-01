package server

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// picture is a PNG of one colour.
func picture(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{200, 40, 40, 255})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// Podcasts have a place of their own: their episodes are in no list of articles, and are found by who looks for them.
func TestPodcastsApart(t *testing.T) {
	cover := picture(t, 1500, 1000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		episode := func(n int) string {
			return fmt.Sprintf(`<item><title>Episode %d</title><guid>e%d</guid><description>About the sea.</description><enclosure url="/%d.mp3" type="audio/mpeg" length="1"/></item>`, n, n, n)
		}
		switch r.URL.Path {
		case "/pod":
			fmt.Fprintf(w, `<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Pod</title>
				<description>&lt;p&gt;Voices from the sea.&lt;/p&gt;</description><image><url>/small.png</url></image><itunes:image href="/cover.png"/>%s%s</channel></rss>`, episode(1), episode(2))
		case "/blog":
			fmt.Fprint(w, `<rss version="2.0"><channel><title>Blog</title><item><title>Article</title><guid>a</guid><description>About the sea.</description></item></channel></rss>`)
		case "/empty":
			fmt.Fprint(w, `<rss version="2.0"><channel><title>Empty</title></channel></rss>`)
		case "/cover.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(cover)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	for _, path := range []string{"/pod", "/blog", "/empty"} {
		id := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": srv.URL + path})["source"].(map[string]any)["id"].(string)
		b.must(200, "POST", "/api/v1/sources/"+id+"/refresh", nil)
	}
	sources := map[string]map[string]any{}
	for _, it := range b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any) {
		sources[it.(map[string]any)["title"].(string)] = it.(map[string]any)
	}
	pod := sources["Pod"]
	if pod["podcast"] != true || pod["episodes"] != 2.0 || pod["unread"] != 2.0 || pod["about"] != "Voices from the sea." || sources["Blog"]["podcast"] != nil {
		t.Errorf("sources: %v", sources)
	}
	// The app tells a source with nothing yet, which says nothing of its folder, by it having no last item.
	if empty := sources["Empty"]; empty["podcast"] != nil || empty["last"] != nil || sources["Blog"]["last"] == nil {
		t.Errorf("sources: %v", sources)
	}

	ids := map[string]int64{}
	expect := func(query string, want ...string) {
		t.Helper()
		got := []string{}
		for _, it := range b.must(200, "GET", "/api/v1/items?"+query, nil)["items"].([]any) {
			it := it.(map[string]any)
			got = append(got, it["title"].(string))
			ids[it["title"].(string)] = int64(it["id"].(float64))
			if episode := it["enclosureUrl"] != nil; episode != (it["picture"] == pod["picture"]) {
				t.Errorf("%s has the picture %v", it["title"], it["picture"])
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v, not %v", query, got, want)
		}
	}
	podcast := pod["id"].(string)
	expect("show=unread", "Article")
	expect("show=all", "Article")
	expect("show=recent")
	expect("show=episodes", "Episode 1", "Episode 2")
	expect("show=all&source="+podcast, "Episode 1", "Episode 2")
	expect("show=all&q=sea", "Article", "Episode 1", "Episode 2")
	expect("show=all&q=kind:podcast", "Episode 1", "Episode 2")

	// Marking every article read leaves the episodes to hear, and marking a podcast's leaves none.
	last := slices.Max([]int64{ids["Article"], ids["Episode 1"], ids["Episode 2"]})
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"upTo": last})
	expect("show=unread")
	expect("show=episodes", "Episode 1", "Episode 2")
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "list_articles", map[string]any{"show": "all"}); failed || len(out["articles"].([]any)) != 1 {
		t.Errorf("list_articles: %v", out)
	}
	if out, failed := tool(t, agent, "list_sources", nil); failed || !strings.Contains(fmt.Sprint(out), "podcast:true") {
		t.Errorf("list_sources: %v", out)
	}
	// Every episode at once leaves the articles, and those of another folder.
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": []int64{ids["Article"]}, "read": false})
	if n := b.must(200, "POST", "/api/v1/items/read", map[string]any{"upTo": last, "episodes": true, "folder": "Elsewhere"})["marked"]; n != 0.0 {
		t.Errorf("marked %v of another folder", n)
	}
	if n := b.must(200, "POST", "/api/v1/items/read", map[string]any{"upTo": last, "episodes": true})["marked"]; n != 2.0 {
		t.Errorf("marked %v episodes", n)
	}
	expect("show=episodes")
	expect("show=unread", "Article")
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"ids": []int64{ids["Episode 1"], ids["Episode 2"]}, "read": false})
	expect("show=episodes", "Episode 1", "Episode 2")
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"upTo": last, "source": podcast})
	expect("show=episodes")

	// The cover, as it is and small; the second time the small one is the one kept.
	size := func(path string) string {
		t.Helper()
		w, _ := b.call("GET", path, nil)
		c, kind, err := image.DecodeConfig(w.Body)
		if w.Code != 200 || err != nil {
			t.Fatalf("%s: %d %v", path, w.Code, err)
		}
		return fmt.Sprintf("%s %dx%d", kind, c.Width, c.Height)
	}
	address := pod["picture"].(string)
	for _, path := range []string{address + "&w=640", address, address + "&w=640", address + "&w=9"} {
		want := "png 1500x1000"
		if strings.HasSuffix(path, "640") {
			want = "jpeg 640x426"
		}
		if got := size(path); got != want {
			t.Errorf("%s: %s, not %s", path, got, want)
		}
	}
	srv.Close()
	if got := size(address + "&w=640"); got != "jpeg 640x426" {
		t.Errorf("kept: %s", got)
	}
}

// What cannot be made smaller stays as it is.
func TestSmallerPictures(t *testing.T) {
	for name, body := range map[string][]byte{"small": picture(t, 640, 10), "no picture": []byte("<svg/>"), "cut": picture(t, 900, 900)[:200]} {
		if _, ok := smaller(body, coverSide); ok {
			t.Errorf("%s was drawn again", name)
		}
	}
	// A header that says more pixels than the server draws is not believed: nothing is decoded.
	huge := picture(t, 700, 700)
	copy(huge[16:24], []byte{0, 0, 0xff, 0xff, 0, 0, 0xff, 0xff})
	if _, ok := smaller(huge, coverSide); ok {
		t.Error("a huge one was drawn again")
	}
	if _, ok := smaller(picture(t, 3001, 3000), coverSide); ok {
		t.Error("one larger than a cover may be was drawn again")
	}
	if small, ok := smaller(picture(t, 3000, 1), coverSide); !ok {
		t.Error("a line was not")
	} else if c, _, err := image.DecodeConfig(bytes.NewReader(small)); err != nil || c.Width != 640 || c.Height != 1 {
		t.Errorf("a line became %v %v", c, err)
	}
}

// A picture is drawn again a few lines at a time: each part stays in its place, on white where it was transparent, and
// the whole picture is never in memory a second time.
func TestSmallerPicturePlaces(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3000, 2999))
	corners := map[image.Point]color.NRGBA{{X: 0, Y: 0}: {200, 40, 40, 255}, {X: 1, Y: 0}: {40, 200, 40, 255}, {X: 0, Y: 1}: {40, 40, 200, 255}, {X: 1, Y: 1}: {}}
	for y := range 2999 {
		for x := range 3000 {
			img.SetNRGBA(x, y, corners[image.Pt(x/1500, y/1500)])
		}
	}
	var body bytes.Buffer
	if err := png.Encode(&body, img); err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	small, ok := smaller(body.Bytes(), coverSide)
	runtime.ReadMemStats(&after)
	if !ok {
		t.Fatal("not drawn again")
	}
	if took := (after.TotalAlloc - before.TotalAlloc) >> 20; took > 50 { // 35 for the picture itself
		t.Errorf("took %d MB", took)
	}
	out, err := jpeg.Decode(bytes.NewReader(small))
	if err != nil {
		t.Fatal(err)
	}
	for corner, want := range corners {
		if want.A == 0 {
			want = color.NRGBA{255, 255, 255, 255}
		}
		r, g, b, _ := out.At(160+320*corner.X, 160+318*corner.Y).RGBA()
		for i, d := range []int{int(r>>8) - int(want.R), int(g>>8) - int(want.G), int(b>>8) - int(want.B)} {
			if d < -4 || d > 4 {
				t.Errorf("%v: colour %d is %d away from %v", corner, i, d, want)
			}
		}
	}
}
