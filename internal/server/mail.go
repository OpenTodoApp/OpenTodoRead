package server

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/mail"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Newsletters from the person's own mailbox, read over IMAP as OpenTodo reads mail. Read only reads: the folder is
// examined, never selected, and nothing in the mailbox is flagged, moved or deleted. A person picks the senders to
// follow among those that send newsletters (List-Id or List-Unsubscribe), reads a whole folder, or subscribes with an
// address made for newsletters, whose senders are followed by themselves; each followed
// sender is a source of its own, theirs alone. The password is in the secrets file "mail", never in the database or
// an answer.

const (
	mailEvery  = 10 * time.Minute // how often the mailboxes are read
	mailMost   = 300              // messages looked at in one pass
	mailBatch  = 100              // headers asked at once
	mailFolder = "Newsletter"     // where followed newsletters land when the person names no folder
)

func (s *Server) mailRoutes() {
	s.handle("GET /api/v1/mail", signedIn, s.mailGet)
	s.handle("PUT /api/v1/mail", signedIn.demoDenied().humansOnly(), s.mailConnect)
	s.handle("DELETE /api/v1/mail", signedIn.humansOnly(), s.mailDisconnect)
	s.handle("GET /api/v1/mail/server", signedIn, s.mailServer)
	s.handle("GET /api/v1/mail/folders", signedIn.demoDenied(), s.mailFolders)
	s.handle("POST /api/v1/mail/senders", signedIn.demoDenied(), s.mailSenders)
	s.handle("POST /api/v1/mail/address", signedIn.demoDenied(), s.mailAddress)
	s.handle("DELETE /api/v1/mail/address", signedIn.demoDenied(), s.mailNoAddress)
	s.handle("POST /api/v1/mail/check", signedIn.demoDenied(), s.mailCheck)
}

type senderView struct {
	Address     string     `json:"address"`
	Name        string     `json:"name"`
	PerWeek     float64    `json:"perWeek"` // newsletters a week, from the last 30 days
	LastSubject string     `json:"lastSubject"`
	LastAt      *time.Time `json:"lastAt,omitempty"`
	Following   bool       `json:"following"`
	SourceID    string     `json:"sourceId,omitempty"`
	Dismissed   bool       `json:"dismissed"`
}

type mailView struct {
	Connected bool   `json:"connected"`
	Address   string `json:"address,omitempty"`
	Host      string `json:"host,omitempty"`
	Login     string `json:"login,omitempty"`
	Folder    string `json:"folder,omitempty"`
	Mode      string `json:"mode,omitempty"`
	// Letters is the address made for newsletters: who writes to it is followed by itself.
	Letters   string       `json:"letters,omitempty"`
	CheckedAt *time.Time   `json:"checkedAt,omitempty"`
	Problem   string       `json:"problem,omitempty"`
	Senders   []senderView `json:"senders"`
}

func (s *Server) mailViewOf(ctx context.Context) (mailView, error) {
	v := mailView{Senders: []senderView{}}
	m, err := s.Store.Mailbox(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return v, nil
	} else if err != nil {
		return v, err
	}
	v.Connected, v.Address, v.Host, v.Login, v.Folder, v.Mode, v.Problem, v.Letters = true, m.Address, m.Host, m.Login, m.Folder, m.Mode, m.Problem, m.Letters
	if !m.CheckedAt.IsZero() {
		at := m.CheckedAt.UTC()
		v.CheckedAt = &at
	}
	senders, err := s.Store.Senders(ctx)
	if err != nil {
		return v, err
	}
	since := s.Now().Add(-store.SenderWindow)
	for _, x := range senders {
		n := 0
		for _, t := range x.Letters {
			if t.After(since) {
				n++
			}
		}
		sv := senderView{Address: x.Address, Name: x.Name, LastSubject: x.LastSubject, Following: x.Following,
			Dismissed: x.Dismissed, PerWeek: float64(int(float64(n)*7/30*10+0.5)) / 10}
		if x.Following {
			sv.SourceID = x.SourceID
		}
		if !x.LastAt.IsZero() {
			at := x.LastAt.UTC()
			sv.LastAt = &at
		}
		v.Senders = append(v.Senders, sv)
	}
	return v, nil
}

func (s *Server) mailGet(w http.ResponseWriter, r *http.Request, v *visitor) error {
	view, err := s.mailViewOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

var (
	errMailInput = &failure{http.StatusBadRequest, "mail_input",
		`Give the address, and the password made for apps; the mode is "senders" or "folder".`}
	errMailNone   = &failure{http.StatusNotFound, "mail_none", "No mailbox is connected. Connect one in the app, on the Sources page."}
	errMailSignIn = &failure{http.StatusBadRequest, "mail_sign_in",
		"The mail server refused the user name or the password. Use a password made for apps, not the mailbox's own."}
	errMailFolder = &failure{http.StatusBadRequest, "mail_folder", "There is no folder with this name in the mailbox."}
)

// mailProblem says in plain words why a mailbox could not be read.
func mailProblem(err error) *failure {
	var f *failure
	switch {
	case errors.As(err, &f):
		return f
	case errors.Is(err, mail.ErrSignIn):
		return errMailSignIn
	case errors.Is(err, mail.ErrNoTLS):
		return &failure{http.StatusBadGateway, "mail_tls", "The mail server offers no encryption on this port, so the password was not sent. Use port 993."}
	case errors.Is(err, outbound.ErrRefused):
		return &failure{http.StatusBadRequest, "mail_address",
			"This server may not reach that address. A mail server on the local network needs OTR_ALLOW_PRIVATE."}
	default:
		var dns *net.DNSError
		if errors.As(err, &dns) {
			return &failure{http.StatusBadGateway, "mail_unreachable", "There is no mail server at this address. Check the server's name."}
		}
		return &failure{http.StatusBadGateway, "mail_unreachable", "The mail server could not be reached or did not answer as expected."}
	}
}

// mailInput is a mailbox to connect. A password left out keeps the saved one, for the same server and user.
type mailInput struct {
	Address  string  `json:"address"`
	Host     string  `json:"host"`
	Login    string  `json:"login"`
	Password *string `json:"password"`
	Folder   string  `json:"folder"`
	Mode     string  `json:"mode"`
}

func (s *Server) mailboxFrom(ctx context.Context, in mailInput) (store.Mailbox, error) {
	m := store.Mailbox{Address: strings.TrimSpace(in.Address), Host: mail.WithPort(in.Host),
		Login: strings.TrimSpace(in.Login), Folder: strings.TrimSpace(in.Folder), Mode: in.Mode}
	if m.Host == "" {
		m.Host = mail.Server(m.Address)
	}
	if m.Login == "" {
		m.Login = m.Address
	}
	if m.Folder == "" {
		m.Folder = "INBOX"
	}
	if m.Mode == "" {
		m.Mode = store.MailSenders
	}
	if in.Password != nil {
		m.Password = *in.Password
	} else if old, err := s.Store.Mailbox(ctx); err == nil && old.Host == m.Host && old.Login == m.Login {
		m.Password = old.Password
	}
	if !strings.Contains(m.Address, "@") || len(m.Address) > 254 || m.Host == "" || len(m.Host) > 255 || len(m.Login) > 254 ||
		m.Password == "" || len(m.Password) > 1024 || len(m.Folder) > 200 || (m.Mode != store.MailSenders && m.Mode != store.MailFolder) {
		return m, errMailInput
	}
	return m, nil
}

func (s *Server) openMailbox(ctx context.Context, m store.Mailbox) (*mail.Conn, error) {
	return mail.Open(ctx, s.Client.Dial, mail.Account{Addr: m.Host, User: m.Login, Password: m.Password, TLSConfig: s.MailTLS})
}

// mailConnect tries the mailbox (signing in and opening the folder) before saving it, then reads it once.
func (s *Server) mailConnect(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if !s.limit.allow("mail", s.Now()) {
		return errSlowDown
	}
	var in mailInput
	if err := read(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	m, err := s.mailboxFrom(ctx, in)
	if err != nil {
		return err
	}
	c, err := s.openMailbox(ctx, m)
	if err != nil {
		return mailProblem(err)
	}
	_, err = c.Examine(m.Folder)
	_ = c.Close()
	if err != nil {
		return errMailFolder
	}
	if err := s.Store.SetMailbox(ctx, m, s.Now()); err != nil {
		return err
	}
	if err := s.mailPass(ctx, nil); err != nil {
		return err
	}
	return s.mailGet(w, r, v)
}

func (s *Server) mailDisconnect(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.RemoveMailbox(r.Context()); errors.Is(err, store.ErrNotFound) {
		return errMailNone
	} else if err != nil {
		return err
	}
	return s.mailGet(w, r, v)
}

// mailServer guesses the mail server of an address, so that the person need not know it.
func (s *Server) mailServer(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	s.answer(w, http.StatusOK, map[string]string{"host": mail.Server(r.URL.Query().Get("address"))})
	return nil
}

func (s *Server) mailFolders(w http.ResponseWriter, r *http.Request, v *visitor) error {
	m, err := s.Store.Mailbox(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		return errMailNone
	} else if err != nil {
		return err
	}
	c, err := s.openMailbox(r.Context(), *m)
	if err != nil {
		return mailProblem(err)
	}
	defer func() { _ = c.Close() }()
	folders, err := c.Folders()
	if err != nil {
		return mailProblem(err)
	}
	if folders == nil {
		folders = []string{}
	}
	s.answer(w, http.StatusOK, map[string][]string{"folders": folders})
	return nil
}

// lettersAddress is an address of the mailbox made for newsletters: name+read-secret@domain, which mail providers
// deliver to name@domain. The secret is what keeps strangers from adding sources, and it is changed by making another.
func lettersAddress(address string) string {
	at := strings.LastIndex(address, "@")
	name, _, _ := strings.Cut(address[:at], "+")
	return strings.ToLower(name + "+read-" + rand.Text()[:12] + address[at:])
}

func (s *Server) setLettersAddress(ctx context.Context, on bool) error {
	m, err := s.Store.Mailbox(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return errMailNone
	} else if err != nil {
		return err
	}
	address := ""
	if on {
		address = lettersAddress(m.Address)
	}
	return s.Store.SetLettersAddress(ctx, address)
}

// mailAddress makes an address for newsletters, in place of the one of before.
func (s *Server) mailAddress(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.setLettersAddress(r.Context(), true); err != nil {
		return err
	}
	return s.mailGet(w, r, v)
}

func (s *Server) mailNoAddress(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.setLettersAddress(r.Context(), false); err != nil {
		return err
	}
	return s.mailGet(w, r, v)
}

type sendersInput struct {
	Follow  []string `json:"follow"`
	Dismiss []string `json:"dismiss"`
	Folder  string   `json:"folder"`
}

// mailSenders follows and dismisses senders; the newsletters of the last 30 days of those followed are read at once.
func (s *Server) mailSenders(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in sendersInput
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.chooseSenders(r.Context(), in); err != nil {
		return err
	}
	return s.mailGet(w, r, v)
}

func (s *Server) chooseSenders(ctx context.Context, in sendersInput) error {
	if len(in.Follow)+len(in.Dismiss) > 200 || len(in.Folder) > 100 {
		return errTooLarge
	}
	if _, err := s.Store.Mailbox(ctx); errors.Is(err, store.ErrNotFound) {
		return errMailNone
	} else if err != nil {
		return err
	}
	folder := strings.TrimSpace(in.Folder)
	if folder == "" {
		folder = mailFolder
	}
	var followed []string
	for _, a := range in.Follow {
		a = strings.ToLower(strings.TrimSpace(a))
		if _, err := s.Store.FollowSender(ctx, a, folder, s.Now()); errors.Is(err, store.ErrNotFound) {
			return &failure{http.StatusNotFound, "mail_sender", "No newsletter in the mailbox comes from " + a + "."}
		} else if err != nil {
			return err
		}
		followed = append(followed, a)
	}
	for _, a := range in.Dismiss {
		if err := s.Store.DismissSender(ctx, strings.ToLower(strings.TrimSpace(a)), s.Now()); err != nil &&
			!errors.Is(err, store.ErrNotFound) {
			return err
		}
	}
	if len(followed) == 0 {
		return nil
	}
	return s.mailPass(ctx, followed)
}

// checkMail reads the mailbox now.
func (s *Server) checkMail(ctx context.Context) error {
	if !s.limit.allow("mail", s.Now()) {
		return errSlowDown
	}
	if _, err := s.Store.Mailbox(ctx); errors.Is(err, store.ErrNotFound) {
		return errMailNone
	} else if err != nil {
		return err
	}
	return s.mailPass(ctx, nil)
}

func (s *Server) mailCheck(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.checkMail(r.Context()); err != nil {
		return err
	}
	return s.mailGet(w, r, v)
}

// --- The reader: a pass every few minutes. ---

func (s *Server) mailReader(ctx context.Context) {
	tick := time.NewTicker(mailEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobMail, func(ctx context.Context) error { return s.mailPass(ctx, nil) }); err != nil && ctx.Err() == nil {
			s.Log.Warn("reading the mailbox", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// mailPass reads what is new in the mailbox, when there is one, and the last 30 days of the senders in backfill. What went
// wrong with the mail server is noted on the mailbox and its sources, not returned: only the store's own errors are.
func (s *Server) mailPass(ctx context.Context, backfill []string) error {
	s.mailMu.Lock()
	defer s.mailMu.Unlock()
	m, err := s.Store.Mailbox(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	now := s.Now()
	validity, last, readErr := s.readMailbox(ctx, m, backfill, now)
	problem := ""
	if readErr != nil {
		var f *failure
		if errors.As(readErr, &f) || !isStoreErr(readErr) {
			problem = mailProblem(readErr).Message
		} else {
			return readErr
		}
	}
	if err := s.Store.MailboxRead(ctx, validity, last, now, problem); err != nil {
		return err
	}
	return s.Store.MailSourcesRead(ctx, now, problem)
}

// storeErr marks an error of the store, so that a pass returns it rather than noting it as the mail server's.
type storeErr struct{ error }

func (e storeErr) Unwrap() error { return e.error }

func isStoreErr(err error) bool {
	var e storeErr
	return errors.As(err, &e)
}

func (s *Server) readMailbox(ctx context.Context, m *store.Mailbox, backfill []string, now time.Time) (validity, last uint32, err error) {
	validity, last = m.Validity, m.LastUID
	c, err := s.openMailbox(ctx, *m)
	if err != nil {
		return validity, last, err
	}
	defer func() { _ = c.Close() }()
	f, err := c.Examine(m.Folder)
	if err != nil {
		return validity, last, errMailFolder
	}
	if f.Validity != m.Validity {
		last = 0 // the server renumbered the folder
	}
	validity = f.Validity
	since := now.Add(-store.SenderWindow)
	var uids []uint32
	if last == 0 {
		uids, err = c.Since(since, "")
	} else {
		uids, err = c.After(last)
	}
	if err != nil {
		return validity, last, err
	}
	if len(uids) > mailMost {
		uids = uids[len(uids)-mailMost:] // the newest; older ones are not news
	}
	senders, err := s.Store.Senders(ctx)
	if err != nil {
		return validity, last, storeErr{err}
	}
	sources := map[string]string{} // followed sender -> its source
	dismissed := map[string]bool{}
	for _, x := range senders {
		if x.Following {
			sources[x.Address] = x.SourceID
		}
		dismissed[x.Address] = x.Dismissed
	}
	type wanted struct {
		h      mail.Header
		source string
	}
	var take []wanted
	for start := 0; start < len(uids); start += mailBatch {
		hs, err := c.Headers(uids[start:min(start+mailBatch, len(uids))])
		if err != nil {
			return validity, last, err
		}
		for _, h := range hs {
			last = max(last, h.UID)
			// Written to the address made for newsletters, or to a mailbox that is only for them: followed by itself.
			mine := m.Mode == store.MailFolder || (m.Letters != "" && strings.Contains(h.To, m.Letters))
			if h.From == "" || (!mine && !h.List) {
				continue // a person, not a newsletter: nothing of it is kept
			}
			at := h.Date
			if at.IsZero() || at.After(now) {
				at = now
			}
			if err := s.Store.SeenLetter(ctx, h.From, h.Name, h.Subject, at, now); err != nil {
				return validity, last, storeErr{err}
			}
			if _, ok := sources[h.From]; !ok && mine && !dismissed[h.From] {
				src, err := s.Store.FollowSender(ctx, h.From, mailFolder, now)
				if err != nil {
					return validity, last, storeErr{err}
				}
				sources[h.From] = src.ID
			}
			if id, ok := sources[h.From]; ok {
				take = append(take, wanted{h, id})
			}
		}
	}
	for _, a := range backfill {
		id, ok := sources[a]
		if !ok {
			continue
		}
		older, err := c.Since(since, a)
		if err != nil {
			return validity, last, err
		}
		hs, err := c.Headers(older)
		if err != nil {
			return validity, last, err
		}
		for _, h := range hs {
			if h.From == a && !slices.ContainsFunc(take, func(x wanted) bool { return x.h.UID == h.UID }) {
				take = append(take, wanted{h, id})
			}
		}
	}
	for _, t := range take {
		if t.h.Size > mail.MaxBytes {
			continue
		}
		raw, err := c.Fetch(t.h.UID)
		if err != nil {
			return validity, last, err
		}
		l, err := mail.Parse(raw)
		if err != nil {
			continue
		}
		if err := s.keepLetter(ctx, t.source, l, now); err != nil {
			return validity, last, storeErr{err}
		}
	}
	return validity, last, nil
}

// keepLetter keeps a newsletter as an article of its sender's source. Its markup is cleaned like any fetched
// article's: it is data, shown only once safe, and its images come through this server.
func (s *Server) keepLetter(ctx context.Context, sourceID string, l *mail.Letter, now time.Time) error {
	base := &url.URL{Scheme: "https", Host: l.From[strings.LastIndex(l.From, "@")+1:]}
	safe, text := content.Clean(l.HTML, base, s.Signer)
	title := l.Subject
	if title == "" {
		title = content.Shorten(text, 80)
	}
	published := l.Date
	if published.IsZero() {
		published = now
	}
	added, err := s.Store.AddItems(ctx, sourceID, []store.NewItem{{GUID: l.MessageID, Title: title, Author: l.Name, Content: safe,
		Summary: content.Shorten(text, 280), Text: text, Published: published}}, now)
	if added > 0 && err == nil {
		s.Added()
	}
	return err
}
