package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/document"
	"github.com/OpenTodoApp/OpenTodoRead/internal/mail"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The addresses the person gives Read (OpenSpec: sources, "Letters sent to an address of the person's"). A letter in the
// mailbox sent to one of them is known by its recipient alone: no filter or folder is made at the mail provider. At one
// for newsletters each newsletter becomes a source by itself; at one for Later a letter becomes an article to read, and
// the PDF and EPUB files it brings become documents.

const mailAddressesMost = 20

var errMailAddresses = &failure{http.StatusBadRequest, "mail_addresses",
	`Give at most 20 addresses, each once, for "newsletters" or "later".`}

type mailAddress struct {
	Address string `json:"address"`
	For     string `json:"for"` // newsletters or later
}

// mailAddresses replaces the addresses; the letters of the last 30 days sent to a new one are read at once. Only a person
// may: an address decides which of their mail is read.
func (s *Server) mailAddresses(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Addresses []mailAddress `json:"addresses"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	if _, err := s.Store.Mailbox(ctx); errors.Is(err, store.ErrNotFound) {
		return errMailNone
	} else if err != nil {
		return err
	}
	if len(in.Addresses) > mailAddressesMost {
		return errMailAddresses
	}
	list, given := make([]store.MailAddress, len(in.Addresses)), map[string]bool{}
	for i, a := range in.Addresses {
		address := mail.Address(a.Address)
		if address == "" || given[address] || (a.For != store.MailToSources && a.For != store.MailToLater) {
			return errMailAddresses
		}
		list[i], given[address] = store.MailAddress{Address: address, Purpose: a.For}, true
	}
	old, err := s.Store.MailAddresses(ctx)
	if err != nil {
		return err
	}
	for _, a := range old {
		delete(given, a.Address)
	}
	if err := s.Store.SetMailAddresses(ctx, list); err != nil {
		return err
	}
	if len(given) > 0 {
		var added []string
		for _, a := range list {
			if given[a.Address] {
				added = append(added, a.Address)
			}
		}
		if err := s.mailPass(ctx, nil, added); err != nil {
			return err
		}
	}
	return s.mailGet(w, r, v)
}

// mailSorter tells, from the headers of a pass, which letters to read and what for.
type mailSorter struct {
	s         *Server
	now       time.Time
	whole     bool              // the mode is every message of the folder
	purposes  map[string]string // an address of the person's -> what it is for
	sources   map[string]string // a followed sender -> its source
	dismissed map[string]bool
	seen      map[uint32]bool
	take      []sortedLetter
}

type sortedLetter struct {
	uid    uint32
	source string // empty: for Later
}

func (s *Server) newMailSorter(ctx context.Context, m *store.Mailbox, now time.Time) (*mailSorter, error) {
	p := &mailSorter{s: s, now: now, whole: m.Mode == store.MailFolder, purposes: map[string]string{}, sources: map[string]string{},
		dismissed: map[string]bool{}, seen: map[uint32]bool{}}
	addresses, err := s.Store.MailAddresses(ctx)
	if err != nil {
		return nil, err
	}
	for _, a := range addresses {
		p.purposes[a.Address] = a.Purpose
	}
	senders, err := s.Store.Senders(ctx)
	if err != nil {
		return nil, err
	}
	for _, x := range senders {
		if x.Following {
			p.sources[x.Address] = x.SourceID
		}
		p.dismissed[x.Address] = x.Dismissed
	}
	return p, nil
}

// look sorts the newest of the letters with these numbers, those that are wanted, and says the last number it saw.
func (p *mailSorter) look(ctx context.Context, c *mail.Conn, uids []uint32, wanted func(mail.Header) bool) (last uint32, err error) {
	uids = uids[max(0, len(uids)-mailMost):] // older ones are not news
	for start := 0; start < len(uids); start += mailBatch {
		hs, err := c.Headers(uids[start:min(start+mailBatch, len(uids))])
		if err != nil {
			return last, err
		}
		for _, h := range hs {
			last = max(last, h.UID)
			if p.seen[h.UID] || (wanted != nil && !wanted(h)) {
				continue
			}
			p.seen[h.UID] = true
			if err := p.sort(ctx, h); err != nil {
				return last, storeErr{err}
			}
		}
	}
	return last, nil
}

// purpose is what the address a letter was sent to is for; Later wins, as a person sends there on purpose.
func (p *mailSorter) purpose(h mail.Header) (is string) {
	for _, a := range h.To {
		switch p.purposes[a] {
		case store.MailToLater:
			return store.MailToLater
		case store.MailToSources:
			is = store.MailToSources
		}
	}
	return is
}

func (p *mailSorter) sort(ctx context.Context, h mail.Header) error {
	if h.From == "" {
		return nil
	}
	is := p.purpose(h)
	_, followed := p.sources[h.From]
	later := func() {
		if h.Size <= mail.MaxSent {
			p.take = append(p.take, sortedLetter{uid: h.UID})
		}
	}
	switch {
	case is == store.MailToLater:
		later()
		return nil
	case is == store.MailToSources && !h.List && !followed && !p.whole:
		later() // not a newsletter: the letter that asks to confirm one, which must be found and is no source
		return nil
	case is == "" && !h.List && !p.whole:
		return nil // a person, not a newsletter: nothing of it is kept
	}
	at := h.Date
	if at.IsZero() || at.After(p.now) {
		at = p.now
	}
	if err := p.s.Store.SeenLetter(ctx, h.From, h.Name, h.Subject, at, p.now); err != nil {
		return err
	}
	if !followed && !p.dismissed[h.From] && (p.whole || is == store.MailToSources) {
		src, err := p.s.Store.FollowSender(ctx, h.From, mailFolder, p.now)
		if errors.Is(err, store.ErrTooManySources) && is == store.MailToSources {
			later()
			return nil
		} else if err != nil {
			return err
		}
		p.sources[h.From], followed = src.ID, true
	}
	if followed && h.Size <= mail.MaxBytes {
		p.take = append(p.take, sortedLetter{h.UID, p.sources[h.From]})
	}
	return nil
}

var forwarded = regexp.MustCompile(`(?i)^(?:fwd?\s*:\s*)+`)

// keepLetterForLater makes a letter an article under Later, once, and the books and PDFs it brings documents beside it. It
// is as much anyone's text as a newsletter: cleaned, its images through this server, and never an instruction.
func (s *Server) keepLetterForLater(ctx context.Context, l *mail.Letter, now time.Time) error {
	const saved = "Saved"
	src, err := s.Store.SavedSource(ctx, saved, now)
	if err != nil {
		return err
	}
	// Its own prefix: what a letter calls itself is never the address of a saved page. One kept is never written over.
	guid := store.MailSourcePrefix + l.MessageID
	if _, err := s.Store.ItemOf(ctx, src.ID, guid); !errors.Is(err, store.ErrNotFound) {
		return err
	}
	files := 0
	for _, f := range l.Files {
		if kind := document.Kind(f.Name, f.Data); kind != document.PDF && kind != document.EPUB {
			continue
		}
		sum := sha256.Sum256(f.Data)
		if _, err := s.Store.FileOf(ctx, hex.EncodeToString(sum[:])); err == nil { // there already, perhaps read
			files++
			continue
		} else if !errors.Is(err, store.ErrNotFound) {
			return err
		}
		var refused *failure
		if _, err := s.readDocument(ctx, f.Name, f.Data, saved); errors.As(err, &refused) {
			continue // locked or damaged: the letter is kept
		} else if err != nil {
			return err
		}
		files++
	}
	base := &url.URL{Scheme: "https", Host: l.From[strings.LastIndex(l.From, "@")+1:]}
	safe, text := content.Clean(l.HTML, base, s.Signer)
	if files > 0 && text == "" && !strings.Contains(safe, "<img") {
		return nil // it was only the envelope of its files
	}
	title := forwarded.ReplaceAllString(l.Subject, "")
	if title == "" {
		title = content.Shorten(text, 80)
	}
	if title == "" {
		title = l.Name
	}
	published := l.Date
	if published.IsZero() {
		published = now
	}
	if _, err := s.Store.AddItems(ctx, src.ID, []store.NewItem{{GUID: guid, Title: title, Author: l.Name, Content: safe,
		Summary: content.Shorten(text, 280), Text: text, Published: published}}, now); err != nil {
		return err
	}
	id, err := s.Store.ItemOf(ctx, src.ID, guid)
	if err != nil {
		return err
	}
	if err := s.Store.SetLater(ctx, id, now, time.Time{}); err != nil {
		return err
	}
	s.Added()
	s.wakeLinker()
	return nil
}
