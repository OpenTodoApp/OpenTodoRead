package fetch

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// TestFindOnRealSites measures how often Find ends at a feed, from addresses as a person would type them. It asks real
// sites, so it runs only by hand: OTR_SITES=sites go test ./internal/fetch -run RealSites -v
// testdata/sites.tsv is the list Find was made with, testdata/sites-new.tsv one it was judged by afterwards.
func TestFindOnRealSites(t *testing.T) {
	want := os.Getenv("OTR_SITES")
	if want == "" {
		t.Skip("asks real sites: set OTR_SITES")
	}
	list, err := os.ReadFile("testdata/" + want + ".tsv")
	if err != nil {
		t.Fatal(err)
	}
	f := &Fetcher{Client: outbound.New("Mozilla/5.0 (compatible; FeedReader/1.0)", false), Now: time.Now}
	proxy := os.Getenv("OTR_SITES_PROXY") // for a machine that reaches the internet only through one
	if proxy != "" {
		at, err := outbound.ParseProxy(proxy)
		if err != nil {
			t.Fatal(err)
		}
		f.Client.Through(at)
		f.Client.Lookup = func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil // the proxy resolves the names
		}
	}
	type kindCount struct{ feed, page, none int }
	var mu sync.Mutex
	var wg sync.WaitGroup
	var lines []string
	kinds, all := map[string]*kindCount{}, kindCount{}
	free := make(chan struct{}, 24)
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		kind, address, ok := strings.Cut(line, "\t")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		wg.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			began := time.Now()
			found, err := f.find(ctx, address, "", nil, proxy != "")
			took := time.Since(began).Round(100 * time.Millisecond)
			mu.Lock()
			defer mu.Unlock()
			k := kinds[kind]
			if k == nil {
				k = &kindCount{}
				kinds[kind] = k
			}
			switch {
			case err != nil:
				k.none++
				all.none++
				why := err.Error()
				if errors.Is(err, ErrNoFeed) {
					why = "no feed, no articles"
				}
				lines = append(lines, fmt.Sprintf("NONE\t%s\t%s\t%s\t%v", kind, address, why, took))
			case found.List != "":
				k.page++
				all.page++
				lines = append(lines, fmt.Sprintf("PAGE\t%s\t%s\t%q %d\t%v", kind, address, found.Title, len(found.Feed.Items), took))
			case found.Silent:
				k.feed++
				all.feed++
				lines = append(lines, fmt.Sprintf("WAIT\t%s\t%s\t%s %q\t%v", kind, address, found.URL, found.Title, took))
			default:
				k.feed++
				all.feed++
				lines = append(lines, fmt.Sprintf("FEED\t%s\t%s\t%s %q %d\t%v", kind, address, found.URL, found.Title, len(found.Feed.Items), took))
			}
		})
	}
	wg.Wait()
	sort.Strings(lines)
	for _, l := range lines {
		fmt.Println(l)
	}
	for kind, k := range kinds {
		fmt.Printf("%-10s feed %d, page %d, none %d\n", kind, k.feed, k.page, k.none)
	}
	fmt.Printf("ALL feed %d, page %d, none %d of %d\n", all.feed, all.page, all.none, all.feed+all.page+all.none)
}
