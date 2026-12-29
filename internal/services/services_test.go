package services_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/services"
	"github.com/OpenTodoApp/OpenTodoRead/internal/services/servicestest"
)

var out = outbound.New("test", true)

func thing() services.Thing {
	at := time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)
	return services.Thing{ID: 7, Title: "Why SQLite", URL: "https://example.com/a", Read: "https://read.test/memory?kept=7", Source: "News, daily",
		Category: "Tech/Data", KeptAt: at, Highlights: []services.Highlight{{ID: 1, Quote: "Small <b> & $fast$", Note: "yes"}}, Text: "The text."}
}

func notion(t *testing.T) (*servicestest.Notion, *services.Notion) {
	fake := servicestest.NewNotion(t)
	n := &services.Notion{Out: out, Base: fake.URL, Token: "ntn_good", Words: services.WordsIn("en"), Pace: time.Millisecond}
	name, pages, err := n.Account(t.Context())
	if err != nil || name != "Ada's notes" || len(pages) != 2 || pages[0].ID != services.Workspace || pages[1].Title != "Reading" {
		t.Fatalf("account: %q %v %v", name, pages, err)
	}
	if n.DB, err = n.Make(t.Context(), "p-reading"); err != nil {
		t.Fatal(err)
	}
	if err := n.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	return fake, n
}

func TestNotion(t *testing.T) {
	fake, n := notion(t)
	it := thing()
	first, err := n.Put(t.Context(), it, nil)
	if err != nil || first.Ref == "" || first.Stamp == "" || len(first.Marks) != 1 {
		t.Fatalf("made: %+v %v", first, err)
	}
	page := fake.Pages[0]
	if want := "## Highlights\n\n> Small \\<b> & \\$fast\\$\n\nyes\n\n## Text\n\nThe text."; page.Markdown != want {
		t.Fatalf("page:\n%s", page.Markdown)
	}
	source := page.Properties[fake.Columns["Source"]]["select"].(map[string]any)["name"]
	if source != "News  daily" || page.Properties[fake.Columns["Published"]]["date"] != nil || page.Properties[fake.Columns["Address"]]["url"] != it.URL {
		t.Fatalf("columns: %v", page.Properties)
	}

	// Nobody touched it: it is written again whole.
	it.Highlights = append(it.Highlights, services.Highlight{ID: 2, Quote: "Second"})
	second, err := n.Put(t.Context(), it, &first)
	if err != nil || !strings.Contains(page.Markdown, "> Second\n\n## Text") {
		t.Fatalf("again: %v\n%s", err, page.Markdown)
	}

	// The person wrote in it, and took a column away: what they wrote stays, and only the new passage is added.
	fake.Do(func() { page.Markdown = "My own words"; delete(fake.Columns, "Author") })
	if err := n.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	it.Highlights = append(it.Highlights, services.Highlight{ID: 3, Quote: "Third"})
	third, err := n.Put(t.Context(), it, &second)
	if err != nil || third.Stamp != "" || page.Markdown != "My own words\n\n> Third\n\n" {
		t.Fatalf("added: %+v %v\n%q", third, err, page.Markdown)
	}
	if _, err = n.Put(t.Context(), it, &third); err != nil || strings.Count(page.Markdown, "Third") != 1 {
		t.Fatalf("added twice: %v %q", err, page.Markdown)
	}

	fake.Do(func() { page.Trash = true })
	if _, err = n.Put(t.Context(), it, &third); !errors.Is(err, services.ErrRemoved) {
		t.Fatalf("deleted there: %v", err)
	}
	fake.Do(func() { fake.Gone = true })
	if err := n.Ready(t.Context()); !errors.Is(err, services.ErrPlace) {
		t.Fatalf("no database: %v", err)
	}
}

func TestNotionWhenThingsGoWrong(t *testing.T) {
	fake, n := notion(t)
	fake.Do(func() { fake.Lose = true })
	if _, err := n.Put(t.Context(), thing(), nil); err == nil {
		t.Fatal("the answer was lost")
	}
	got, err := n.Put(t.Context(), thing(), &services.Sent{})
	if err != nil || got.Ref != "page1" || len(fake.Pages) != 1 {
		t.Fatalf("found again: %+v %v, %d pages", got, err, len(fake.Pages))
	}

	fake.Do(func() { fake.NoText = "odd" })
	odd := thing()
	odd.ID, odd.Text = 8, "odd text"
	if got, err = n.Put(t.Context(), odd, nil); err != nil || strings.Contains(fake.Pages[1].Markdown, "odd") {
		t.Fatalf("without its text: %+v %v", got, err)
	}
	odd.Highlights[0].Quote = "odd too"
	var no *services.Refused
	if _, err = n.Put(t.Context(), odd, nil); !errors.As(err, &no) || !strings.Contains(no.Why, "markdown") {
		t.Fatalf("refused: %v", err)
	}
	long := thing()
	long.Text = strings.Repeat("Много слов.\n\n", 40_000)
	if _, err = n.Put(t.Context(), long, nil); err != nil || len(fake.Pages[2].Markdown) < 200_000 {
		t.Fatalf("long: %v", err)
	}
	for status, want := range map[int]error{429: services.ErrBusy, 529: services.ErrBusy, 403: services.ErrRights, 404: services.ErrPlace} {
		fake.Do(func() { fake.Say = status })
		if _, err = n.Put(t.Context(), thing(), nil); !errors.Is(err, want) {
			t.Errorf("%d: %v", status, err)
		}
	}
	if _, err = n.Make(t.Context(), "p-none"); !errors.Is(err, services.ErrPlace) {
		t.Errorf("no such page: %v", err)
	}
	n.Token = "ntn_bad"
	if _, _, err = n.Account(t.Context()); !errors.Is(err, services.ErrToken) {
		t.Errorf("token: %v", err)
	}
}

func TestFolder(t *testing.T) {
	fake := servicestest.NewFolder(t)
	f, err := services.NewFolder(out, fake.URL+"/dav/Read", "ada", "app-pass")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Ready(t.Context()); !errors.Is(err, services.ErrPlace) {
		t.Fatalf("not there: %v", err)
	}
	if err := f.Open(t.Context()); err != nil || !fake.Dirs["/dav/Read/"] {
		t.Fatalf("made: %v", err)
	}
	it := thing()
	it.Title = "../Why: SQLite?"
	first, err := f.Put(t.Context(), it, nil)
	const at = "/dav/Read/2026-12-29 Why SQLite (7).md"
	if err != nil || !strings.Contains(fake.Files[at], "\n## Highlights\n\n> Small <b> & $fast$\n\nyes\n") {
		t.Fatalf("%v %v", err, fake.Files)
	}
	// A new title keeps the file; a lost answer makes no second one.
	it.Title = "Another"
	fake.Do(func() { fake.Lose = true })
	if _, err = f.Put(t.Context(), it, &first); err == nil {
		t.Fatal("the answer was lost")
	}
	if len(fake.Files) != 1 || !strings.Contains(fake.Files[at], "# Another") {
		t.Fatalf("files: %v", fake.Files)
	}
	second, err := f.Put(t.Context(), it, nil)
	if err != nil || second.Stamp == "" { // named by its new title now, as after connecting again
		t.Fatalf("again: %+v %v", second, err)
	}
	third, err := f.Put(t.Context(), it, nil)
	if err != nil || third.Stamp != second.Stamp || len(fake.Files) != 2 {
		t.Fatalf("the same file: %+v %v", third, err)
	}

	name := "/dav/Read/" + third.Ref
	fake.Do(func() { fake.Files[name] = "mine\n" })
	it.Highlights = append(it.Highlights, services.Highlight{ID: 2, Quote: "Second"})
	fourth, err := f.Put(t.Context(), it, &third)
	if err != nil || fourth.Stamp != "" || fake.Files[name] != "mine\n\n> Second\n\n" {
		t.Fatalf("added: %+v %v %q", fourth, err, fake.Files[name])
	}
	fake.Do(func() { delete(fake.Files, name) })
	if _, err = f.Put(t.Context(), it, &fourth); !errors.Is(err, services.ErrRemoved) {
		t.Fatalf("deleted there: %v", err)
	}

	bad, _ := services.NewFolder(out, fake.URL+"/dav/Read", "ada", "no")
	if err := bad.Open(t.Context()); !errors.Is(err, services.ErrToken) {
		t.Errorf("password: %v", err)
	}
	deep, _ := services.NewFolder(out, fake.URL+"/dav/none/Read", "ada", "app-pass")
	if err := deep.Open(t.Context()); !errors.Is(err, services.ErrPlace) {
		t.Errorf("no parent: %v", err)
	}
	for _, address := range []string{"", "ftp://x/y", "https://example.com", "https://a:b@example.com/x"} {
		if _, err := services.NewFolder(out, address, "a", "b"); !errors.Is(err, services.ErrAddress) {
			t.Errorf("%q: %v", address, err)
		}
	}
	if _, err := services.NewFolder(outbound.New("test", false), "http://127.0.0.1/dav", "a", "b"); !errors.Is(err, outbound.ErrRefused) {
		t.Errorf("a private address: %v", err)
	}
}

func TestHook(t *testing.T) {
	status := 200
	var got []map[string]any
	var ids []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var v map[string]any
		_ = json.Unmarshal(raw, &v)
		got, ids = append(got, v), append(ids, r.Header.Get("Webhook-Id"))
		if r.Header.Get("Webhook-Signature") != "signed" {
			t.Error("not signed")
		}
		w.WriteHeader(status)
	}))
	defer srv.Close()
	h := &services.Hook{Out: out, URL: srv.URL, Now: time.Now, Sign: func(string, time.Time, []byte) string { return "signed" }}
	if err := h.Try(t.Context()); err != nil || got[0]["type"] != "test" {
		t.Fatalf("try: %v %v", err, got)
	}
	for range 2 {
		if _, err := h.Put(t.Context(), thing(), nil); err != nil {
			t.Fatal(err)
		}
	}
	if d := got[1]["data"].(map[string]any); got[1]["type"] != "kept.saved" || d["title"] != "Why SQLite" || d["readUrl"] == "" || ids[1] != ids[2] {
		t.Fatalf("saved: %v %v", got[1], ids)
	}
	if err := h.Forgotten(t.Context(), 7); err != nil || got[3]["type"] != "kept.removed" {
		t.Fatalf("removed: %v %v", err, got)
	}
	for code, want := range map[int]error{401: services.ErrToken, 410: services.ErrPlace, 429: services.ErrBusy} {
		status = code
		if err := h.Try(t.Context()); !errors.Is(err, want) {
			t.Errorf("%d: %v", code, err)
		}
	}
	status = 413
	var no *services.Refused
	if _, err := h.Put(t.Context(), thing(), nil); !errors.As(err, &no) {
		t.Errorf("too large: %v", err)
	}
	if _, err := services.CheckHook(out, "file:///etc/passwd"); !errors.Is(err, services.ErrAddress) {
		t.Error("not http")
	}
}
