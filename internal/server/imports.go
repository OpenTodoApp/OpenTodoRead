package server

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/readlater"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// Bringing in what a person saved in Pocket or Omnivore, and what they highlighted on a Kindle or in Readwise (OpenSpec:
// memory, "Bringing in saved links", "Bringing in highlights"); library.go has what only a Reader library needs. The links are kept at once, with the texts the file has; the other texts are read from their pages in the background, slowly.
const (
	maxImport   = 500 << 20
	importWait  = 15 * time.Minute // to send the file: a home's upload may be slow
	importBatch = 100              // links in one transaction, so that nothing else waits long to write
	// leastSaved is the fewest characters of a saved text worth keeping: less is a notice, and the page is read again.
	leastSaved = 140

	waitingEvery = 5 * time.Minute
	waitingLook  = 500 // links looked at in one pass, to choose from different sites
	waitingMost  = 60  // pages read in one pass
	waitingSite  = 5   // of the same site
)

func (s *Server) importRoutes() {
	s.handle("GET /api/v1/memory/import", signedIn, s.importing)
	s.handle("POST /api/v1/memory/import", signedIn.demoDenied(), s.whenSent(s.importSaved))
	s.handle("POST /api/v1/memory/import/preview", signedIn.demoDenied(), s.whenSent(s.previewSaved))
	s.handle("POST "+partsPath, signedIn.demoDenied(), s.importPart)
}

var (
	errNotSaved   = &failure{http.StatusBadRequest, "not_saved_links", "This is not a file Read knows. Choose the .zip from Pocket or Omnivore as it was given, the .csv from Readwise, with the .zip of a Reader library if you have it, or My Clippings.txt from a Kindle."}
	errReaderList = &failure{http.StatusBadRequest, "reader_list", "This .zip has the files of a Reader library but not its list. Send it together with the .csv that Export Library as CSV gives in Reader."}
	errSavedMany  = &failure{http.StatusRequestEntityTooLarge, "too_many_links", "This file holds more than Read brings in at once: 50,000 links and 100,000 highlights."}
	errImportBusy = &failure{http.StatusConflict, "importing", "Another file is being brought in. Try again when it is done."}
	errFrom       = &failure{http.StatusBadRequest, "from", "Say where the links come from in a few words, such as Instapaper."}
)

// imported says what a file holds and what came of it.
type imported struct {
	From string `json:"from"`
	// Found are its links; Added those that were not here, or would be added, in a preview.
	Found int `json:"found"`
	Added int `json:"added"`
	// WithText are those whose text is in the file: the others are read from their pages.
	WithText int `json:"withText"`
	// Later are those of a Reader library that were still to read there, and go under Later; the others go in the memory.
	Later int `json:"later"`
	// Skipped have no address of a web page, and no text or file to keep in its place.
	Skipped int `json:"skipped"`
	// Feed are the articles of a Reader library that only passed through its feeds, and are left out.
	Feed int `json:"feed"`
	// Waiting are the kept things whose text is still to be read, of this file or another.
	Waiting int `json:"waiting"`
	// Books are the things in the file that have no address, such as books, with what was highlighted in them; those new to
	// the memory; and the highlights they would add.
	Books           int `json:"books"`
	BooksAdded      int `json:"booksAdded"`
	HighlightsAdded int `json:"highlightsAdded"`
}

func (s *Server) importing(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	n, err := s.Store.CountWaiting(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]int{"waiting": n})
	return nil
}

func (s *Server) previewSaved(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	return s.savedFile(w, r, false)
}

func (s *Server) importSaved(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	return s.savedFile(w, r, true)
}

// savedFile reads what was sent from the disk, as it may be large, and brings it in or only says what is in it. It is one
// file, or as a form the two of a Reader library; or those sent in parts before (uploads.go).
func (s *Server) savedFile(w http.ResponseWriter, r *http.Request, bring bool) (err error) {
	if !s.importMu.TryLock() {
		return errImportBusy
	}
	defer s.importMu.Unlock()
	_ = http.NewResponseController(w).SetReadDeadline(s.Now().Add(importWait)) // a test's recorder has none
	var sent []*io.SectionReader
	if ids := uploadsOf(r); len(ids) > 2 {
		return errNotSaved
	} else if ids != nil {
		var done func(bool)
		if sent, done, err = s.uploads.take(ids, s.Now); err != nil {
			return err
		}
		defer func() { done(bring && err == nil) }()
	} else {
		var done func()
		sent, done, err = s.sentFiles(r)
		defer done()
		if err != nil {
			return err
		}
	}
	var file *readlater.File
	if len(sent) == 1 {
		file, err = readlater.Open(sent[0], sent[0].Size())
	} else {
		file, err = readlater.OpenLibrary(sent[0], sent[1])
	}
	switch {
	case errors.Is(err, readlater.ErrNoList):
		return errReaderList
	case errors.Is(err, readlater.ErrUnknown):
		return errNotSaved
	case errors.Is(err, readlater.ErrTooMany):
		return errSavedMany
	case err != nil:
		return err
	}
	// The person may go on to something else meanwhile: what was sent is brought in all the same.
	out, err := s.bringIn(context.WithoutCancel(r.Context()), file, bring, savedName(r))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// sentFiles are the one or two files of a request, on the disk until done.
func (s *Server) sentFiles(r *http.Request) (sent []*io.SectionReader, done func(), err error) {
	var open []*os.File
	done = func() {
		for _, f := range open {
			_, _ = f.Close(), os.Remove(f.Name())
		}
	}
	take := func(from io.Reader) error {
		tmp, err := unnamed(s.Store.Dir())
		if err != nil {
			return err
		}
		open = append(open, tmp)
		size, err := io.Copy(tmp, from)
		sent = append(sent, io.NewSectionReader(tmp, 0, size))
		return err
	}
	if kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); kind != "multipart/form-data" {
		return sent, done, take(r.Body)
	}
	form, err := r.MultipartReader()
	for err == nil {
		var part *multipart.Part
		if part, err = form.NextPart(); err == nil {
			if len(sent) == 2 {
				return nil, done, errNotSaved
			}
			err = take(part)
		}
	}
	var large *http.MaxBytesError
	if errors.As(err, &large) {
		return nil, done, err
	}
	if !errors.Is(err, io.EOF) || len(sent) == 0 {
		return nil, done, errNotSaved
	}
	return sent, done, nil
}

// bringIn brings in what a file holds, or only counts it. source is what the source of saved pages is called when this
// makes it.
func (s *Server) bringIn(ctx context.Context, f *readlater.File, bring bool, source string) (*imported, error) {
	out := &imported{From: f.From, Feed: f.Feed}
	var links, library []*readlater.Link
	var addresses []string
	for i := range f.Links {
		l := &f.Links[i]
		address, ok := store.CleanAddress(l.URL)
		has := l.HasPage() || l.HasFile()
		if !ok && !has {
			out.Skipped++
			continue
		}
		l.URL = address
		if has {
			out.WithText++
		}
		if l.Unread {
			out.Later++
		}
		here := false // as a PDF, which has no address of its own
		if l.ID != "" {
			_, err := s.Store.SavedItem(ctx, readerGUID(l))
			if here = err == nil; !here && !errors.Is(err, store.ErrNotFound) {
				return nil, err
			}
		}
		if !ok || l.Unread || l.HasFile() || here {
			library = append(library, l)
			continue
		}
		links, addresses = append(links, l), append(addresses, address)
	}
	out.Found = len(links) + len(library)
	err := s.bringBooks(ctx, f, bring, out)
	if err != nil {
		return nil, err
	}
	if !bring {
		if out.Added, err = s.Store.NotKept(ctx, addresses); err != nil {
			return nil, err
		}
		if err := s.bringLibrary(ctx, f, library, addresses, false, source, out); err != nil {
			return nil, err
		}
		out.Waiting, err = s.Store.CountWaiting(ctx)
		return out, err
	}
	for len(links) > 0 {
		n := min(importBatch, len(links))
		batch := make([]store.Imported, n)
		for i, l := range links[:n] {
			batch[i] = s.savedLink(f, l)
		}
		added, err := s.Store.Import(ctx, batch, s.Now())
		if err != nil {
			return nil, err
		}
		out.Added += added
		links = links[n:]
	}
	if err := s.bringLibrary(ctx, f, library, addresses, true, source, out); err != nil {
		return nil, err
	}
	if out.Waiting, err = s.Store.CountWaiting(ctx); err != nil {
		return nil, err
	}
	s.wakeVectors()
	s.wakePages() // the rest of an article that was here already, when its feed cut it
	s.wakeWaiting()
	return out, nil
}

// bringBooks brings in the highlights of what has no address, each book in the category of where it comes from.
func (s *Server) bringBooks(ctx context.Context, f *readlater.File, bring bool, out *imported) error {
	var all []store.ImportedBook
	for _, b := range f.Books {
		b.Title, b.Author = content.Line(b.Title, 300), content.Line(b.Author, 200)
		if b.Title == "" || len(b.Quotes) == 0 {
			continue
		}
		all = append(all, store.ImportedBook{Book: b, Source: f.From, Category: f.From})
	}
	out.Books = len(all)
	for len(all) > 0 {
		n := min(importBatch, len(all))
		added, marks, err := s.Store.ImportBooks(ctx, all[:n], bring, s.Now())
		if err != nil {
			return err
		}
		out.BooksAdded, out.HighlightsAdded, all = out.BooksAdded+added, out.HighlightsAdded+marks, all[n:]
	}
	return nil
}

// savedLink is a link of a file as it is kept: its text made safe, in a category named after where it comes from and its
// first tag. The memory has one place for each thing, so when there are more tags they are all in its note. Of a video, what
// is said keeps its times.
func (s *Server) savedLink(f *readlater.File, l *readlater.Link) store.Imported {
	in := store.Imported{Category: f.From, Note: l.Note, Quotes: l.Quotes, SavedAt: l.Saved, Page: store.Page{URL: l.URL,
		Title: content.Line(l.Title, 300), Author: content.Line(l.Author, 200), Source: store.Site(l.URL), Published: l.Published}}
	if t := in.Title; t == "" || strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
		in.Title = store.AddressTitle(l.URL)
	}
	if len(l.Tags) > 0 {
		place := f.From + "/" + content.Line(strings.ReplaceAll(l.Tags[0], "/", " "), 60)
		if _, err := store.CleanCategory(place); err == nil {
			in.Category = place
		}
	}
	if len(l.Tags) > 1 {
		in.Note = strings.TrimSpace("#" + strings.Join(l.Tags, " #") + "\n\n" + in.Note)
	}
	if page := f.Page(l); page != "" {
		if content.VideoID(l.URL) != "" {
			if said := transcript.FromReader(page); said != nil {
				in.Content, in.Said = transcript.HTML(transcript.Paragraphs(said)), true
				in.Text = content.Text(in.Content, content.MaxText)
				return in
			}
		}
		var at *url.URL
		if l.URL != "" {
			at, _ = url.Parse(l.URL) // CleanAddress made it
		}
		if safe, text := content.Clean(page, at, s.Signer); l.URL == "" || utf8.RuneCountInString(text) >= leastSaved {
			in.Content, in.Text = safe, text
		}
	}
	return in
}

func (s *Server) wakeWaiting() {
	select {
	case s.waitingWake <- struct{}{}:
	default:
	}
}

// waitingReader reads the pages of what was brought in without its text.
func (s *Server) waitingReader(ctx context.Context) {
	if s.Demo {
		return
	}
	tick := time.NewTicker(waitingEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobImported, func(ctx context.Context) error { return s.waitingPass(ctx, pagePause) }); err != nil && ctx.Err() == nil {
			s.Log.Warn("reading the pages of saved links", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.waitingWake:
		}
	}
}

// waitingPass reads some of the pages that wait, one at a time, a few of each site in turn and with a pause between two
// of the same. A site that is down or asks for fewer requests is left alone for an hour.
func (s *Server) waitingPass(ctx context.Context, pause time.Duration) error {
	all, err := s.Store.WaitingKept(ctx, s.Now(), waitingLook)
	if err != nil {
		return err
	}
	last, down := map[string]time.Time{}, map[string]bool{}
	pages := inTurn(all)
	for _, w := range pages {
		site := hostOf(w.URL)
		if down[site] {
			continue
		}
		if w.Has {
			if err := s.Store.KeptTried(ctx, w.ID, true, s.Now()); err != nil {
				return err
			}
			continue
		}
		if at, ok := last[site]; ok {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(pause - time.Since(at)):
			}
		}
		p, settled, err := s.readWebPage(ctx, w.URL, w.Title)
		if ctx.Err() != nil {
			return ctx.Err() // stopped: not a try
		}
		last[site] = time.Now()
		if err == nil {
			err = s.Store.FillKept(ctx, w.ID, p, s.Now())
			s.wakeVectors()
		} else if err = s.Store.KeptTried(ctx, w.ID, settled, s.Now()); err == nil && !settled {
			down[site] = true
			var others []int64
			for _, o := range all {
				if o.ID != w.ID && !o.Has && hostOf(o.URL) == site {
					others = append(others, o.ID)
				}
			}
			err = s.Store.PutOffKept(ctx, others, s.Now().Add(time.Hour))
		}
		if err != nil {
			return err
		}
	}
	if len(pages) < len(all) || len(all) == waitingLook {
		s.wakeWaiting() // more are waiting: the next pass starts at once
	}
	return nil
}

// inTurn chooses what one pass reads: the first of each site, then the second, and so on.
func inTurn(all []store.Waiting) []store.Waiting {
	var turns [waitingSite][]store.Waiting
	n := map[string]int{}
	for _, w := range all {
		site := hostOf(w.URL)
		if i := n[site]; i < waitingSite {
			turns[i] = append(turns[i], w)
			n[site]++
		}
	}
	var out []store.Waiting
	for _, t := range turns {
		out = append(out, t...)
	}
	return out[:min(len(out), waitingMost)]
}

// savedLinks brings in links an agent gives, of any app whose file it can read.
func (s *Server) savedFrom(ctx context.Context, f *readlater.File, bring bool) (*imported, error) {
	if s.Demo {
		return nil, errDemo
	}
	if f.From = content.Line(strings.ReplaceAll(f.From, "/", " "), 40); f.From == "" {
		return nil, errFrom
	}
	if !s.importMu.TryLock() {
		return nil, errImportBusy
	}
	defer s.importMu.Unlock()
	return s.bringIn(context.WithoutCancel(ctx), f, bring, "Saved")
}
