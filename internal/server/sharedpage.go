package server

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Sharing the page of something kept (OpenSpec: memory, "Sharing a page"): what the person highlighted in it and what
// they wrote, at a secret address. The text is not there: it is not the person's to publish.

func (s *Server) sharedPageRoutes() {
	s.handle("PUT /api/v1/memory/{id}/page", signedIn.demoDenied(), s.sharePage)
	s.handle("DELETE /api/v1/memory/{id}/page", signedIn.demoDenied(), s.unsharePage)
	s.handle("GET /shared/{secret}", public("a friend has no account here: the address of a page the person shared is the secret").demoDenied(), s.sharedPage)
}

// pageView is the shared page of something kept, for the person who shares it.
type pageView struct {
	URL   string    `json:"url"`
	Since time.Time `json:"since"`
}

// pageOf is how something kept is shared, nil when it is not.
func (s *Server) pageOf(ctx context.Context, keptID int64) (*pageView, error) {
	secret, since, err := s.Store.SharedPage(ctx, keptID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &pageView{s.address(ctx) + "/shared/" + secret, since}, nil
}

func (s *Server) sharePage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		// Renew gives it another address; the one it had ends.
		Renew bool `json:"renew"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.SharePage(r.Context(), id, in.Renew, s.Now()); err != nil {
		return shareFailed(err, errNotFound)
	}
	page, err := s.pageOf(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"page": page})
	return nil
}

func (s *Server) unsharePage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.UnsharePage(r.Context(), id); err != nil {
		return shareFailed(err, errNotShared)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// sharePageTool is share_kept.
func (s *Server) sharePageTool(ctx context.Context, decode func(any) error) (any, error) {
	if s.Demo {
		return nil, errDemo
	}
	var in struct {
		ID int64
		Do string
	}
	if err := decode(&in); err != nil {
		return nil, err
	}
	var err error
	switch in.Do {
	case "", "share", "renew":
		err = shareFailed(s.Store.SharePage(ctx, in.ID, in.Do == "renew", s.Now()), errNotFound)
	case "stop":
		err = shareFailed(s.Store.UnsharePage(ctx, in.ID), errNotShared)
	default:
		err = errShareDo
	}
	if err != nil {
		return nil, err
	}
	page, err := s.pageOf(ctx, in.ID)
	return map[string]any{"page": page}, err
}

// sharedPage answers whoever has the address, with a page that asks nothing else of this server or of another. An
// address that ended is the same as one that never was.
func (s *Server) sharedPage(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if !s.feedLimit.allow(network(clientAddress(r)), s.Now()) {
		return errSlowDown
	}
	h := w.Header()
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Cache-Control", "private, no-cache") // asked again each time, so that ending it ends it
	id, err := s.Store.PageAt(r.Context(), r.PathValue("secret"))
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	k, err := s.Store.KeptOne(r.Context(), id)
	if err != nil {
		return memoryErr(err)
	}
	var body bytes.Buffer
	if err := pageTemplate.Execute(&body, pageData{k, siteOf(k.URL)}); err != nil {
		return err
	}
	// Only its own style: nothing in it runs, loads or is sent.
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body.Bytes())
	return nil
}

type pageData struct {
	*store.Kept
	Site string
}

// siteOf is the name of the site of a web address, empty for any other address.
func siteOf(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

// The colours are those of the default theme (web/src/index.css), and the type is that of an article.
var pageTemplate = template.Must(template.New("page").Parse(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width">
<meta name="robots" content="noindex, nofollow">
<title>{{.Title}}</title>
<style>
:root { color-scheme: light dark; --ground: light-dark(#fff, #0f1522); --strong: light-dark(#0f172a, #f1f5f9);
  --text: light-dark(#334155, #cbd5e1); --muted: light-dark(#5b6779, #94a3b8); --accent: light-dark(#047857, #34d399) }
body { margin: 0; background: var(--ground); color: var(--text); font: 1.0625rem/1.6 Charter, "Iowan Old Style", Georgia, serif }
main { max-width: 38rem; margin: 0 auto; padding: 4rem 1.25rem 5rem }
h1 { margin: .75rem 0; color: var(--strong); font-size: 2rem; line-height: 1.2; text-wrap: balance; overflow-wrap: anywhere }
.meta, footer { color: var(--muted); font: .875rem/1.5 system-ui, sans-serif }
a { color: var(--accent) }
p { white-space: pre-line; overflow-wrap: anywhere }
figure { margin: 2.5rem 0 0 }
blockquote { margin: 0; padding-left: 1rem; border-left: 2px solid var(--accent); color: var(--strong); font-size: 1.1875rem; white-space: pre-line; overflow-wrap: anywhere }
figcaption { margin: .75rem 0 0 1.125rem; white-space: pre-line; overflow-wrap: anywhere }
footer { margin-top: 4rem }
</style>
</head>
<body>
<main>
<div class="meta">{{.Source}}{{if and .Author (ne .Author .Source)}} · {{.Author}}{{end}}</div>
<h1>{{.Title}}</h1>
{{if .Site}}<a class="meta" href="{{.URL}}" rel="noopener noreferrer nofollow">{{.Site}} ↗</a>{{end}}
{{if .Note}}<p>{{.Note}}</p>{{end}}
{{range .Marks}}<figure><blockquote>{{.Quote}}</blockquote>{{if .Note}}<figcaption>{{.Note}}</figcaption>{{end}}</figure>
{{end}}<footer>OpenTodo Read</footer>
</main>
</body>
</html>
`))
