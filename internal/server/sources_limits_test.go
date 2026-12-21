package server

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// An OPML list is checked as the fetcher would check its addresses, and stops at the most sources a server follows.
func TestImportChecksAddressesAndStopsAtTheLimit(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.Client = outbound.New("test", false) // the local network is not allowed, as by default
	owner := &browser{t: t, s: s}
	owner.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "ada@example.com", "name": "Ada", "password": "a long password"})
	out := owner.must(200, "POST", "/api/v1/opml", `<opml version="2.0"><body>
<outline text="A" xmlUrl="https://a.example/feed"/>
<outline text="Router" xmlUrl="http://192.168.1.1/feed"/>
<outline text="Here" xmlUrl="http://localhost:9000/feed"/>
<outline text="Metadata" xmlUrl="http://169.254.169.254/latest"/>
</body></opml>`)
	if out["added"] != 1.0 || out["skipped"] != 3.0 || out["full"] != false {
		t.Fatalf("import %v", out)
	}

	now := time.Now()
	for i := range store.MaxSources - 1 {
		if _, err := s.Store.Subscribe(t.Context(), fmt.Sprintf("https://s%d.example/feed", i), "s", "", "", now); err != nil {
			t.Fatal(err)
		}
	}
	// Following again one already followed is fine; a new one is refused.
	if _, err := s.Store.Subscribe(t.Context(), "https://a.example/feed", "A", "", "News", now); err != nil {
		t.Fatalf("again: %v", err)
	}
	out = owner.must(200, "POST", "/api/v1/opml", `<opml version="2.0"><body><outline text="B" xmlUrl="https://b.example/feed"/><outline text="C" xmlUrl="https://c.example/feed"/></body></opml>`)
	if out["added"] != 0.0 || out["skipped"] != 2.0 || out["full"] != true || !strings.Contains(out["message"].(string), "at most") {
		t.Fatalf("import past the limit %v", out)
	}
	if out := owner.must(409, "POST", "/api/v1/sources", map[string]string{"url": "https://d.example/feed"}); out["error"].(map[string]any)["code"] != "too_many_sources" {
		t.Fatalf("follow past the limit %v", out)
	}
}
