package server

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestImportParts(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := s.Now()
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s, kind: "application/octet-stream"}
	b.must(401, "POST", partsPath, "PK")
	b.kind = ""
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.kind = "application/octet-stream"
	send := func(file string, size int) string {
		t.Helper()
		id, at := "", 0
		for at < len(file) {
			to := partsPath
			if id != "" {
				to = fmt.Sprintf("%s?upload=%s&at=%d", partsPath, id, at)
			}
			r := b.must(200, "POST", to, file[at:min(at+size, len(file))])
			id, at = r["upload"].(string), int(r["size"].(float64))
		}
		return id
	}

	file := packed(t, "part_000000.csv", "title,url,time_added,tags,status\nOne,https://example.com/1,1400000000,,unread\nTwo,https://example.com/2,1400000001,,unread\n")
	id := send(file, 50)
	// The answer to a part was lost: it is sent again, also as a smaller one, and nothing changes.
	if r := b.must(200, "POST", partsPath+"?upload="+id+"&at=50", file[50:75]); r["size"] != float64(len(file)) {
		t.Fatalf("sent again: %v", r)
	}
	// A hole, or no place at all.
	b.must(409, "POST", fmt.Sprintf("%s?upload=%s&at=%d", partsPath, id, len(file)+1), "x")
	b.must(409, "POST", partsPath+"?upload="+id, "x")
	b.must(404, "POST", partsPath+"?upload=another&at=0", "x")
	b.must(413, "POST", fmt.Sprintf("%s?upload=%s&at=%d", partsPath, id, maxImport), "x")
	b.must(413, "POST", partsPath, strings.Repeat("x", maxPart+1))

	// Seen, then brought in, without sending it again; then it is gone.
	if p := b.must(200, "POST", importPath+"/preview?uploads="+id, nil); p["from"] != "Pocket" || p["added"] != 2.0 {
		t.Fatalf("preview %v", p)
	}
	// As the app asks: soon answered, and the same request again waits for the same work.
	s.answersIn, b.prefer = 0, "respond-async"
	var r map[string]any
	for r == nil || r["waiting"] == true {
		_, r = b.call("POST", importPath+"?uploads="+id, nil)
	}
	b.prefer = ""
	if r["added"] != 2.0 {
		t.Fatalf("import %v", r)
	}
	b.must(404, "POST", importPath+"?uploads="+id, nil)

	// One that is refused stays, for the file that goes with it.
	bad := send("not a file of theirs", 50)
	b.must(400, "POST", importPath+"?uploads="+bad, nil)
	b.must(400, "POST", importPath+"?uploads="+bad, nil)
	b.must(400, "POST", importPath+"?uploads="+bad+","+bad+","+bad, nil)

	// The oldest gives way, and what is left goes after an hour.
	now = now.Add(time.Minute)
	kept := []string{send("one", 50), send("two", 50), send("three", 50)}
	b.must(404, "POST", importPath+"?uploads="+bad, nil)
	s.uploads.sweep(now.Add(uploadLasts - time.Second))
	b.must(400, "POST", importPath+"?uploads="+kept[0], nil)
	s.uploads.sweep(now.Add(uploadLasts))
	b.must(404, "POST", importPath+"?uploads="+kept[0], nil)
	if n := len(s.uploads.all); n != 0 {
		t.Errorf("%d left", n)
	}
	if left, err := os.ReadDir(s.Store.Dir()); err != nil {
		t.Fatal(err)
	} else {
		for _, f := range left {
			if strings.HasPrefix(f.Name(), ".import-") {
				t.Errorf("%s is still there", f.Name())
			}
		}
	}
}

// The zip of a Reader library waits for its list, and is not sent again.
func TestImportPartsLibrary(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.kind = "application/octet-stream"
	const one = "01hzzzzzzzzzzzzzzzzzzzzzz1"
	zip := b.must(200, "POST", partsPath, packed(t, "Library/A letter ("+one+").html", "<p>"+strings.Repeat("Words of a letter. ", 20)+"</p>"))["upload"].(string)
	if r := b.must(400, "POST", importPath+"/preview?uploads="+zip, nil); r["error"].(map[string]any)["code"] != "reader_list" {
		t.Fatalf("the zip alone: %v", r)
	}
	list := b.must(200, "POST", partsPath, "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\nA letter,https://example.com/letter,"+one+",[],2026-01-02 10:00:00+00:00,0,new,True\n")["upload"].(string)
	if r := b.must(200, "POST", importPath+"/preview?uploads="+zip+","+list, nil); r["withText"] != 1.0 || r["later"] != 1.0 {
		t.Fatalf("with its list: %v", r)
	}
}
