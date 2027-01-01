package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Other RSS apps (OpenSpec: rss-apps) reach Read through the Google Reader API, the one they already speak with
// FreshRSS, Miniflux and others. Google never described it and closed it in 2013: what counts is what the apps send
// and read, so the answers have the shape of FreshRSS's, which most apps are tried against. Read's own API is /api/v1.
//
// What the words mean here: a feed is a source, a folder's label its folder, any other label a collection, starred is
// kept in the memory, and read is whatever is not among Read's unread, so what was put off is read until it comes back.
const (
	appLogin = "/accounts/ClientLogin"
	appAPI   = "/reader/api/0/"
	// appBase is where FreshRSS has all this. Many apps add it to the address, or ask for it.
	appBase = "/api/greader.php"
	// maxAppBody fits the ids of the 10,000 articles that some apps name at once.
	maxAppBody = 2 << 20
	// appArticles is the most articles in a list, and appUsual how many when the app does not say.
	appArticles, appUsual = 10_000, 20
	// appIDs is the most ids in a list: some apps ask for every id at once and never for a second page.
	appIDs = 100_000
	// appWhole is how many articles are read from the database at once to be written out.
	appWhole = 50
)

func (s *Server) appRoutes() {
	s.handle("GET "+appBase, public("an app asks whether the address is right; it says nothing").demoDenied(), s.appHere)
	s.handle("POST "+appLogin, public("an RSS app signs in with an app password").demoDenied(), s.appSignIn)
	app := rssApp.demoDenied()
	s.handle("GET "+appAPI+"token", app, s.appToken)
	s.handle("GET "+appAPI+"user-info", app, s.appUser)
	s.handle("GET "+appAPI+"subscription/list", app, s.appSources)
	s.handle("POST "+appAPI+"subscription/edit", app, s.appEditSource)
	s.handle("POST "+appAPI+"subscription/quickadd", app, s.appAddSource)
	s.handle("GET "+appAPI+"tag/list", app, s.appTags)
	s.handle("POST "+appAPI+"rename-tag", app, s.appRenameFolder)
	s.handle("POST "+appAPI+"disable-tag", app, s.appRemoveFolder)
	s.handle("GET "+appAPI+"unread-count", app, s.appUnread)
	s.handle("GET "+appAPI+"stream/items/ids", app, s.appItemIDs)
	s.handle("GET "+appAPI+"stream/items/contents", app, s.appItems)
	s.handle("POST "+appAPI+"stream/items/contents", app, s.appItems)
	s.handle("GET "+appAPI+"stream/contents", app, s.appStream)
	s.handle("GET "+appAPI+"stream/contents/{stream...}", app, s.appStream)
	s.handle("POST "+appAPI+"edit-tag", app, s.appMark)
	s.handle("POST "+appAPI+"mark-all-as-read", app, s.appMarkAll)
}

// forApps says whether a request is for the routes of other RSS apps.
func forApps(r *http.Request) bool {
	return r.URL.Path == appLogin || strings.HasPrefix(r.URL.Path, appAPI)
}

// withoutAppBase takes FreshRSS's folder off an address, so that an app finds the same routes with it and without, also
// when the app adds it to an address that has it already, or a second "/".
func withoutAppBase(r *http.Request) *http.Request {
	path, raw := r.URL.Path, r.URL.RawPath
	for {
		var cut string
		switch {
		case strings.HasPrefix(path, appBase+"/"):
			cut = appBase
		case strings.HasPrefix(path, "//"):
			cut = "/"
		}
		if cut == "" {
			break
		}
		path, raw = path[len(cut):], strings.TrimPrefix(raw, cut)
	}
	out := *r
	u := *r.URL
	u.Path, u.RawPath = path, raw
	out.URL = &u
	if path == r.URL.Path || !forApps(&out) {
		return r
	}
	return &out
}

var (
	errAppPassword = &failure{http.StatusUnauthorized, "app_password",
		"Sign in with an app password, made in Read under Settings › Connected apps. Your account's password and tokens do not work here."}
	errCollectionHere = &failure{http.StatusBadRequest, "collection", "Folders can be renamed and removed from here, collections only in Read."}
)

// appVisitor is who calls the routes of other RSS apps. It looks at nothing but the app password.
func (s *Server) appVisitor(r *http.Request) (*visitor, error) {
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "GoogleLogin auth=")
	if !ok {
		return nil, errAppPassword
	}
	if _, err := s.Store.UseAppPassword(r.Context(), secret, s.Now()); errors.Is(err, store.ErrNotFound) {
		return nil, errAppPassword
	} else if err != nil {
		return nil, err
	}
	return &visitor{token: true}, nil
}

func plain(w http.ResponseWriter, text string) error {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err := w.Write([]byte(text)) // #nosec G705 -- plain text, with nosniff
	return err
}

func (s *Server) appHere(w http.ResponseWriter, _ *http.Request, _ *visitor) error {
	return plain(w, "OK")
}

// appSignIn checks an app password. What the app then sends with every request is the same password: it is random and
// opens nothing else, and removing it signs the app out. The name does not matter, because Read has one person.
func (s *Server) appSignIn(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	if err := appForm(r); err != nil {
		return err
	}
	// From the body first. FeedFlow writes it in the address, and by then it has been sent: refusing would protect nothing.
	// Read logs the route, never the address.
	secret, err := s.Store.UseAppPassword(r.Context(), r.FormValue("Passwd"), s.Now())
	if errors.Is(err, store.ErrNotFound) {
		return errAppPassword
	} else if err != nil {
		return err
	}
	return plain(w, "SID="+secret+"\nLSID=null\nAuth="+secret+"\n")
}

// appForm reads a form as apps send it, in either of the two ways.
func appForm(r *http.Request) error {
	err := r.ParseMultipartForm(maxAppBody) // #nosec G120 -- ServeHTTP limits the body to maxAppBody
	if errors.Is(err, http.ErrNotMultipart) {
		err = nil
	}
	var large *http.MaxBytesError
	if err != nil && !errors.As(err, &large) {
		return errUnclear
	}
	return err
}

// appToken answers the token apps must send back with a change. It protected Google's cookie from other sites; no
// cookie counts here, so Read never checks it. It has the 57 characters some apps expect.
func (s *Server) appToken(w http.ResponseWriter, _ *http.Request, _ *visitor) error {
	return plain(w, strings.Repeat("Z", 57)+"\n")
}

func (s *Server) appUser(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	o, err := s.Store.Owner(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"userId": "1", "userName": o.Name, "userProfileId": "1", "userEmail": o.Email})
	return nil
}

// The ids of streams.
const (
	appState   = "user/-/state/com.google/"
	appLabel   = "user/-/label/"
	appFeed    = "feed/"
	appAll     = appState + "reading-list"
	appRead    = appState + "read"
	appUnread  = appState + "unread"
	appStarred = appState + "starred"
)

// appStreamID is a stream's id with "-" for the user, whom apps also name by the id of user-info.
func appStreamID(id string) string {
	rest, ok := strings.CutPrefix(id, "user/")
	if !ok {
		return id
	}
	_, rest, _ = strings.Cut(rest, "/")
	return "user/-/" + rest
}

// appItemBase is added to the ids of articles, so that they have 16 digits as FreshRSS's do: Readrops counts on it to
// tell a decimal id from a hexadecimal one, and so does appItemID.
const appItemBase = 1_000_000_000_000_000

// appItemID reads an article's id in the ways apps write it: decimal, or hexadecimal in 16 digits, with or without
// "tag:google.com,2005:reader/item/" before. 0 when it is none of these.
func appItemID(typed string) int64 {
	digits := typed[strings.LastIndexByte(typed, '/')+1:]
	base := 10
	if len(digits) < len(typed) || strings.HasPrefix(digits, "0") {
		base = 16
	}
	n, err := strconv.ParseInt(digits, base, 64)
	if err != nil || n <= appItemBase {
		return 0
	}
	return n - appItemBase
}

func appItemIDs(typed []string) []int64 {
	ids := make([]int64, 0, min(len(typed), appArticles))
	for _, t := range typed {
		if id := appItemID(t); id != 0 && len(ids) < appArticles {
			ids = append(ids, id)
		}
	}
	return ids
}

// appTime reads a moment that apps write in seconds or, some of them, in thousandths or millionths; zero for none.
func appTime(typed string) (time.Time, error) {
	if typed == "" || typed == "0" {
		return time.Time{}, nil
	}
	n, err := strconv.ParseInt(typed, 10, 64)
	switch {
	case err != nil || n < 0:
		return time.Time{}, errUnclear
	case n < 1e11:
		return time.Unix(n, 0), nil
	case n < 1e14:
		return time.UnixMilli(n), nil
	case n < 1e17:
		return time.UnixMicro(n), nil
	}
	return time.Unix(0, n), nil
}

// appQuery is what a stream lists. An unknown one lists nothing, rather than everything.
func (s *Server) appQuery(ctx context.Context, stream string) (q store.Query, err error) {
	q.Now, q.Followed, q.WithEpisodes = s.Now(), true, true
	stream = appStreamID(stream)
	switch stream {
	case "", appAll:
		return q, nil
	case appStarred: // also from a source not followed any more
		q.Kept, q.Followed = true, false
		return q, nil
	case appRead:
		q.Read = true
		return q, nil
	case appUnread:
		q.Unread = true
		return q, nil
	}
	if feed, ok := strings.CutPrefix(stream, appFeed); ok {
		q.SourceID, err = s.appSourceID(ctx, feed)
		return q, err
	}
	name, ok := strings.CutPrefix(stream, appLabel)
	if !ok || name == "" {
		return q, errNotFound
	}
	folder, err := s.appIsFolder(ctx, name)
	if folder {
		q.Folder = name
	} else {
		q.Label = name
	}
	return q, err
}

// appSourceID finds a source by its id or, as some apps name it, by its feed's address.
func (s *Server) appSourceID(ctx context.Context, feed string) (string, error) {
	id := feed
	if strings.Contains(feed, ":") {
		src, err := s.Store.SourceByURL(ctx, feed)
		if errors.Is(err, store.ErrNotFound) {
			return "", errNotFound
		} else if err != nil {
			return "", err
		}
		id = src.ID
	}
	if ok, err := s.Store.Follows(ctx, id); err != nil {
		return "", err
	} else if !ok {
		return "", errNotFound
	}
	return id, nil
}

// appIsFolder says whether a label is a folder. Folders and collections share the apps' labels: a folder comes first.
func (s *Server) appIsFolder(ctx context.Context, name string) (bool, error) {
	homes, err := s.Store.Homes(ctx)
	if err != nil {
		return false, err
	}
	for _, h := range homes {
		if h.Folder == name {
			return true, nil
		}
	}
	return false, nil
}

// appFind lists the ids a request asks for, and how the next page is asked, empty when there is none.
// A list is never longer than most.
func (s *Server) appFind(r *http.Request, stream string, most int) (ids []int64, next string, err error) {
	ask := r.URL.Query()
	q, err := s.appQuery(r.Context(), stream)
	if err != nil {
		return nil, "", err
	}
	for _, only := range ask["it"] {
		switch appStreamID(only) {
		case appRead:
			q.Read = true
		case appUnread:
			q.Unread = true
		case appStarred:
			q.Kept = true
		}
	}
	for _, not := range ask["xt"] {
		switch appStreamID(not) {
		case appRead:
			q.Unread = true
		case appUnread:
			q.Read = true
		case appStarred:
			q.NotKept = true
		}
	}
	// By when Read fetched them, not by when they were published: an app asks for what is new since its last look.
	if q.Fetched, err = appTime(ask.Get("ot")); err != nil {
		return nil, "", err
	}
	if q.Until, err = appTime(ask.Get("nt")); err != nil {
		return nil, "", err
	}
	n, _ := strconv.Atoi(ask.Get("n"))
	if n <= 0 {
		n = appUsual
	}
	n = min(n, most)
	past, _ := strconv.ParseInt(ask.Get("c"), 10, 64)
	ids, err = s.Store.ItemIDs(r.Context(), q, ask.Get("r") == "o", past, n)
	if err == nil && len(ids) == n {
		next = strconv.FormatInt(ids[n-1], 10)
	}
	return ids, next, err
}

func (s *Server) appItemIDs(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	ids, next, err := s.appFind(r, r.URL.Query().Get("s"), appIDs)
	if err != nil {
		return err
	}
	type ref struct {
		ID string `json:"id"`
	}
	out := struct {
		Refs []ref  `json:"itemRefs"`
		Next string `json:"continuation,omitempty"`
	}{Refs: make([]ref, len(ids)), Next: next}
	for i, id := range ids {
		out.Refs[i].ID = strconv.FormatInt(appItemBase+id, 10)
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

func (s *Server) appStream(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	stream := r.PathValue("stream")
	if stream == "" {
		stream = r.URL.Query().Get("s")
	}
	ids, next, err := s.appFind(r, stream, appArticles)
	if err != nil {
		return err
	}
	return s.appWrite(w, r, ids, next)
}

func (s *Server) appItems(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	return s.appWrite(w, r, appItemIDs(r.Form["i"]), "")
}

type (
	appLink struct {
		Href string `json:"href"`
		Type string `json:"type,omitempty"`
	}
	appText struct {
		Content string `json:"content"`
	}
	appOrigin struct {
		StreamID string `json:"streamId"`
		Title    string `json:"title"`
		HTMLURL  string `json:"htmlUrl"`
	}
	appItem struct {
		ID         string    `json:"id"`
		Crawled    string    `json:"crawlTimeMsec"`
		Timestamp  string    `json:"timestampUsec"`
		Published  int64     `json:"published"`
		Title      string    `json:"title"`
		Author     string    `json:"author,omitempty"`
		Canonical  []appLink `json:"canonical"`
		Alternate  []appLink `json:"alternate"`
		Categories []string  `json:"categories"`
		Origin     appOrigin `json:"origin"`
		Summary    appText   `json:"summary"`
		Enclosure  []appLink `json:"enclosure,omitempty"`
	}
)

func (s *Server) appItemOf(it *store.Item, home store.Home) appItem {
	fetched := it.Fetched.Unix()
	v := appItem{ID: fmt.Sprintf("tag:google.com,2005:reader/item/%016x", appItemBase+it.ID),
		Crawled: strconv.FormatInt(fetched*1000, 10), Timestamp: strconv.FormatInt(fetched*1_000_000, 10),
		Published: it.Published.Unix(), Title: it.Title, Author: it.Author,
		Canonical: []appLink{{Href: it.URL}}, Alternate: []appLink{{Href: it.URL}}, Categories: []string{appAll},
		Origin: appOrigin{appFeed + it.SourceID, it.SourceName, home.Site}, Summary: appText{s.Signer.Direct(it.Content)}}
	if v.Title == "" { // an app may refuse a list for one article without a title
		v.Title = it.URL
	}
	if home.Folder != "" {
		v.Categories = append(v.Categories, appLabel+home.Folder)
	}
	if !it.UnreadAt(s.Now()) {
		v.Categories = append(v.Categories, appRead)
	}
	if it.Kept != 0 {
		v.Categories = append(v.Categories, appStarred)
	}
	for _, l := range it.Labels {
		v.Categories = append(v.Categories, appLabel+l)
	}
	if it.EnclosureURL != "" {
		v.Enclosure = []appLink{{it.EnclosureURL, it.EnclosureType}}
	}
	return v
}

// appWrite writes articles whole, a few at a time: an app may ask for thousands, and their texts together are large.
func (s *Server) appWrite(w http.ResponseWriter, r *http.Request, ids []int64, next string) error {
	homes, err := s.Store.Homes(r.Context())
	if err != nil {
		return err
	}
	out := json.NewEncoder(w)
	started := false
	for start := 0; start < len(ids) || !started; start += appWhole {
		some := ids[min(start, len(ids)):min(start+appWhole, len(ids))]
		found, err := s.Store.WholeItems(r.Context(), some)
		if err != nil {
			return s.appCut(started, err)
		}
		if !started {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, err = w.Write([]byte(`{"id":"` + appAll + `","updated":` + strconv.FormatInt(s.Now().Unix(), 10) + `,"items":[`))
		}
		comma := started
		started = true
		for _, id := range some {
			it := found[id]
			if it == nil || err != nil {
				continue // gone since, or the app is
			}
			delete(found, id) // named twice, it comes once
			if comma {
				_, _ = w.Write([]byte(","))
			}
			comma = true
			err = out.Encode(s.appItemOf(it, homes[it.SourceID]))
		}
		if err != nil {
			return s.appCut(started, err)
		}
	}
	end := "]}"
	if next != "" {
		end = `],"continuation":"` + next + `"}`
	}
	if _, err = w.Write([]byte(end)); err != nil { // #nosec G705 -- JSON with nosniff; next is a number
		return s.appCut(true, err)
	}
	return nil
}

// appCut ends an answer that failed on the way: once it has begun the connection is cut, so that the app sees a failure
// and not a short list.
func (s *Server) appCut(started bool, err error) error {
	if !started {
		return err
	}
	if !errors.Is(err, context.Canceled) {
		s.Log.Warn("a list for an RSS app was cut", "error", err)
	}
	panic(http.ErrAbortHandler)
}

type appCategory struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func (s *Server) appSources(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	subs, err := s.Store.Subscriptions(r.Context(), s.Now())
	if err != nil {
		return err
	}
	type source struct {
		ID         string        `json:"id"`
		Title      string        `json:"title"`
		Categories []appCategory `json:"categories"`
		URL        string        `json:"url"`
		HTMLURL    string        `json:"htmlUrl"`
		// IconURL is empty: Read has no icons of sites, and some apps want the field.
		IconURL string `json:"iconUrl"`
	}
	out := make([]source, len(subs))
	for i, sub := range subs {
		out[i] = source{appFeed + sub.ID, sub.Name, []appCategory{}, sub.URL, sub.SiteURL, ""}
		if sub.Name == "" {
			out[i].Title = sub.URL
		}
		if sub.Folder != "" {
			out[i].Categories = append(out[i].Categories, appCategory{appLabel + sub.Folder, sub.Folder})
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"subscriptions": out})
	return nil
}

// appFolders are the folders in use, in the order of the sources, and the collections that share no name with one.
func (s *Server) appFolders(ctx context.Context, subs []store.Subscription) (folders, collections []string, err error) {
	seen := map[string]bool{"": true}
	for _, sub := range subs {
		if !seen[sub.Folder] {
			seen[sub.Folder] = true
			folders = append(folders, sub.Folder)
		}
	}
	labels, err := s.Store.Labels(ctx)
	for _, l := range labels {
		if !seen[l.Label] {
			collections = append(collections, l.Label)
		}
	}
	return folders, collections, err
}

func (s *Server) appTags(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	subs, err := s.Store.Subscriptions(r.Context(), s.Now())
	if err != nil {
		return err
	}
	folders, collections, err := s.appFolders(r.Context(), subs)
	if err != nil {
		return err
	}
	type tag struct {
		ID   string `json:"id"`
		Type string `json:"type,omitempty"`
	}
	tags := []tag{{ID: appStarred}, {ID: appAll}}
	for _, f := range folders {
		tags = append(tags, tag{appLabel + f, "folder"})
	}
	for _, c := range collections {
		tags = append(tags, tag{appLabel + c, "tag"})
	}
	s.answer(w, http.StatusOK, map[string]any{"tags": tags})
	return nil
}

func (s *Server) appUnread(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	now := s.Now()
	subs, err := s.Store.Subscriptions(r.Context(), now)
	if err != nil {
		return err
	}
	folders, collections, err := s.appFolders(r.Context(), subs)
	if err != nil {
		return err
	}
	type count struct {
		ID     string `json:"id"`
		Count  int    `json:"count"`
		Newest string `json:"newestItemTimestampUsec"`
	}
	counts := []count{}
	all, last := 0, time.Time{}
	in, lasts := map[string]int{}, map[string]time.Time{}
	// The last fetch stands for the newest article, which cannot be later.
	add := func(id string, n int, at time.Time) {
		usec := int64(0)
		if !at.IsZero() {
			usec = at.UnixMicro()
		}
		counts = append(counts, count{id, n, strconv.FormatInt(usec, 10)})
	}
	later := func(a, b time.Time) time.Time {
		if a.After(b) {
			return a
		}
		return b
	}
	for _, sub := range subs {
		add(appFeed+sub.ID, sub.Unread, sub.LastFetch)
		all += sub.Unread
		last = later(last, sub.LastFetch)
		in[sub.Folder] += sub.Unread
		lasts[sub.Folder] = later(lasts[sub.Folder], sub.LastFetch)
	}
	for _, f := range folders {
		add(appLabel+f, in[f], lasts[f])
	}
	for _, c := range collections {
		n, err := s.Store.CountItems(r.Context(), store.Query{Label: c, Unread: true, Followed: true, Now: now})
		if err != nil {
			return err
		}
		add(appLabel+c, n, last)
	}
	add(appAll, all, last)
	s.answer(w, http.StatusOK, map[string]any{"max": all, "unreadcounts": counts})
	return nil
}

// appMark changes articles: read, starred (kept in the memory) and in which collections.
func (s *Server) appMark(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	ids := appItemIDs(r.Form["i"])
	for _, change := range []struct {
		tags []string
		on   bool
	}{{r.Form["a"], true}, {r.Form["r"], false}} {
		for _, tag := range change.tags {
			if err := s.appSet(r.Context(), ids, appStreamID(tag), change.on); err != nil {
				return err
			}
		}
	}
	s.wakeLinker()
	return plain(w, "OK")
}

func (s *Server) appSet(ctx context.Context, ids []int64, tag string, on bool) error {
	switch tag {
	case appRead:
		n, err := s.Store.MarkItems(ctx, ids, on, s.Now())
		if err == nil && on && n == 1 && len(ids) == 1 {
			// One by itself was opened there; many together may only have been cleared away, which says nothing of
			// what the person reads.
			err = s.Store.Opened(ctx, ids[0], s.Now())
		}
		return err
	case appStarred:
		if !on {
			_, err := s.Store.ForgetBare(ctx, ids)
			return err
		}
		for _, id := range ids {
			if _, err := s.keepItem(ctx, id, ""); err != nil && !errors.Is(err, errNotFound) {
				return err
			}
		}
		return nil
	}
	label, ok := strings.CutPrefix(tag, appLabel)
	if !ok {
		return nil // Google's other states, which Read has nothing for
	}
	if label = strings.TrimSpace(label); label == "" || utf8.RuneCountInString(label) > labelMost {
		return errLabel
	}
	for _, id := range ids {
		if err := s.Store.SetLabel(ctx, id, label, on, s.Now()); err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		}
	}
	return nil
}

func (s *Server) appMarkAll(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	stream := r.Form.Get("s")
	if stream == "" { // everything, only when asked
		return errUnclear
	}
	q, err := s.appQuery(r.Context(), stream)
	if err != nil {
		return err
	}
	if q.Until, err = appTime(r.Form.Get("ts")); err != nil {
		return err
	}
	if _, err := s.Store.MarkFound(r.Context(), q, s.Now()); err != nil {
		return err
	}
	s.wakeLinker()
	return plain(w, "OK")
}

func (s *Server) appAddSource(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	address := strings.TrimPrefix(strings.TrimSpace(r.Form.Get("quickadd")), appFeed)
	sub, err := s.follow(r.Context(), following{URL: address})
	var f *failure
	if errors.As(err, &f) { // apps read the answer, not the status
		s.answer(w, http.StatusOK, map[string]any{"query": withoutLogin(address), "numResults": 0, "error": f.Message})
		return nil
	} else if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"query": sub.URL, "numResults": 1, "streamId": appFeed + sub.ID, "streamName": sub.Name})
	return nil
}

// appEditSource follows, stops following, renames or moves sources.
func (s *Server) appEditSource(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	folder, moved, err := appFolder(r.Form.Get("a"))
	if err != nil {
		return err
	}
	left, _, err := appFolder(r.Form.Get("r"))
	if err != nil {
		return err
	}
	if len(r.Form["s"]) == 0 {
		return errUnclear
	}
	for i, stream := range r.Form["s"] {
		feed, ok := strings.CutPrefix(stream, appFeed)
		if !ok {
			return errUnclear
		}
		title := ""
		if i < len(r.Form["t"]) {
			title = strings.TrimSpace(r.Form["t"][i])
		}
		if utf8.RuneCountInString(title) > 120 {
			return errName
		}
		ac := r.Form.Get("ac")
		var id string
		switch ac {
		case "subscribe":
			sub, err := s.follow(r.Context(), following{URL: feed, Folder: folder})
			if err != nil {
				return err
			}
			id = sub.ID
		case "unsubscribe", "edit":
			if id, err = s.appSourceID(r.Context(), feed); err != nil {
				return err
			}
		default:
			return errUnclear
		}
		if ac == "unsubscribe" {
			err = s.Store.Unsubscribe(r.Context(), id)
		} else {
			err = s.appPlace(r.Context(), id, title, folder, left, moved)
		}
		if errors.Is(err, store.ErrNotFound) {
			return errNotFound
		} else if err != nil {
			return err
		}
	}
	return plain(w, "OK")
}

// appPlace gives a source a name, when there is one, and puts it in a folder or takes it out of the one it left.
func (s *Server) appPlace(ctx context.Context, id, title, folder, left string, moved bool) error {
	homes, err := s.Store.Homes(ctx)
	if err != nil {
		return err
	}
	switch {
	case moved:
	case left != "" && homes[id].Folder == left:
		folder = ""
	default:
		folder = homes[id].Folder
	}
	if title != "" {
		return s.Store.RenameSubscription(ctx, id, title, folder)
	}
	return s.Store.MoveSubscription(ctx, id, folder)
}

// appFolder is the folder a label names; named is false when there is no label.
func appFolder(label string) (folder string, named bool, err error) {
	if label == "" {
		return "", false, nil
	}
	folder, ok := strings.CutPrefix(appStreamID(label), appLabel)
	if folder = strings.TrimSpace(folder); !ok || utf8.RuneCountInString(folder) > 60 {
		return "", false, errUnclear
	}
	return folder, true, nil
}

func (s *Server) appRenameFolder(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	to, _, err := appFolder(r.Form.Get("dest"))
	if err != nil || to == "" {
		return errUnclear
	}
	return s.appChangeFolder(w, r, r.Form.Get("s"), to)
}

// appRemoveFolder takes the sources out of a folder, which then is no more. They stay followed.
func (s *Server) appRemoveFolder(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := appForm(r); err != nil {
		return err
	}
	return s.appChangeFolder(w, r, r.Form.Get("s"), "")
}

func (s *Server) appChangeFolder(w http.ResponseWriter, r *http.Request, label, to string) error {
	from, named, err := appFolder(label)
	if err != nil || !named {
		return errUnclear
	}
	if err := s.Store.RenameFolder(r.Context(), from, to); errors.Is(err, store.ErrNotFound) {
		return errCollectionHere
	} else if err != nil {
		return err
	}
	if err := errors.Join(s.movePin(r.Context(), "folder", from, to), s.Store.MoveFrontFolder(r.Context(), from, to)); err != nil {
		return err
	}
	return plain(w, "OK")
}
