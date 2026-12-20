package server

import (
	"context"
	"testing"
	"time"
)

func TestFetching(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	id := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)["id"].(string)
	b.must(200, "POST", "/api/v1/sources/"+id+"/refresh", nil)
	wanted := func() time.Duration {
		d, err := s.Store.WantedEvery(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	f := b.must(200, "GET", "/api/v1/fetching", nil)
	if f["every"].(float64) != 30 || len(f["choices"].([]any)) != 7 || wanted() != 30*time.Minute {
		t.Fatalf("the default is every 30 minutes: %v", f)
	}
	b.must(400, "PUT", "/api/v1/fetching", map[string]int{"every": 7})
	b.must(400, "PUT", "/api/v1/fetching", map[string]int{"every": 0})
	if f := b.must(200, "PUT", "/api/v1/fetching", map[string]int{"every": 60}); f["every"].(float64) != 60 || wanted() != time.Hour {
		t.Fatalf("every hour: %v", f)
	}

	// One source more often than the rest, and it is due by then.
	src := b.must(200, "PUT", "/api/v1/sources/"+id+"/every", map[string]int{"every": 15})["sources"].([]any)[0].(map[string]any)
	last, _ := time.Parse(time.RFC3339, src["lastFetch"].(string))
	next, _ := time.Parse(time.RFC3339, src["nextFetch"].(string))
	if src["every"].(float64) != 15 || wanted() != 15*time.Minute || next.Sub(last) > 15*time.Minute {
		t.Fatalf("every 15 minutes: %v", src)
	}
	b.must(400, "PUT", "/api/v1/sources/"+id+"/every", map[string]int{"every": 5})
	b.must(404, "PUT", "/api/v1/sources/nope/every", map[string]int{"every": 15})
	b.must(200, "PUT", "/api/v1/sources/"+id+"/every", map[string]int{"every": 0})
	if wanted() != time.Hour {
		t.Fatalf("back to the person's default: %v", wanted())
	}

	// Everything now, except what was just fetched.
	if r := b.must(202, "POST", "/api/v1/sources/refresh", nil); r["due"].(float64) != 0 {
		t.Fatalf("just fetched: %v", r)
	}
	s.Now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if r := b.must(202, "POST", "/api/v1/sources/refresh", nil); r["due"].(float64) != 1 {
		t.Fatalf("due now: %v", r)
	}
}
