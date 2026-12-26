package readlater

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func open(t *testing.T, s string) *File {
	t.Helper()
	f, err := Open(strings.NewReader(s), int64(len(s)))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestClippings(t *testing.T) {
	f := open(t, strings.ReplaceAll("\ufeffThe Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Highlight on page 12 | Location 170-172 | Added on Sunday, May 1, 2016 10:00:05 PM\n\nEverything must change\n==========\n"+
		"\ufeffThe Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Highlight on page 12 | Location 170-173 | Added on Sunday, May 1, 2016 10:01:00 PM\n\nEverything must change so that everything can stay the same.\n==========\n"+
		"\ufeffThe Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Note on page 12 | Location 173 | Added on Sunday, May 1, 2016 10:02:00 PM\n\nTancredi says it.\n==========\n"+
		"\ufeffThe Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Bookmark on page 20 | Location 300 | Added on Sunday, May 1, 2016 10:03:00 PM\n\n\n==========\n"+
		"\ufeffThe Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Highlight Loc. 1234-45 | Added on Sunday, May 1, 2016 10:03:00 PM\n\n <You have reached the clipping limit for this item>\n==========\n"+
		"Le città invisibili (Einaudi) (Italo Calvino)\n- La tua evidenziazione a pagina 5 | posizione 70-72 | Aggiunto in data martedì 3 marzo 2020 09:05:00\n\nD'una città non godi le sette meraviglie\n==========\n"+
		"Le città invisibili (Einaudi) (Italo Calvino)\n- La tua nota a pagina 90 | posizione 900 | Aggiunto in data martedì 3 marzo 2020 09:06:00\n\nRileggere\n==========\n"+
		"Senza autore\n- Ihre Markierung bei Position 10-11 | Hinzugefügt am Mittwoch, 4. Dezember 2019 08:00:00\n\nWort\n==========\n", "\n", "\r\n"))
	if f.From != Kindle || len(f.Links) != 0 || len(f.Books) != 3 {
		t.Fatalf("%+v", f)
	}
	b := f.Books[0]
	if b.Title != "The Leopard" || b.Author != "Giuseppe Tomasi di Lampedusa" || len(b.Quotes) != 1 {
		t.Fatalf("%+v", b)
	}
	if q := b.Quotes[0]; !strings.HasSuffix(q.Text, "stay the same.") || q.Note != "Tancredi says it." || !q.At.Equal(time.Date(2016, 5, 1, 22, 1, 0, 0, time.UTC)) {
		t.Errorf("made longer, with its note: %+v", q)
	}
	b = f.Books[1]
	if b.Title != "Le città invisibili (Einaudi)" || b.Author != "Italo Calvino" || b.Note != "Rileggere" || !b.Quotes[0].At.Equal(time.Date(2020, 3, 3, 9, 5, 0, 0, time.UTC)) {
		t.Errorf("%+v", b)
	}
	if b = f.Books[2]; b.Title != "Senza autore" || b.Author != "" || b.Quotes[0].At.Month() != time.December {
		t.Errorf("%+v", b)
	}
}

func TestClippingDays(t *testing.T) {
	for in, want := range map[string]string{
		" Added on Friday, 12 August 2022 12:05:00 AM":         "2022-08-12T00:05:00Z",
		" Ajouté le mardi 14 février 2023 18:30:10":            "2023-02-14T18:30:10Z",
		" Añadido el lunes, 5 de septiembre de 2022 7:01:02":   "2022-09-05T07:01:02Z",
		" 添加于 2016年5月1日星期日 下午10:00:00":                         "0001-01-01T00:00:00Z",
		" Added on Friday, 99 August 2022 12:05:00 AM, or not": "0001-01-01T00:00:00Z",
	} {
		if got := dayOf(in).Format(time.RFC3339); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}

func TestReadwise(t *testing.T) {
	f := open(t, "\ufeffHighlight,Book Title,Book Author,Amazon Book ID,Note,Color,Tags,Location Type,Location,Highlighted at,Document tags\n"+
		"\"First, words\",Dune,Frank Herbert,B00,mine,yellow,\"fear, mind\",location,12,2023-06-22 15:38:57+00:00,\n"+
		"Second,Dune,Frank Herbert,B00,,,,location,20,not a day,\n,Dune,Frank Herbert,,only a note,,,,,,\n")
	if f.From != Readwise || len(f.Books) != 1 || len(f.Books[0].Quotes) != 2 {
		t.Fatalf("%+v", f)
	}
	if q := f.Books[0].Quotes[0]; q.Text != "First, words" || q.Note != "mine\n#fear #mind" || q.At.Year() != 2023 {
		t.Errorf("%+v", q)
	}
	// The shape it takes in, which other apps write too; what has an address is a link.
	f = open(t, "Highlight,Title,Author,URL,Note,Location,Date\nA,Post,Ada,https://a.example/1,,,2024-01-02\nB,Post,Ada,https://a.example/1,,,\nC,Book,Bo,,,,\n")
	if len(f.Links) != 1 || len(f.Links[0].Quotes) != 2 || f.Links[0].Saved.Year() != 2024 || len(f.Books) != 1 {
		t.Errorf("%+v", f)
	}
	f = open(t, "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\nA page,https://a.example/2,x,\"['go', 'sea ports']\",2024-05-06 07:08:09+00:00,0.5,later,True\n")
	if l := f.Links[0]; f.From != Readwise || f.Feed != 0 || l.Title != "A page" || strings.Join(l.Tags, "|") != "go|sea ports" || l.Saved.Year() != 2024 {
		t.Errorf("%+v", l)
	}
}

// The articles of a Reader's feeds are counted, not brought in, and are not too many.
func TestReaderFeeds(t *testing.T) {
	head := "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\n"
	var rows strings.Builder
	for _, at := range []string{"new", "later", "shortlist", "archive", "feed", "Feed", ""} {
		rows.WriteString("A,https://a.example/" + at + ",x,,2024-05-06 07:08:09+00:00,0,\"" + at + "\",True\n")
	}
	f := open(t, head+rows.String())
	var got []string
	for _, l := range f.Links {
		got = append(got, strings.TrimPrefix(l.URL, "https://a.example/"))
	}
	if strings.Join(got, "|") != "new|later|shortlist|archive|" || f.Feed != 2 {
		t.Errorf("%v, %d of feeds", got, f.Feed)
	}
	f = open(t, head+strings.Repeat("A,https://a.example/1,x,,,0,feed,True\n", MaxLinks+1))
	if len(f.Links) != 0 || f.Feed != MaxLinks+1 {
		t.Errorf("%d links, %d of feeds", len(f.Links), f.Feed)
	}
}

// The list and the zip of a Reader library, in any order; the zip says nothing without the list.
func TestReaderLibrary(t *testing.T) {
	const a, b, c = "01habcdefghjkmnpqrstvwxyz0", "01habcdefghjkmnpqrstvwxyz1", "01habcdefghjkmnpqrstvwxyz2"
	list := "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\n" +
		"One,https://a.example/1," + a + ",,,0,new,True\nTwo,private://read/2," + b + ",,,0,archive,True\nThree,https://a.example/3," + c + ",,,0,feed,True\n"
	z := pack(t, "Library/One ("+a+").html", "<p>One</p>", "Library/Two (part (1)) ("+b+").epub", "PK two", "Feed/Three ("+c+").html", "<p>Three</p>", "Library/Four.html", "x")
	files := io.NewSectionReader(z, 0, z.Size())
	rows := io.NewSectionReader(strings.NewReader(list), 0, int64(len(list)))
	for _, two := range [][2]*io.SectionReader{{rows, files}, {files, rows}} {
		f, err := OpenLibrary(two[0], two[1])
		if err != nil || len(f.Links) != 2 || f.Feed != 1 {
			t.Fatalf("%+v %v", f, err)
		}
		one, two := &f.Links[0], &f.Links[1]
		if !one.Unread || one.HasFile() || f.Page(one) != "<p>One</p>" || two.Unread || two.HasPage() || !two.HasFile() {
			t.Errorf("%+v %+v", one, two)
		}
		if name, file, err := f.Original(two, 100); err != nil || !strings.HasSuffix(name, ".epub") || string(file) != "PK two" {
			t.Errorf("%q %q %v", name, file, err)
		}
		if _, _, err := f.Original(two, 3); err == nil {
			t.Error("a file larger than allowed")
		}
	}
	if _, err := Open(z, z.Size()); !errors.Is(err, ErrNoList) {
		t.Errorf("alone: %v", err)
	}
	for _, two := range [][2]*io.SectionReader{{rows, rows}, {files, files}} {
		if _, err := OpenLibrary(two[0], two[1]); !errors.Is(err, ErrUnknown) {
			t.Errorf("two of a kind: %v", err)
		}
	}
}

func TestReaderAddress(t *testing.T) {
	for in, want := range map[string]string{
		"https://a.example/1":                               "https://a.example/1",
		"https://a.example/1?__readwiseLocation=":           "https://a.example/1",
		"https://a.example/1?rw_tt_thread=True&id=2#part":   "https://a.example/1?id=2#part",
		"https://a.example/1?id=2&rw_yt_language=en&page=3": "https://a.example/1?id=2&page=3",
		"https://a.example/1?rw_a=1&rw_b=2":                 "https://a.example/1",
		"https://a.example/1?crw_a=1":                       "https://a.example/1?crw_a=1",
	} {
		if got := readerAddress(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

func TestTooManyHighlights(t *testing.T) {
	s := "Highlight,Title\n" + strings.Repeat("a,b\n", MaxQuotes+1)
	if _, err := Open(strings.NewReader(s), int64(len(s))); !errors.Is(err, ErrTooMany) {
		t.Errorf("%v", err)
	}
	if s = "T (A)\n- x\n\n\n=========="; true {
		if _, err := Open(strings.NewReader(s), int64(len(s))); !errors.Is(err, ErrUnknown) {
			t.Errorf("nothing highlighted: %v", err)
		}
	}
}
