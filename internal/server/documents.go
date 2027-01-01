package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/document"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Books and documents a person brings to read later (OpenSpec: saving, "A file to read").
const (
	maxDocument  = 50 << 20
	documentWait = 15 * time.Minute // to send the file: a home's upload may be slow
)

var (
	errDocumentKind   = &failure{http.StatusBadRequest, "document_kind", "Read reads EPUB, PDF, Word (.docx), Markdown, text and HTML files, and pictures."}
	errDocumentLocked = &failure{http.StatusUnprocessableEntity, "document_locked", "This file is locked, with a password or by the shop it comes from, so it cannot be read here."}
	errDocumentApart  = &failure{http.StatusServiceUnavailable, "document_apart", "This server cannot read PDF and Word files: its system does not let it start its own program again. Other files work."}
	errOriginalGone   = &failure{http.StatusNotFound, "original_missing", "The original of this is not on the server any more. Bring in the same file again to put it back."}
	errOriginalAway   = &failure{http.StatusServiceUnavailable, "original_away", "The storage that holds the original does not give it now. The text is here; try again later."}
	errDocumentBroken = &failure{http.StatusUnprocessableEntity, "document_broken", "This file cannot be read: it may be damaged."}
)

func (s *Server) documentRoutes() {
	s.handle("POST /api/v1/files", signedIn.demoDenied(), s.addDocument)
	s.handle("GET /api/v1/items/{id}/file", signedIn, s.itemFile)
}

func (s *Server) addDocument(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	_ = http.NewResponseController(w).SetReadDeadline(s.Now().Add(documentWait)) // a test's recorder has none
	file, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	it, err := s.readDocument(r.Context(), r.URL.Query().Get("name"), file, savedName(r))
	if err != nil {
		return err
	}
	return s.answerItem(w, r, it)
}

// readDocument makes a file an article under Later, with the file beside it. The same file again is that article.
func (s *Server) readDocument(ctx context.Context, name string, file []byte, source string) (*store.Item, error) {
	name = content.Line(name, 200)
	kind := document.Kind(name, file)
	if kind == "" {
		return nil, errDocumentKind
	}
	sum := sha256.Sum256(file)
	hash := hex.EncodeToString(sum[:])
	s.documents.Lock() // one at a time: a book takes memory
	defer s.documents.Unlock()
	var it *store.Item
	if err := s.Store.MendFile(ctx, hash, file); err != nil {
		return nil, err
	}
	f, err := s.Store.FileOf(ctx, hash)
	if err == nil {
		it, err = s.Store.Item(ctx, f.Item)
	}
	if errors.Is(err, store.ErrNotFound) { // new, or of a source not followed any more
		it, err = s.addFile(ctx, name, kind, hash, file, source)
	}
	if err != nil {
		return nil, err
	}
	if err := s.Store.SetLater(ctx, it.ID, s.Now(), time.Time{}); err != nil {
		return nil, err
	}
	s.wakeLinker()
	return s.Store.Item(ctx, it.ID)
}

func (s *Server) addFile(ctx context.Context, name, kind, hash string, file []byte, source string) (*store.Item, error) {
	in, err := s.fileText(ctx, name, kind, hash, file)
	if err != nil {
		return nil, err
	}
	id, err := s.storeFile(ctx, *in, name, hash, file, source)
	if err != nil {
		return nil, err
	}
	return s.Store.Item(ctx, id)
}

// fileText reads a file as the article it becomes.
func (s *Server) fileText(ctx context.Context, name, kind, hash string, file []byte) (*store.NewItem, error) {
	d, err := document.Apart(ctx, s.Program, kind, file)
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(err, document.ErrLocked):
		return nil, errDocumentLocked
	case errors.Is(err, document.ErrNoReader):
		s.Log.Error("cannot read PDF and Word files", "err", err)
		return nil, errDocumentApart
	case err != nil:
		s.Log.Info("document", "type", kind, "err", err)
		return nil, errDocumentBroken
	}
	page := content.Page{}
	if kind == document.HTML { // the article in it, when it has one
		at, _ := url.Parse("https://" + hash + ".file.invalid/")
		if page, err = content.ReadPage(file, "text/html", at, s.Signer); err != nil {
			s.Log.Info("document", "type", kind, "err", err)
		}
		d.Title, d.Author = page.Title, page.Author
		if page.Safe != "" {
			d.Parts = []document.Part{{HTML: page.Safe}}
		}
	}
	pieces := make([]content.Piece, len(d.Parts))
	for i, p := range d.Parts {
		pieces[i] = content.Piece(p)
	}
	chapters := make([]content.Chapter, len(d.Chapters))
	for i, c := range d.Chapters {
		chapters[i] = content.Chapter(c)
	}
	safe, text, chapters := content.CleanFile(pieces, chapters, hash, document.Pictures(kind), s.Signer)
	in := store.NewItem{GUID: "file:" + hash, Title: content.Line(d.Title, 300), Author: content.Line(d.Author, 200), Published: s.Now(),
		Content: safe, Text: text, EnclosureType: kind, Chapters: chapters}
	if in.Title == "" {
		in.Title = document.Name(name)
	}
	if in.Title == "" {
		in.Title = "File"
	}
	in.Summary, in.Picture = content.Shorten(in.Text, 280), content.Picture(in.Content)
	return &in, nil
}

// storeFile makes that article one of the source of saved pages, with the file beside it.
func (s *Server) storeFile(ctx context.Context, in store.NewItem, name, hash string, file []byte, source string) (int64, error) {
	id, err := s.addToSaved(ctx, in, source)
	if err != nil {
		return 0, err
	}
	if err := s.Store.SetFile(ctx, id, name, in.EnclosureType, hash, file); err != nil {
		return 0, err
	}
	return id, s.Store.SetChapters(ctx, id, in.Chapters)
}

// itemFile gives the original back.
func (s *Server) itemFile(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	_, err = s.Store.Item(r.Context(), id)
	var f *store.Original
	if err == nil {
		f, err = s.Store.ItemFile(r.Context(), id)
	}
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	original, err := f.Open(r.Context())
	if errors.Is(err, store.ErrOriginalMissing) {
		return errOriginalGone
	} else if errors.Is(err, store.ErrOriginalAway) {
		s.Log.Warn("an original did not come from the storage", "error", err)
		return errOriginalAway
	} else if err != nil {
		return err
	}
	defer func() { _ = original.Close() }()
	how := "attachment"
	h := w.Header()
	h.Set("Content-Type", f.Type)
	if f.Type == document.PDF { // which a browser shows by itself, apart from this app
		how = "inline"
	} else {
		// A page in a file could carry a script, and it is anyone's.
		h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	}
	name := f.Name
	if name == "" {
		name = "file"
	}
	h.Set("Content-Disposition", mime.FormatMediaType(how, map[string]string{"filename": name}))
	h.Set("Cache-Control", "private, no-cache")
	h.Set("ETag", `"`+f.Hash+`"`)
	http.ServeContent(w, r, "", time.Time{}, io.NewSectionReader(original, 0, f.Size))
	return nil
}

// fileImage is a picture from inside a book, at the address content.CleanFile gave it.
func (s *Server) fileImage(ctx context.Context, address string) ([]byte, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, errNotFound
	}
	f, err := s.Store.FileOf(ctx, strings.TrimSuffix(u.Hostname(), ".file.invalid"))
	if errors.Is(err, store.ErrNotFound) || err == nil && !document.Pictures(f.Type) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	original, err := f.Open(ctx)
	if errors.Is(err, store.ErrOriginalMissing) || errors.Is(err, store.ErrOriginalAway) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	defer func() { _ = original.Close() }()
	body, err := document.Image(f.Type, original, f.Size, strings.TrimPrefix(u.Path, "/"))
	if err != nil {
		return nil, errImage
	}
	return body, nil
}
