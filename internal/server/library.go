package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/document"
	"github.com/OpenTodoApp/OpenTodoRead/internal/readlater"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A library of Readwise Reader (OpenSpec: memory, "Bringing in a Reader library"). What was still to read goes under Later
// and what was archived in the memory. The archived web pages are links as any other app's (imports.go); here is what else
// it holds: what is still to read, PDFs and EPUBs, and what came by email and has no address.

// libraryFile is a PDF or an EPUB of a library.
type libraryFile struct {
	name, kind, hash string
	data             []byte
}

// bringLibrary brings in those of a library, or only counts the new ones. kept are the addresses of the same file that go
// in the memory without passing here.
func (s *Server) bringLibrary(ctx context.Context, f *readlater.File, all []*readlater.Link, kept []string, bring bool, source string, out *imported) error {
	seen := map[string]bool{}
	for _, address := range kept {
		seen["reader:"+store.AddressKey(address)] = true
	}
	// What is in the file twice is where the person was done with it.
	slices.SortStableFunc(all, func(a, b *readlater.Link) int {
		switch {
		case a.Unread == b.Unread:
			return 0
		case b.Unread:
			return -1
		}
		return 1
	})
	for _, l := range all {
		added, err := s.bringOne(ctx, f, l, seen, bring, source)
		var refused *failure
		if errors.As(err, &refused) { // a locked or damaged file does not stop the others
			out.Found--
			out.WithText--
			out.Skipped++
			if l.Unread {
				out.Later--
			}
			continue
		} else if err != nil {
			return err
		}
		if added {
			out.Added++
		}
	}
	return nil
}

// bringOne brings in one thing and says whether it is new. The same thing is one with the same address, the same file or
// the same ID in Reader; it only gets what it lacks, and its place, notes and whether it was read stay.
func (s *Server) bringOne(ctx context.Context, f *readlater.File, l *readlater.Link, seen map[string]bool, bring bool, source string) (bool, error) {
	var at []string
	if l.URL != "" {
		l.URL, at = onePage(l.URL)
	}
	file := s.libraryFile(f, l)
	if l.URL == "" && file == nil && !l.HasPage() {
		return false, errDocumentBroken
	}
	guid := readerGUID(l)
	it, err := s.libraryItem(ctx, guid, file, at)
	if err != nil {
		return false, err
	}
	var kept *store.Kept
	for _, address := range at {
		if it != nil || kept != nil {
			break
		}
		if kept, err = s.Store.KeptAt(ctx, address); errors.Is(err, store.ErrNotFound) {
			kept = nil
		} else if err != nil {
			return false, err
		}
	}
	if !bring {
		known := kept != nil || it != nil && (l.Unread || it.Kept > 0)
		keys := []string{guid}
		if file != nil {
			keys = append(keys, file.hash)
		}
		for _, key := range keys {
			known, seen[key] = known || seen[key], true
		}
		return !known, nil
	}
	if file != nil {
		if err := s.Store.MendFile(ctx, file.hash, file.data); err != nil {
			return false, err
		}
	}

	in := s.savedLink(f, l)
	var made *store.NewItem // of a file whose text is needed
	hasFile := it != nil && it.File() != ""
	bare := it != nil && content.Text(it.Content, leastSaved) == "" || kept != nil && (kept.LinkOnly || kept.Waiting)
	if file != nil && !hasFile && (it == nil && kept == nil || bare && file.kind == document.PDF) {
		s.documents.Lock() // one at a time: a book takes memory
		made, err = s.fileText(ctx, file.name, file.kind, file.hash, file.data)
		s.documents.Unlock()
		var refused *failure
		if errors.As(err, &refused) && l.URL != "" { // the link is worth having without it
			file = nil
		} else if err != nil {
			return false, err
		} else {
			in.Content, in.Text = made.Content, made.Text
		}
	}
	now := s.Now()
	fresh := it == nil
	var id int64
	switch {
	case kept != nil || it == nil && file == nil && !l.Unread && l.URL != "":
		added, err := s.Store.Import(ctx, []store.Imported{in}, now)
		return added > 0, err
	case it != nil:
		id = it.ID
		if !hasFile && !it.Page.Refused && in.Better(it.Content, content.Text(it.Content, content.MaxText)) {
			if err := s.Store.SetPage(ctx, id, in.Content, in.Text, in.Said, "", now); err != nil {
				return false, err
			}
			if in.Said && it.Place > 0 && it.Place < utf8.RuneCountInString(in.Text) { // the same words: they go on from there, on the day they were at it
				if err := s.Store.SetPlace(ctx, id, it.Place, savedOr(it.TouchedAt, now)); err != nil {
					return false, err
				}
			}
		}
	case file != nil:
		made.GUID, made.Published = guid, savedOr(l.Saved, now)
		if t := content.Line(l.Title, 300); t != "" {
			made.Title = t
		}
		if id, err = s.storeFile(ctx, *made, file.name, file.hash, file.data, source); err != nil {
			return false, err
		}
	default:
		if l.URL != "" {
			guid = l.URL
		}
		if in.Title == "" {
			in.Title = f.From
		}
		page := in.Page
		if in.Said { // what is said is beside what an article came with, which here is nothing
			page.Content, page.Text = "", ""
		}
		if id, err = s.addSaved(ctx, page, guid, savedOr(l.Saved, now), source); err != nil {
			return false, err
		}
		if in.Said {
			if err := s.Store.SetPage(ctx, id, in.Content, in.Text, true, "", now); err != nil {
				return false, err
			}
		}
	}
	if !l.Unread {
		return s.Store.ImportItem(ctx, id, in, fresh, now)
	}
	if it != nil && it.Kept > 0 {
		return false, nil
	}
	return fresh, s.Store.ImportLater(ctx, id, labelsOf(l.Tags), l.Saved, fresh, now)
}

// readerGUID is what the source of saved pages calls something of a library that has no address there: a PDF or an EPUB by
// the address it was at, so that a link to it is known for the same, and anything else by its ID in Reader.
func readerGUID(l *readlater.Link) string {
	if at := store.AddressKey(l.URL); at != "" {
		return "reader:" + at
	}
	return "reader:" + l.ID
}

// libraryItem is the article that is the same thing already; nil when there is none.
func (s *Server) libraryItem(ctx context.Context, guid string, file *libraryFile, at []string) (*store.Item, error) {
	id, err := s.Store.SavedItem(ctx, guid)
	if errors.Is(err, store.ErrNotFound) && file != nil {
		var o *store.Original
		if o, err = s.Store.FileOf(ctx, file.hash); err == nil {
			id = o.Item
		}
	}
	if err == nil {
		var it *store.Item
		if it, err = s.Store.Item(ctx, id); err == nil {
			return it, nil
		}
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	if id, err = s.itemAt(ctx, at...); err != nil || id == 0 {
		return nil, err
	}
	return s.Store.Item(ctx, id)
}

// libraryFile unpacks the PDF or EPUB of a thing; nil when it has none that can be read.
func (s *Server) libraryFile(f *readlater.File, l *readlater.Link) *libraryFile {
	if !l.HasFile() {
		return nil
	}
	name, data, err := f.Original(l, maxDocument)
	kind := ""
	if err == nil {
		kind = document.Kind(name, data)
	}
	if kind != document.PDF && kind != document.EPUB {
		return nil
	}
	if l.Title != "" { // Reader's own name for it has its ID in it
		name = l.Title + map[string]string{document.PDF: ".pdf", document.EPUB: ".epub"}[kind]
	}
	sum := sha256.Sum256(data)
	return &libraryFile{name: content.Line(name, 200), kind: kind, hash: hex.EncodeToString(sum[:]), data: data}
}

func savedOr(saved, now time.Time) time.Time {
	if saved.IsZero() {
		return now
	}
	return saved
}

// labelsOf are the tags of something as names of collections.
func labelsOf(tags []string) []string {
	var all []string
	for _, t := range tags {
		if t = content.Line(t, labelMost); t != "" && !slices.Contains(all, t) {
			all = append(all, t)
		}
	}
	return all
}
