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
)

// maxSaved bounds the request that saves a page as it is seen: as much as a page may be when Read asks for it itself,
// and the JSON around it.
const maxSaved = pageLimit + 1<<20

func (s *Server) saveRoutes() {
	s.handle("POST /api/v1/saved", signedIn, s.savePage)
}

// savePage puts a web page in Later (OpenSpec: saving, "A page for later").
func (s *Server) savePage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		URL   string `json:"url"`
		Title string `json:"title"`
		// HTML is the page as the person sees it, when a browser sends it: then its site is not asked.
		HTML string `json:"html"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	it, err := s.saveForLater(r.Context(), in.URL, in.Title, in.HTML, savedName(r))
	if err != nil {
		return err
	}
	return s.answerItem(w, r, it)
}

// savedName is what the source of what is saved is called when it is made, in the person's language.
func savedName(r *http.Request) string {
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "it") {
		return "Salvati"
	}
	return "Saved"
}

// saveForLater makes the page at address an article under Later. The page of an article the person has already is that
// article, which gets the text sent when it is the longer one, as that of a page behind a sign-in is. source is what the
// source of saved pages is called when this is the first.
func (s *Server) saveForLater(ctx context.Context, address, title, page, source string) (*store.Item, error) {
	address, ok := store.CleanAddress(address)
	if !ok {
		return nil, errPageAddress
	}
	id, err := s.itemAt(ctx, address)
	if err != nil {
		return nil, err
	}
	var p store.Page
	if page != "" {
		p = s.pageSent(address, title, page)
	} else if id == 0 {
		if s.Demo {
			return nil, errDemo
		}
		if p = s.webPage(ctx, address, title); ctx.Err() != nil {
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
		if id, err = s.addSaved(ctx, p, source); err != nil {
			return nil, err
		}
	} else if p.Text != "" {
		it, err := s.Store.Item(ctx, id)
		if err != nil {
			return nil, err
		}
		if utf8.RuneCountInString(p.Text) > utf8.RuneCountInString(content.Text(it.Content, content.MaxText)) {
			if err := s.Store.SetPage(ctx, id, p.Content, p.Text, false, "", now); err != nil {
				return nil, err
			}
			s.wakeVectors()
		}
	}
	if err := s.Store.SetLater(ctx, id, now, time.Time{}); err != nil {
		return nil, err
	}
	s.wakePages() // one whose text was not read is tried again
	s.wakeLinker()
	return s.Store.Item(ctx, id)
}

// itemAt is the first article the person may see whose page is at address; 0 when there is none.
func (s *Server) itemAt(ctx context.Context, address string) (int64, error) {
	ids, err := s.Store.ItemsAt(ctx, address)
	if err != nil {
		return 0, err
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

// addSaved makes a page an article of the source of saved pages, dated when it was saved, so that the last one saved is
// the first in the list. Its site stands for an author it does not name.
func (s *Server) addSaved(ctx context.Context, p store.Page, source string) (int64, error) {
	now := s.Now()
	src, err := s.Store.SavedSource(ctx, source, now)
	if err != nil {
		return 0, err
	}
	author := p.Author
	if author == "" {
		author = p.Source
	}
	if _, err := s.Store.AddItems(ctx, src.ID, []store.NewItem{{GUID: p.URL, URL: p.URL, Title: p.Title, Author: author, Content: p.Content,
		Summary: content.Shorten(p.Text, 280), Text: p.Text, Published: now, Picture: content.Picture(p.Content)}}, now); err != nil {
		return 0, err
	}
	s.Added()
	return s.itemAt(ctx, p.URL)
}
