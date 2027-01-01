package server

import (
	"cmp"
	"context"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// The whole article: when a feed cuts it, its text is read from its own page and kept with it (OpenSpec: reading, "The
// whole article"). The app asks for it when the person opens one; the background does it for the five of today, for
// what is put off or kept, and for the sources the person wants whole at once.
const (
	pagesEvery = 5 * time.Minute
	pagesMost  = 40 // articles in one pass
	pageWait   = 20 * time.Second
	// serviceMost is the longest address of a service for the whole text.
	serviceMost = 1000
	pageLimit   = 4 << 20
	// transcriptLimit holds a transcript that times every word of a long episode.
	transcriptLimit = 16 << 20
	// pagePause is the time between two pages of the same site in the background.
	pagePause = 2 * time.Second
)

func (s *Server) pageRoutes() {
	s.handle("POST /api/v1/items/{id}/page", signedIn.demoDenied(), s.takePage)
	s.handle("DELETE /api/v1/items/{id}/page", signedIn.demoDenied(), s.leavePage)
}

var (
	errPage        = &failure{http.StatusBadGateway, "page_unreadable", "The article's page could not be read."}
	errSaid        = &failure{http.StatusBadGateway, "transcript_unreadable", "The episode's transcript could not be read."}
	errPageLess    = &failure{http.StatusUnprocessableEntity, "page_says_no_more", "The article's page has no more text than the feed."}
	errTextService = &failure{http.StatusBadRequest, "text_service", "The address of the service needs http or https, and {url} where the article's address goes, such as https://text.example.com/?url={url}."}
	errTextPrivate = &failure{http.StatusBadRequest, "text_service_private", "This address is on a private network, which this server may reach only with OTR_ALLOW_PRIVATE=true."}
	errTextSilent  = &failure{http.StatusBadGateway, "text_service_silent", "The service did not answer with a page for the newest article. Nothing changed."}
	errPages       = &failure{http.StatusBadRequest, "pages", "Articles are read whole when opened, always or never."}
)

// pagesOf reads the person's choice for a source as the API says it.
func pagesOf(when string) (string, error) {
	switch when {
	case "opened":
		return store.PagesOpened, nil
	case store.PagesAlways, store.PagesNever:
		return when, nil
	}
	return "", errPages
}

// pagesName is the choice for a source as the API says it.
func pagesName(when string) string {
	if when == store.PagesOpened {
		return "opened"
	}
	return when
}

// wantsPage says whether an article read with its text should be read from its page without the person asking: its
// feed's text looks cut (or its source is wanted whole), and nothing says to leave the page alone.
func (s *Server) wantsPage(it *store.Item) bool {
	return !s.Demo && s.lacksPage(it)
}

// lacksPage is wantsPage wherever this is; on the demo, which reads no page, the app says so.
func (s *Server) lacksPage(it *store.Item) bool {
	if it.FromPage || it.Page.When == store.PagesNever || !it.Page.Due(s.Now()) {
		return false
	}
	if it.TranscriptURL != "" {
		return true
	}
	if !strings.HasPrefix(it.URL, "http") || content.VideoID(it.URL) != "" { // the page of a video has no article
		return false
	}
	if strings.HasPrefix(it.EnclosureType, "audio/") || strings.HasPrefix(it.EnclosureType, "video/") {
		return false // an episode is listened to: its notes are short, not cut
	}
	return it.Page.When == store.PagesAlways || content.Cut(content.Text(it.Content, content.MaxText))
}

// wholeItem is the article id, read from its page now when it wants it; a page that cannot be read leaves the feed's
// text.
func (s *Server) wholeItem(ctx context.Context, id int64) (*store.Item, error) {
	it, err := s.Store.Item(ctx, id)
	if err != nil || !s.wantsPage(it) {
		return it, err
	}
	whole, err := s.readPage(ctx, id)
	var f *failure
	if errors.As(err, &f) {
		return it, nil
	}
	return whole, err
}

// readPage reads the article's page, or the episode's transcript, and keeps its text, unless it was read already. Two who ask for the same one at
// once make one request.
func (s *Server) readPage(ctx context.Context, id int64) (*store.Item, error) {
	if s.Demo {
		return nil, errDemo
	}
	for {
		s.pageMu.Lock()
		reading := s.pageBusy[id]
		if reading == nil {
			reading = make(chan struct{})
			s.pageBusy[id] = reading
			s.pageMu.Unlock()
			defer func() {
				s.pageMu.Lock()
				delete(s.pageBusy, id)
				s.pageMu.Unlock()
				close(reading)
			}()
			break
		}
		s.pageMu.Unlock()
		select {
		case <-reading:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	it, err := s.Store.Item(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errNotFound
	} else if err != nil || it.FromPage && (it.Page.Said || it.TranscriptURL == "") {
		return it, err
	}
	var whole, by string
	var settled bool
	switch {
	case it.TranscriptURL != "":
		whole, settled, err = s.fetchTranscript(ctx, it)
	case it.Page.Service != "":
		whole, by, settled, err = s.fetchFromEither(ctx, it)
	default:
		whole, settled, err = s.fetchPage(ctx, it)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err() // stopped: not a try
	}
	if err != nil {
		return nil, errors.Join(err, s.Store.PageTried(ctx, id, settled, s.Now()))
	}
	if err := s.Store.SetPage(ctx, id, whole, content.Text(whole, content.MaxText), it.TranscriptURL != "", by, s.Now()); err != nil {
		return nil, err
	}
	if it.TranscriptURL == "" {
		if err := s.Store.LookLater(ctx, id, s.Now()); err != nil {
			return nil, err
		}
	}
	s.wakeVectors()
	return s.Store.Item(ctx, id)
}

// getPage asks for the web page at address, through outbound like a source. settled says that a failure would be the
// same another time.
func (s *Server) getPage(ctx context.Context, address string, login *outbound.Login, proxy bool) (a *outbound.Answer, settled bool, err error) {
	return s.askPage(ctx, outbound.Request{URL: address, Login: login, Proxy: proxy})
}

func (s *Server) askPage(ctx context.Context, ask outbound.Request) (a *outbound.Answer, settled bool, err error) {
	ask.Accept, ask.Limit = "text/html,application/xhtml+xml;q=0.9", pageLimit
	a, settled, err = s.getFile(ctx, ask)
	if err != nil {
		return nil, settled, err
	}
	if kind, _, _ := mime.ParseMediaType(a.ContentType); kind != "" && kind != "text/html" && kind != "application/xhtml+xml" {
		return nil, true, errPage
	}
	return a, false, nil
}

// getFile is getPage for a file of any kind.
func (s *Server) getFile(ctx context.Context, ask outbound.Request) (a *outbound.Answer, settled bool, err error) {
	u, err := url.Parse(ask.URL)
	if err != nil || ask.URL == "" || s.Client.Check(u) != nil {
		return nil, true, errPage
	}
	ask.URL = u.String()
	ctx, cancel := context.WithTimeout(ctx, pageWait)
	defer cancel()
	a, err = s.Client.Get(ctx, ask)
	if err != nil {
		why := err
		var at *url.Error
		if errors.As(err, &at) { // without the address, which may hold a key
			why = at.Err
		}
		s.Log.Info("web page", "host", u.Host, "err", why)
		return nil, errors.Is(err, outbound.ErrRefused), errors.Join(errPage, err)
	}
	if a.Status != http.StatusOK {
		later := a.Status >= 500 || a.Status == http.StatusTooManyRequests || a.Status == http.StatusRequestTimeout
		return nil, !later, errPage
	}
	return a, false, nil
}

// fetchTranscript gives the notes of an episode and, under them, what is said in it, from the file its feed names. It
// is text of anyone's: read into plain paragraphs, never shown as it comes. settled is as getPage's.
func (s *Server) fetchTranscript(ctx context.Context, it *store.Item) (whole string, settled bool, err error) {
	login, err := s.Store.SourceLogin(it.SourceID)
	if err != nil {
		return "", false, err
	}
	a, settled, err := s.getFile(ctx, outbound.Request{URL: it.TranscriptURL, Login: login, Accept: "text/vtt,application/json,application/x-subrip,text/html,text/plain;q=0.9,*/*;q=0.1",
		Limit: transcriptLimit, Proxy: it.Page.Proxy})
	if err != nil {
		return "", settled, errors.Join(errSaid, err)
	}
	lines, err := transcript.Read(a.Body, a.ContentType)
	if err != nil {
		s.Log.Info("a transcript is not read", "item", it.ID, "error", err)
		return "", true, errSaid
	}
	notes, err := s.Store.FeedContent(ctx, it.ID)
	if err != nil {
		return "", false, err
	}
	return withNotes(notes, lines), false, nil
}

// fetchPage gives the whole safe text of an article from its page. settled is as getPage's.
func (s *Server) fetchPage(ctx context.Context, it *store.Item) (whole string, settled bool, err error) {
	if content.VideoID(it.URL) != "" {
		return "", true, errPageLess
	}
	login, err := s.Store.SourceLogin(it.SourceID)
	if err != nil {
		return "", false, err
	}
	signer := s.Signer
	if login != nil {
		signer = signer.Of(it.SourceID)
	}
	a, settled, err := s.articlePage(ctx, it, login)
	if err != nil {
		return "", settled, err
	}
	return s.wholeOf(it, a, a.URL, signer)
}

// fetchFromEither is fetchPage from the person's own service for the source, and from the article's own page when the
// service does not give the text; by is then empty.
func (s *Server) fetchFromEither(ctx context.Context, it *store.Item) (whole, by string, settled bool, err error) {
	whole, never, err := s.fetchFromService(ctx, it)
	var f *failure
	if err == nil {
		return whole, store.ByService, false, nil
	} else if !errors.As(err, &f) || ctx.Err() != nil {
		return "", "", false, err
	}
	whole, settled, err = s.fetchPage(ctx, it)
	return whole, "", settled && never, err
}

// serviceFor is where the service at address gives the text of the article at page.
func serviceFor(address, page string) string {
	return strings.ReplaceAll(address, store.ServiceURL, strings.ReplaceAll(url.QueryEscape(page), "+", "%20"))
}

// fetchFromService is fetchPage from the person's own service: its answer is a page of anyone's like any other. It gets the
// address of the article and nothing else, neither the login of the source nor by way of its proxy.
func (s *Server) fetchFromService(ctx context.Context, it *store.Item) (whole string, settled bool, err error) {
	at, err := url.Parse(it.URL) // the article's: what its relative links and pictures start from
	if err != nil || content.VideoID(it.URL) != "" {
		return "", true, errPageLess
	}
	a, settled, err := s.askPage(ctx, outbound.Request{URL: serviceFor(it.Page.Service, it.URL), Stay: true})
	if err != nil {
		return "", settled, err
	}
	return s.wholeOf(it, a, at, s.Signer)
}

// textService checks the address of a service before sources take it: what it is, and that it answers for the newest article
// of the first of them that has one.
func (s *Server) textService(ctx context.Context, address string, ids []string) error {
	u, err := url.Parse(serviceFor(address, "https://example.com/"))
	if err != nil || len(address) > serviceMost || !strings.Contains(address, store.ServiceURL) || strings.Contains(u.Host, "example.com") ||
		outbound.CheckURL(u) != nil {
		return errTextService
	}
	if s.Client.Check(u) != nil {
		return errTextPrivate
	}
	for _, id := range ids {
		page, err := s.Store.NewestPage(ctx, id)
		if err != nil {
			return err
		} else if page == "" {
			continue
		}
		_, _, err = s.askPage(ctx, outbound.Request{URL: serviceFor(address, page), Stay: true})
		if errors.Is(err, outbound.ErrRefused) {
			return errTextPrivate
		} else if err != nil {
			return errors.Join(errTextSilent, err)
		}
		return nil
	}
	return nil
}

// wholeOf is the whole safe text of an article from a, its page, found at at.
func (s *Server) wholeOf(it *store.Item, a *outbound.Answer, at *url.URL, signer content.Signer) (whole string, settled bool, err error) {
	safe, text, err := content.Article(a.Body, a.ContentType, at, signer)
	if err != nil {
		s.Log.Info("article page", "err", err)
		return "", true, errPage
	}
	if utf8.RuneCountInString(text) <= utf8.RuneCountInString(content.Text(it.Content, content.MaxText)) {
		return "", true, errPageLess
	}
	return content.Whole(it.Content, safe), false, nil
}

// feedText goes back to the text the feed gave of an article.
func (s *Server) feedText(ctx context.Context, id int64) (*store.Item, error) {
	if s.Demo {
		return nil, errDemo
	}
	if _, err := s.Store.Item(ctx, id); errors.Is(err, store.ErrNotFound) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	given, err := s.Store.FeedContent(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.Store.RefusePage(ctx, id, content.Text(given, content.MaxText)); err != nil {
		return nil, err
	}
	s.wakeVectors()
	return s.Store.Item(ctx, id)
}

func (s *Server) takePage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	// The person may go on to another article meanwhile: this one is read all the same.
	it, err := s.readPage(context.WithoutCancel(r.Context()), id)
	if err != nil {
		return err
	}
	return s.answerItem(w, r, it)
}

func (s *Server) leavePage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	it, err := s.feedText(r.Context(), id)
	if err != nil {
		return err
	}
	return s.answerItem(w, r, it)
}

func (s *Server) wakePages() {
	select {
	case s.pageWake <- struct{}{}:
	default:
	}
}

func (s *Server) pageReader(ctx context.Context) {
	if s.Demo {
		return
	}
	tick := time.NewTicker(pagesEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobPages, func(ctx context.Context) error {
			_, err := s.pagesPass(ctx, pagePause)
			_, looked := s.looksPass(ctx, pagePause)
			return errors.Join(err, looked, s.lookAgain(ctx, pagePause))
		}); err != nil && ctx.Err() == nil {
			s.Log.Warn("reading articles from their pages", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.pageWake:
		}
	}
}

// pagesPass reads the pages that are waiting, one at a time, with a pause between two of the same site, and says how
// many articles it made whole.
func (s *Server) pagesPass(ctx context.Context, pause time.Duration) (int, error) {
	now := s.Now()
	ids, err := s.Store.WaitingPages(ctx, now, pagesMost)
	if err != nil {
		return 0, err
	}
	done, last := 0, ""
	for _, id := range ids {
		it, err := s.Store.Item(ctx, id)
		if errors.Is(err, store.ErrNotFound) { // gone meanwhile, or of a source not followed any more
			continue
		} else if err != nil {
			return done, err
		}
		if !s.wantsPage(it) { // the feed gave it all: not looked at again
			if err := s.Store.PageTried(ctx, id, true, now); err != nil {
				return done, err
			}
			continue
		}
		site := hostOf(cmp.Or(it.TranscriptURL, it.Page.Service, it.URL))
		if site == last {
			select {
			case <-ctx.Done():
				return done, ctx.Err()
			case <-time.After(pause):
			}
		}
		last = site
		_, err = s.readPage(ctx, id)
		var f *failure
		switch {
		case err == nil:
			done++
		case !errors.As(err, &f):
			return done, err
		}
	}
	if len(ids) == pagesMost {
		s.wakePages() // more are waiting: the next pass starts at once
	}
	return done, nil
}

// lookAgain asks once more for the pages that may have changed since they were read, one at a time, with a pause between
// two of the same site. One that cannot be read, or gives much less than before (a wall, a cookie notice), changes
// nothing.
func (s *Server) lookAgain(ctx context.Context, pause time.Duration) error {
	ids, err := s.Store.PagesToLookAt(ctx, s.Now(), pagesMost)
	if err != nil {
		return err
	}
	last := ""
	for _, id := range ids {
		it, err := s.Store.Item(ctx, id)
		if errors.Is(err, store.ErrNotFound) {
			err = s.Store.Looked(ctx, id)
			if err != nil {
				return err
			}
			continue
		} else if err != nil {
			return err
		}
		site := hostOf(it.URL)
		if site == last {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(pause):
			}
		}
		last = site
		if err := s.renewPage(ctx, it); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) renewPage(ctx context.Context, it *store.Item) (err error) {
	was := it.Content
	if it.Content, err = s.Store.FeedContent(ctx, it.ID); err != nil { // what a page is measured against
		return err
	}
	// From where its text came: that of another place would differ without any edit.
	fetch := s.fetchPage
	if it.Page.SaidBy == store.ByService {
		if it.Page.Service == "" {
			return s.Store.Looked(ctx, it.ID)
		}
		fetch = s.fetchFromService
	}
	whole, _, err := fetch(ctx, it)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var f *failure
	if errors.As(err, &f) {
		return s.Store.Looked(ctx, it.ID)
	} else if err != nil {
		return err
	}
	whole = content.WholeAgain(it.Content, whole, was)
	text := content.Text(whole, content.MaxText)
	if 3*utf8.RuneCountInString(text) < 2*utf8.RuneCountInString(content.Text(was, content.MaxText)) {
		return s.Store.Looked(ctx, it.ID)
	}
	changed, err := s.Store.RenewPage(ctx, it.ID, whole, text, s.Now())
	if changed {
		s.wakeVectors()
	}
	return err
}
