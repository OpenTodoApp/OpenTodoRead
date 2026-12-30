package fetch

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"mime"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/sitemap"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

const (
	// robotsName is the name whose rules are followed in a robots.txt.
	robotsName = "OpenTodoRead"
	mapsMost   = 60 // maps read of one site
	mapLimit   = 16 << 20
	pageLimit  = 4 << 20
	// mapPause is the time between two maps.
	mapPause = time.Second
	// delayMost is the longest wait between two pages that a site may ask for.
	delayMost = 5 * time.Minute
	// pageTries is how many times an article that fails is tried.
	pageTries = 3
)

// mapsKept is Archive.Next once the maps of the site were read, and its articles wait in the store.
const mapsKept = "map"

// mapped goes on with an archive by the maps of the site: first it reads them, then an article at a time. It is as older.
func (f *Fetcher) mapped(ctx context.Context, src *store.Source, a *store.Archive) (time.Duration, error) {
	login, err := f.Store.SourceLogin(src.ID)
	if err != nil {
		return 0, storeError{err}
	}
	if a.Next == "" {
		if err := f.readMaps(ctx, src, a, login); err != nil {
			return 0, err
		}
		a.Next = mapsKept
		return 0, nil
	}
	p, err := f.Store.NextArchivePage(ctx, src.ID)
	if errors.Is(err, store.ErrNotFound) {
		a.State = store.ArchiveDone
		f.Log.Info("archive read", "source", src.URL, "articles", a.Added)
		return 0, nil
	} else if err != nil {
		return 0, storeError{err}
	}
	it, asked, failed := f.readArticle(ctx, src, p.URL, login)
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	if it != nil { // it may have moved to where another is
		if has, err := f.Store.HasAddress(ctx, src.ID, it.URL); err != nil {
			return 0, storeError{err}
		} else if has {
			it = nil
		}
	}
	if it != nil {
		added, room, err := f.Store.AddArchive(ctx, src.ID, []store.NewItem{*it}, f.Now())
		if err != nil {
			return 0, storeError{err}
		}
		a.Pages, a.Added = a.Pages+1, a.Added+added
		if !room {
			a.State = store.ArchiveFull
		}
	}
	if err := f.Store.ArchivePageRead(ctx, src.ID, p, failed != nil && p.Tries+1 < pageTries); err != nil {
		return 0, storeError{err}
	}
	return asked, failed
}

// readMaps reads the maps of the site its articles are on, and keeps the addresses that look like those the source has
// and are not among them, the newest first where the map has them so. The site's robots.txt says where its maps are, and
// what not to read.
func (f *Fetcher) readMaps(ctx context.Context, src *store.Source, a *store.Archive, login *outbound.Login) error {
	have, err := f.Store.ItemAddresses(ctx, src.ID)
	if err != nil {
		return storeError{err}
	}
	like := sitemap.Like(have[:min(200, len(have))])
	root := siteOf(have, like)
	if root == nil {
		return nil
	}
	if strings.HasPrefix(src.URL, "https:") { // a feed may still name its articles by http
		root.Scheme = "https"
	}
	get := func(address string) []byte {
		a, err := f.Client.Get(ctx, outbound.Request{URL: address, Accept: "application/xml,text/xml,text/plain,*/*;q=0.5", Proxy: src.Proxy, Login: login, Limit: mapLimit})
		if err != nil || a.Status != 200 {
			return nil
		}
		return a.Body
	}
	robots := sitemap.ReadRobots(get(under(root, "robots.txt")), robotsName)
	a.Delay = min(robots.Delay, delayMost)
	maps := robots.Maps
	if len(maps) == 0 {
		for _, name := range []string{"sitemap.xml", "sitemap_index.xml", "wp-sitemap.xml"} {
			maps = append(maps, under(root, name))
		}
	}
	known, asked := map[string]bool{}, map[string]bool{}
	for _, address := range have {
		known[sameAddress(address)] = true
	}
	var urls []string
	take := func(addresses []string) {
		for _, address := range addresses {
			u, err := url.Parse(address)
			if err != nil || !like.Has(u) || !robots.Allows(u) || known[sameAddress(address)] || len(urls) >= store.ArchiveItems {
				continue
			}
			known[sameAddress(address)] = true
			u.Scheme = root.Scheme
			urls = append(urls, u.String())
		}
	}
	for len(maps) > 0 && len(asked) < mapsMost && len(urls) < store.ArchiveItems {
		u, err := url.Parse(maps[0])
		maps = maps[1:]
		if err != nil || sitemap.Host(u) != sitemap.Host(root) {
			continue
		}
		if u.Scheme = root.Scheme; asked[u.String()] { // many a robots.txt still says http
			continue
		}
		at := u.String()
		if err := f.rest(ctx); err != nil {
			return err
		}
		asked[at] = true
		pages, more := sitemap.Read(get(at), mapLimit)
		maps = append(maps, more[:min(len(more), mapsMost)]...)
		take(pages)
	}
	if len(urls) == 0 { // no map, or none of its articles: many blogs list them all on a page
		for _, at := range listPages(src, root) {
			if u, err := url.Parse(at); err != nil || !robots.Allows(u) || sitemap.Host(u) != sitemap.Host(root) {
				continue
			}
			if err := f.rest(ctx); err != nil {
				return err
			}
			take(sitemap.Links(get(at), at))
		}
	}
	if err := f.Store.SetArchivePages(ctx, src.ID, urls); err != nil {
		return storeError{err}
	}
	return nil
}

// rest is the pause between two of the pages that say where the articles are.
func (f *Fetcher) rest(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(min(mapPause, cmp.Or(f.ArchivePause, mapPause))):
		return nil
	}
}

// listPages are the pages where a blog may list its articles.
func listPages(src *store.Source, root *url.URL) []string {
	all := []string{root.String()}
	if src.SiteURL != "" && sameAddress(src.SiteURL) != sameAddress(all[0]) {
		all = append(all, src.SiteURL)
	}
	for _, name := range []string{"archive/", "archives/", "blog/", "posts/"} {
		if at := under(root, name); !slices.ContainsFunc(all, func(a string) bool { return sameAddress(a) == sameAddress(at) }) {
			all = append(all, at)
		}
	}
	return all
}

// under is the address of a file or a folder at the root of a site.
func under(root *url.URL, name string) string {
	return (&url.URL{Scheme: root.Scheme, Host: root.Host, Path: "/" + name}).String()
}

// siteOf is the root of the site the articles are on; nil when like knows none.
func siteOf(addresses []string, like *sitemap.Articles) *url.URL {
	if like == nil {
		return nil
	}
	for _, address := range addresses {
		if u, err := url.Parse(address); err == nil && like.Has(u) {
			return &url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/"}
		}
	}
	return nil
}

// sameAddress is an address as two are compared: without its scheme, www and what says nothing.
func sameAddress(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	return sitemap.Host(u) + "/" + strings.Join(strings.FieldsFunc(u.EscapedPath(), func(r rune) bool { return r == '/' }), "/") + "?" + sitemap.Query(u)
}

// readArticle reads an article from its page. Without one, an error says that the site failed, and may not another time;
// none, that the page is no article, or does not say when it came out.
func (f *Fetcher) readArticle(ctx context.Context, src *store.Source, address string, login *outbound.Login) (it *store.NewItem, asked time.Duration, err error) {
	a, err := f.Client.Get(ctx, outbound.Request{URL: address, Accept: "text/html,application/xhtml+xml;q=0.9", Proxy: src.Proxy, Login: login, Limit: pageLimit})
	switch {
	case errors.Is(err, outbound.ErrRefused):
		return nil, 0, nil
	case err != nil:
		return nil, 0, err
	case a.Status == 404 || a.Status == 410:
		return nil, 0, nil
	case a.Status != 200:
		return nil, outbound.RetryAfter(a.RetryAfter, f.Now()), fmt.Errorf("the server answered %d", a.Status)
	}
	if kind, _, _ := mime.ParseMediaType(a.ContentType); !slices.Contains([]string{"", "text/html", "application/xhtml+xml"}, kind) {
		return nil, 0, nil
	}
	if strings.Trim(a.URL.Path, "/") == "" { // gone, and sent to the first page of the site
		return nil, 0, nil
	}
	address = a.URL.String()
	signer := f.Signer
	if login != nil {
		signer = signer.Of(src.ID)
	}
	p, err := content.ReadPage(a.Body, a.ContentType, a.URL, signer)
	if err != nil || p.Text == "" || p.Title == "" {
		return nil, 0, nil //nolint:nilerr // it is no article: nothing to try again
	}
	if p.Published.IsZero() {
		if p.Published = feed.DateOf(a.Body, a.ContentType, a.URL); p.Published.IsZero() {
			return nil, 0, nil
		}
	}
	return &store.NewItem{GUID: address, URL: address, Title: p.Title, Author: p.Author, Content: p.Safe, Summary: content.Shorten(p.Text, 280),
		Text: p.Text, Published: p.Published, Picture: content.Picture(p.Safe)}, 0, nil
}
