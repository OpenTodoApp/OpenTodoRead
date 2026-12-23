package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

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
	if k, err := s.Store.KeptAt(ctx, address); err == nil && !k.LinkOnly {
		return k, nil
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
	k, err := s.Store.KeepPage(ctx, p, category, s.Now())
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
	u, _ := url.Parse(address) // CleanAddress made it
	p := store.Page{URL: address, Title: content.Line(title, 300), Source: strings.TrimPrefix(u.Hostname(), "www.")}
	a, _, err := s.getPage(ctx, address, nil, false)
	if err != nil && s.Client.HasProxy() && !errors.Is(err, outbound.ErrRefused) && s.Client.Check(u) == nil && ctx.Err() == nil {
		a, _, err = s.getPage(ctx, address, nil, true)
	}
	if err == nil {
		read, err := content.ReadPage(a.Body, a.ContentType, a.URL, s.Signer)
		if err != nil {
			s.Log.Info("web page", "err", err)
		}
		if read.Text != "" {
			p = store.Page{URL: address, Title: read.Title, Author: read.Author, Source: read.Site, Published: read.Published,
				Content: read.Safe, Text: read.Text}
			// Only a page that was read says where it is: one that was not may have led to a sign-in.
			if final, ok := store.CleanAddress(a.URL.String()); ok {
				p.URL = final
			}
			if p.Source == "" {
				p.Source = strings.TrimPrefix(a.URL.Hostname(), "www.")
			}
			if p.Title == "" {
				p.Title = content.Line(title, 300)
			}
		} else if p.Title == "" {
			p.Title = read.Title
		}
	}
	if p.Title == "" {
		p.Title = content.Line(strings.TrimPrefix(u.Hostname(), "www.")+strings.TrimRight(u.Path, "/"), 300)
	}
	return p
}
