package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

var errPageAddress = &failure{http.StatusBadRequest, "page_address", "Write the address of a web page, such as https://go.dev/blog/go1.22."}

// keepPage keeps the web page at address, whether or not its site is followed (OpenSpec: memory, "Keeping a web
// page"). The page of an article the person may see is kept as that article; one kept already is given back, and read
// again only if its text is missing. A page that cannot be read is kept as a title and a link.
func (s *Server) keepPage(ctx context.Context, address, title, category string) (*store.Kept, error) {
	address, ok := store.CleanAddress(address)
	if !ok {
		return nil, errPageAddress
	}
	if _, err := store.CleanCategory(category); err != nil {
		return nil, memoryErr(err)
	}
	known, err := s.Store.KeptAt(ctx, address)
	if err == nil && !known.LinkOnly {
		return known, nil
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if k, err := s.keepItemAt(ctx, address, category); k != nil || err != nil {
		return k, err
	}
	if s.Demo {
		return nil, errDemo
	}
	p := s.webPage(ctx, address, title)
	if ctx.Err() != nil {
		return nil, ctx.Err() // stopped: not a page without text
	}
	if p.URL != address { // it led to another: that one may be an article
		if k, err := s.keepItemAt(ctx, p.URL, category); k != nil || err != nil {
			return k, err
		}
	}
	var k *store.Kept
	if known != nil { // a link kept before, which may lead to another address: it gets the text, and stays one
		if err := s.Store.FillKept(ctx, known.ID, p, s.Now()); err != nil {
			return nil, err
		}
		k, err = s.Store.KeptOne(ctx, known.ID)
	} else {
		k, err = s.Store.KeepPage(ctx, p, category, s.Now())
	}
	if err != nil {
		return nil, memoryErr(err)
	}
	s.wakeVectors()
	return k, nil
}

// keepItemAt keeps the article the person may see whose page is at address; nil when there is none.
func (s *Server) keepItemAt(ctx context.Context, address, category string) (*store.Kept, error) {
	ids, err := s.Store.ItemsAt(ctx, address)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		k, err := s.keepItem(ctx, id, category)
		if errors.Is(err, errNotFound) { // of a source not followed any more
			continue
		}
		return k, err
	}
	return nil, nil
}

// webPage reads the page at address, through the owner's proxy when it does not answer directly and there is one, as
// for a source being added. When it cannot be read, or has no text to speak of, it has only an address and a title:
// its own, the one given, or what its address says.
func (s *Server) webPage(ctx context.Context, address, title string) store.Page {
	p, _, _ := s.readWebPage(ctx, address, title)
	return p
}

// readWebPage is webPage, saying why a page was not read as getPage does.
func (s *Server) readWebPage(ctx context.Context, address, title string) (p store.Page, settled bool, err error) {
	u, _ := url.Parse(address) // CleanAddress made it
	p = store.Page{URL: address, Title: content.Line(title, 300), Source: store.Site(address)}
	if video := content.VideoID(address); video != "" {
		return s.videoPage(ctx, p, video)
	}
	a, settled, err := s.getPage(ctx, address, nil, false)
	if err != nil && s.Client.HasProxy() && !errors.Is(err, outbound.ErrRefused) && s.Client.Check(u) == nil && ctx.Err() == nil {
		a, settled, err = s.getPage(ctx, address, nil, true)
	}
	if err == nil {
		read, rerr := content.ReadPage(a.Body, a.ContentType, a.URL, s.Signer)
		if rerr != nil {
			s.Log.Info("web page", "err", rerr)
		}
		if read.Text != "" {
			p = store.Page{URL: address, Title: read.Title, Author: read.Author, Source: read.Site, Published: read.Published,
				Content: read.Safe, Text: read.Text}
			// Only a page that was read says where it is: one that was not may have led to a sign-in.
			if final, ok := store.CleanAddress(a.URL.String()); ok {
				p.URL = final
			}
			if p.Source == "" {
				p.Source = store.Site(a.URL.String())
			}
			if p.Title == "" {
				p.Title = content.Line(title, 300)
			}
		} else {
			settled, err = true, errPage // it answered, with no article: another time it would say the same
			if p.Title == "" {
				p.Title = read.Title
			}
		}
	}
	if p.Title == "" {
		p.Title = store.AddressTitle(address)
	}
	return p, settled, err
}

// videoNames is where YouTube says the title of a video and whose it is, to anyone who embeds it. A variable for the tests.
var videoNames = "https://www.youtube.com/oembed"

// videoPage is the page of a video: its title and its channel. The page itself has no article, and what is said in it
// YouTube gives only to a browser: the person's own sends it (extension/video.js).
func (s *Server) videoPage(ctx context.Context, p store.Page, video string) (store.Page, bool, error) {
	p.URL, p.Source = content.VideoAddress(video), "YouTube"
	a, settled, err := s.getFile(ctx, outbound.Request{URL: videoNames + "?format=json&url=" + url.QueryEscape(p.URL), Accept: "application/json", Limit: 1 << 16})
	var said struct {
		Title  string `json:"title"`
		Author string `json:"author_name"`
	}
	if err == nil {
		settled, err = true, errPage // as a page without an article
		if json.Unmarshal(a.Body, &said) == nil {
			p.Author = content.Line(said.Author, 200)
			if t := content.Line(said.Title, 300); t != "" {
				p.Title = t
			}
		}
	}
	if p.Title == "" {
		p.Title = store.AddressTitle(p.URL)
	}
	return p, settled, err
}
