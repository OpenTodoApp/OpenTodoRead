package readlater

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

func pack(t *testing.T, files ...string) *bytes.Reader {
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
	return bytes.NewReader(b.Bytes())
}

func TestPocket(t *testing.T) {
	r := pack(t,
		"pocket/part_000000.csv", "\ufefftitle,url,time_added,tags,status\n\"Bread, slowly\",https://a.example/bread,1400000000,food|slow  food|food,unread\nhttps://b.example/,https://b.example/,,,archive\n",
		"pocket/part_000001.csv", "title,url,time_added,cursor,tags,status\nThird,https://c.example/3,1500000000,xyz,sea,archive\n,,,,,\n",
		"pocket/notes.csv", "day,what\n1,mine\n",
		"pocket/annotations/part_000000.json", `[{"url":"https://a.example/bread","title":"Bread","highlights":[{"quote":"Wait a day.","created_at":1400000100}]},{"url":"https://d.example/only-marked","title":"Marked","highlights":[]}]`,
		"__MACOSX/pocket/._part_000000.csv", "junk")
	f, err := Open(r, r.Size())
	if err != nil {
		t.Fatal(err)
	}
	if f.From != Pocket || len(f.Links) != 4 {
		t.Fatalf("%s: %+v", f.From, f.Links)
	}
	a, b, c := f.Links[0], f.Links[1], f.Links[2]
	if a.Title != "Bread, slowly" || a.Saved.Unix() != 1400000000 || fmt.Sprint(a.Tags) != "[food slow food]" || len(a.Tags) != 2 ||
		len(a.Quotes) != 1 || a.Quotes[0].Text != "Wait a day." || a.Quotes[0].At.Unix() != 1400000100 {
		t.Errorf("first: %+v", a)
	}
	if !b.Saved.IsZero() || b.Tags != nil || fmt.Sprint(c.Tags) != "[sea]" || f.Links[3].URL != "https://d.example/only-marked" {
		t.Errorf("others: %+v", f.Links[1:])
	}

	// A list on its own, as the person may have unpacked it.
	one := strings.NewReader("title,url,time_added,tags,status\nA,https://a.example/,1,,unread\n")
	if f, err := Open(one, one.Size()); err != nil || len(f.Links) != 1 || f.From != Pocket {
		t.Errorf("csv: %v %v", f, err)
	}
}

func TestOmnivore(t *testing.T) {
	r := pack(t,
		"metadata_0_to_2.json", `[{"id":"1","slug":"tides-19","title":"Tides","description":null,"author":"Ada","url":"https://a.example/tides","state":"Archived","readingProgress":100,"thumbnail":null,"labels":["sea","moon"],"savedAt":"2024-10-18T20:44:54.069Z","updatedAt":"2024-10-18T20:44:54.069Z","publishedAt":"2024-10-08T19:19:56.000Z"},
			{"id":"2","slug":"paper","title":"Paper","url":"https://b.example/p.pdf","labels":null,"savedAt":"2024-01-01T00:00:00.000Z","publishedAt":null}]`,
		"content/tides-19.html", `<p>Old</p>`,
		"content/tides-19.html", `<p>The tide <img src="https://proxy-prod.omnivore-image-cache.app/0x0,sAbC-_=/https://a.example/moon.png"></p>`,
		"content/paper.pdf", "%PDF",
		"highlights/tides-19.md", "About it all\n\n\n\n> The **tide** turns\n> twice [a day](https://x.example/day) \n\n#sea\n\nCheck this\n\n> Second one ")
	f, err := Open(r, r.Size())
	if err != nil {
		t.Fatal(err)
	}
	if f.From != Omnivore || len(f.Links) != 2 {
		t.Fatalf("%s: %+v", f.From, f.Links)
	}
	a, b := f.Links[0], f.Links[1]
	if a.Title != "Tides" || a.Author != "Ada" || fmt.Sprint(a.Tags) != "[sea moon]" || a.Note != "About it all" ||
		!a.Saved.Equal(time.Date(2024, 10, 18, 20, 44, 54, 69e6, time.UTC)) || a.Published.IsZero() || !a.HasPage() {
		t.Errorf("first: %+v", a)
	}
	if len(a.Quotes) != 2 || a.Quotes[0].Text != "The **tide** turns twice a day" || a.Quotes[0].Note != "#sea\n\nCheck this" || a.Quotes[1].Text != "Second one" {
		t.Errorf("highlights: %+v", a.Quotes)
	}
	if page := f.Page(&a); page != `<p>The tide <img src="https://a.example/moon.png"></p>` {
		t.Errorf("page: %s", page)
	}
	if b.HasPage() || f.Page(&b) != "" || !b.Published.IsZero() {
		t.Errorf("a file: %+v", b)
	}
}

func TestNotTheirs(t *testing.T) {
	for name, r := range map[string]*bytes.Reader{
		"empty":       bytes.NewReader(nil),
		"text":        bytes.NewReader([]byte("just some words")),
		"another csv": bytes.NewReader([]byte("name,url\nx,https://a.example\n")),
		"another zip": pack(t, "readme.txt", "hello", "list.csv", "a,b\n"),
		"broken zip":  bytes.NewReader([]byte("PK\x03\x04 and nothing else")),
		"broken list": pack(t, "metadata_0_to_1.json", "{"),
	} {
		if _, err := Open(r, r.Size()); !errors.Is(err, ErrUnknown) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLimits(t *testing.T) {
	r := pack(t, "metadata_0_to_1.json", `[{"slug":"big","url":"https://a.example/"},{"slug":"small","url":"https://b.example/"}]`,
		"content/big.html", strings.Repeat("a", maxPage+1), "content/small.html", "<p>b</p>")
	f, err := Open(r, r.Size())
	if err != nil {
		t.Fatal(err)
	}
	if page := f.Page(&f.Links[0]); page != "" {
		t.Errorf("a page of %d", len(page))
	}
	f.left = 3 // no more is unpacked than was agreed
	if page := f.Page(&f.Links[1]); page != "" {
		t.Errorf("beyond the limit: %q", page)
	}
	many := []byte("url,time_added\n" + strings.Repeat("https://a.example/,1\n", MaxLinks+1))
	if _, err := Open(bytes.NewReader(many), int64(len(many))); !errors.Is(err, ErrTooMany) {
		t.Errorf("many links: %v", err)
	}
}
