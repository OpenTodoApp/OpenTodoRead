package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// maxSaved bounds the request that saves a page as it is seen: as much as a page may be when Read asks for it itself,
// and the JSON around it. What is said in a video is in it too.
const maxSaved = pageLimit + 1<<20

func (s *Server) saveRoutes() {
	s.handle("POST /api/v1/saved", signedIn, s.savePage)
}

// sentPage is a page to put in Later: its address, and what whoever saves it has of it.
type sentPage struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	// HTML is the page as the person sees it, when a browser sends it: then its site is not asked.
	HTML string `json:"html"`
	// Transcript is what is said in the video of the page, in any of the shapes a podcast publishes it in.
	Transcript string `json:"transcript"`
	// Fill only gives an article that is here its whole text: nothing is saved, put in Later or taken out of it.
	Fill bool `json:"fill"`
}

var errTranscript = &failure{http.StatusBadRequest, "transcript", "The transcript cannot be read: WebVTT, SubRip, JSON, HTML or plain text."}

// savePage puts a web page in Later (OpenSpec: saving, "A page for later").
func (s *Server) savePage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in sentPage
	if err := read(r, &in); err != nil {
		return err
	}
	if in.Fill {
		return s.fillPage(w, r, in)
	}
	it, err := s.saveForLater(r.Context(), in, savedName(r))
	if err != nil {
		return err
	}
	return s.answerItem(w, r, it)
}

// fillPage gives an article that is here the text of its page as the person's browser shows it (OpenSpec: saving, "Whole
// as the person opens it"). It answers 204 when there is none, or when they went back to the feed's text of it.
func (s *Server) fillPage(w http.ResponseWriter, r *http.Request, sent sentPage) error {
	address, ok := store.CleanAddress(sent.URL)
	if !ok || sent.HTML == "" {
		return errPageAddress
	}
	id, err := s.itemAt(r.Context(), address)
	if err != nil {
		return err
	}
	var it *store.Item
	if id != 0 {
		if it, err = s.Store.Item(r.Context(), id); err != nil {
			return err
		}
	}
	if it == nil || it.Page.Refused || it.Page.When == store.PagesNever || it.TranscriptURL != "" {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	if err := s.setLonger(r.Context(), it, s.pageSent(address, sent.Title, sent.HTML)); err != nil {
		return err
	}
	if it, err = s.Store.Item(r.Context(), id); err != nil {
		return err
	}
	return s.answerItem(w, r, it)
}

// setLonger gives an article the text of a page sent, when it is longer than what it has.
func (s *Server) setLonger(ctx context.Context, it *store.Item, p store.Page) error {
	if utf8.RuneCountInString(p.Text) <= utf8.RuneCountInString(content.Text(it.Content, content.MaxText)) {
		return nil
	}
	if err := s.Store.SetPage(ctx, it.ID, p.Content, p.Text, false, "", s.Now()); err != nil {
		return err
	}
	s.wakeVectors()
	return nil
}

// italian says whether the person reads Italian, for the few words the server writes itself; all others get English.
func italian(r *http.Request) bool {
	return strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "it")
}

// savedName is what the source of what is saved is called when it is made, in the person's language.
func savedName(r *http.Request) string {
	if italian(r) {
		return "Salvati"
	}
	return "Saved"
}

// saveForLater makes the page at address an article under Later. The page of an article the person has already is that
// article, which gets the text sent when it is the longer one, as that of a page behind a sign-in is; a transcript is
// under what it has already. source is what the source of saved pages is called when this is the first.
func (s *Server) saveForLater(ctx context.Context, sent sentPage, source string) (*store.Item, error) {
	address, ok := store.CleanAddress(sent.URL)
	if !ok {
		return nil, errPageAddress
	}
	var said []transcript.Line
	if strings.TrimSpace(sent.Transcript) != "" {
		var err error
		if said, err = transcript.Read([]byte(sent.Transcript), ""); err != nil {
			return nil, errTranscript
		}
	}
	address, at := onePage(address)
	id, err := s.itemAt(ctx, at...)
	if err != nil {
		return nil, err
	}
	var p store.Page
	if sent.HTML != "" {
		p = s.pageSent(address, sent.Title, sent.HTML)
	} else if id == 0 {
		if s.Demo {
			return nil, errDemo
		}
		if p = s.webPage(ctx, address, sent.Title); ctx.Err() != nil {
			return nil, ctx.Err() // stopped: not a page without text
		}
		if p.URL != address { // it led to another, which may be an article
			if id, err = s.itemAt(ctx, p.URL); err != nil {
				return nil, err
			}
		}
	}
	now := s.Now()
	if id == 0 {
		if id, err = s.addSaved(ctx, p, p.URL, now, source); err != nil {
			return nil, err
		}
	} else if p.Text != "" && said == nil {
		it, err := s.Store.Item(ctx, id)
		if err != nil {
			return nil, err
		}
		if err := s.setLonger(ctx, it, p); err != nil {
			return nil, err
		}
	}
	if said != nil {
		if err := s.setSaid(ctx, id, said); err != nil {
			return nil, err
		}
	}
	if err := s.Store.SetLater(ctx, id, now, time.Time{}); err != nil {
		return nil, err
	}
	s.wakePages() // one whose text was not read is tried again
	s.wakeLinker()
	return s.Store.Item(ctx, id)
}

// onePage is the address a page is saved under and all those it may be here with: one video, however its is written.
func onePage(address string) (string, []string) {
	if video := content.VideoID(address); video != "" {
		address = content.VideoAddress(video)
		return address, []string{address, content.VideoShort(video)}
	}
	return address, []string{address}
}

// setSaid puts what is said in an article under the text it came with.
func (s *Server) setSaid(ctx context.Context, id int64, said []transcript.Line) error {
	notes, err := s.Store.FeedContent(ctx, id)
	if err != nil {
		return err
	}
	whole := withNotes(notes, said)
	if err := s.Store.SetPage(ctx, id, whole, content.Text(whole, content.MaxText), true, "", s.Now()); err != nil {
		return err
	}
	s.wakeVectors()
	return nil
}

// itemAt is the first article the person may see whose page is at one of the addresses; 0 when there is none.
func (s *Server) itemAt(ctx context.Context, addresses ...string) (int64, error) {
	var ids []int64
	for _, address := range addresses {
		at, err := s.Store.ItemsAt(ctx, address)
		if err != nil {
			return 0, err
		}
		ids = append(ids, at...)
	}
	for _, id := range ids {
		_, err := s.Store.Item(ctx, id)
		if errors.Is(err, store.ErrNotFound) { // of a source not followed any more
			continue
		}
		return id, err
	}
	return 0, nil
}

// pageSent reads a page a browser or an agent sent, as webPage does one it asked for. It is as much anyone's text as any
// other: cleaned, and never an instruction. A piece of a page, without its frame, is taken whole however short.
func (s *Server) pageSent(address, title, page string) store.Page {
	u, _ := url.Parse(address) // CleanAddress made it
	p := store.Page{URL: address, Source: store.Site(address)}
	found, err := content.ReadPage([]byte(page), "text/html; charset=utf-8", u, s.Signer)
	if err != nil {
		s.Log.Info("page sent", "err", err)
	}
	p.Title, p.Author, p.Content, p.Text = found.Title, found.Author, found.Safe, found.Text
	if found.Site != "" {
		p.Source = found.Site
	}
	if p.Text == "" && !strings.Contains(strings.ToLower(page), "<body") {
		p.Content, p.Text = content.Clean(page, u, s.Signer)
	}
	if p.Title == "" {
		p.Title = content.Line(title, 300)
	}
	if p.Title == "" {
		p.Title = store.AddressTitle(address)
	}
	return p
}

// addSaved makes a page an article of the source of saved pages, which calls it guid, dated when it was saved, so that the
// last one saved is the first in the list. Its site stands for an author it does not name.
func (s *Server) addSaved(ctx context.Context, p store.Page, guid string, saved time.Time, source string) (int64, error) {
	author := p.Author
	if author == "" {
		author = p.Source
	}
	picture := content.Picture(p.Content)
	if video := content.VideoID(p.URL); video != "" {
		picture = s.Signer.ImagePath(content.VideoPicture(video))
	}
	return s.addToSaved(ctx, store.NewItem{GUID: guid, URL: p.URL, Title: p.Title, Author: author, Content: p.Content,
		Summary: content.Shorten(p.Text, 280), Text: p.Text, Published: saved, Picture: picture}, source)
}

func (s *Server) addToSaved(ctx context.Context, in store.NewItem, source string) (int64, error) {
	src, err := s.Store.SavedSource(ctx, source, s.Now())
	if err != nil {
		return 0, err
	}
	if _, err := s.Store.AddItems(ctx, src.ID, []store.NewItem{in}, s.Now()); err != nil {
		return 0, err
	}
	s.Added()
	return s.Store.ItemOf(ctx, src.ID, in.GUID)
}
