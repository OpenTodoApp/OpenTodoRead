package fetch_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/discover"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// TestDiscoverOnTheWeb looks for sites about real subjects from pages an engine gave before (OTR_FOUND, a JSON file of
// [address, title] by query). It asks real sites, so it runs only by hand, through OTR_SITES_PROXY:
// OTR_FOUND=file OTR_SUBJECTS="en:software architecture" go test ./internal/fetch -run DiscoverOnTheWeb -v
func TestDiscoverOnTheWeb(t *testing.T) {
	file := os.Getenv("OTR_FOUND")
	if file == "" {
		t.Skip("asks real sites: set OTR_FOUND")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var pages map[string][][2]string
	if err := json.Unmarshal(raw, &pages); err != nil {
		t.Fatal(err)
	}
	at, err := outbound.ParseProxy(os.Getenv("OTR_SITES_PROXY"))
	if err != nil {
		t.Fatal(err)
	}
	f := &fetch.Fetcher{Client: outbound.New("Mozilla/5.0 (compatible; FeedReader/1.0)", false), Now: time.Now}
	f.Client.Through(at)
	f.Client.Lookup = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil // the proxy resolves the names
	}
	for _, s := range strings.Split(os.Getenv("OTR_SUBJECTS"), ",") {
		lang, subject, _ := strings.Cut(s, ":")
		began := time.Now()
		var lines []string
		err := discover.Look{
			Subject: subject, Lang: lang, Now: began,
			Search: func(_ context.Context, q string) ([]discover.Result, error) {
				var out []discover.Result
				for _, p := range pages[q] {
					out = append(out, discover.Result{URL: p[0], Title: p[1]})
				}
				if out == nil {
					return nil, fmt.Errorf("no pages for %q", q)
				}
				return out, nil
			},
			Find: f.FindThroughProxy,
			Page: func(ctx context.Context, address string) (*outbound.Answer, error) {
				return f.Client.Get(ctx, outbound.Request{URL: address, Proxy: true})
			},
			Known: func(string) bool { return false },
		}.Sites(t.Context(), func(s discover.Site) {
			lines = append(lines, fmt.Sprintf("%5.1fs %-45s %-40.40q by %v", time.Since(began).Seconds(), s.URL, s.Title, s.By))
		})
		sort.Sort(sort.Reverse(sort.StringSlice(lines)))
		fmt.Printf("## %s: %d in %.0fs, %v\n%s\n", subject, len(lines), time.Since(began).Seconds(), err, strings.Join(lines, "\n"))
	}
}
