package services

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// Folder keeps a Markdown file for each thing in a folder of a WebDAV server, such as Nextcloud.
type Folder struct {
	out            *outbound.Client
	base           string // ends with /
	name, password string
}

// NewFolder is the folder at address, reached with a name and a password.
func NewFolder(out *outbound.Client, address, name, password string) (*Folder, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || strings.Trim(u.Path, "/") == "" {
		return nil, ErrAddress
	}
	if err := out.Check(u); err != nil {
		return nil, err
	}
	u.RawQuery, u.Fragment = "", ""
	return &Folder{out: out, base: strings.TrimRight(u.String(), "/") + "/", name: name, password: password}, nil
}

// Address is the folder's, as it is used.
func (f *Folder) Address() string { return f.base }

// Open makes the folder unless it is there, and says whether files can go in it.
func (f *Folder) Open(ctx context.Context) error {
	err := f.Ready(ctx)
	if !errors.Is(err, ErrPlace) {
		return err
	}
	a, err := f.do(ctx, "MKCOL", f.base, nil, nil)
	if err != nil {
		return err
	}
	if a.Status == http.StatusConflict {
		return ErrPlace // the folder it would be in is not there
	}
	return f.status(a)
}

// Ready implements Service.
func (f *Folder) Ready(ctx context.Context) error {
	a, err := f.do(ctx, "PROPFIND", f.base, http.Header{"Depth": {"0"}, "Content-Type": {"application/xml"}},
		[]byte(`<?xml version="1.0"?><propfind xmlns="DAV:"><prop><resourcetype/></prop></propfind>`))
	switch {
	case err != nil:
		return err
	case a.Status == http.StatusNotFound:
		return ErrPlace
	case a.Status != http.StatusMultiStatus && a.Status < 400:
		return ErrAddress // a page, not a WebDAV server
	case a.Status == http.StatusMethodNotAllowed, a.Status == http.StatusNotImplemented:
		return ErrAddress
	}
	return f.status(a)
}

// Put implements Service.
func (f *Folder) Put(ctx context.Context, t Thing, was *Sent) (Sent, error) {
	text := File(t)
	if was == nil || was.Ref == "" {
		name := FileName(t)
		a, err := f.put(ctx, name, text, http.Header{"If-None-Match": {"*"}})
		if err != nil {
			return Sent{}, err
		}
		if a.Status != http.StatusPreconditionFailed {
			return Sent{Ref: name, Stamp: sum(text), Marks: t.marks()}, f.status(a)
		}
		// It is there: from a pass whose answer was lost, or from when this folder was connected before. Its name has the id,
		// so it is this thing's; unless it is what Read would write, it is the person's now.
		there, err := f.do(ctx, http.MethodGet, f.base+url.PathEscape(name), nil, nil)
		if err != nil {
			return Sent{}, err
		}
		if err := f.status(there); err != nil {
			return Sent{}, err
		}
		out := Sent{Ref: name, Marks: t.marks()}
		if string(there.Body) == text {
			out.Stamp = sum(text)
		}
		return out, nil
	}
	there, err := f.do(ctx, http.MethodGet, f.base+url.PathEscape(was.Ref), nil, nil)
	if err != nil {
		return *was, err
	}
	if there.Status == http.StatusNotFound || there.Status == http.StatusGone {
		return *was, ErrRemoved
	}
	if err := f.status(there); err != nil {
		return *was, err
	}
	next := Sent{Ref: was.Ref, Stamp: sum(text), Marks: t.marks()}
	if sum(string(there.Body)) != was.Stamp {
		next.Stamp = "" // the person's own from now on
		more := unsent(t, *was)
		if len(more) == 0 {
			return next, nil
		}
		text = strings.TrimRight(string(there.Body), "\n") + "\n\n" + highlights(more, func(s string) string { return s })
	}
	h := http.Header{}
	if there.ETag != "" && !strings.HasPrefix(there.ETag, "W/") {
		h.Set("If-Match", there.ETag)
	}
	a, err := f.put(ctx, was.Ref, text, h)
	if err != nil {
		return *was, err
	}
	if a.Status == http.StatusPreconditionFailed {
		return *was, ErrBusy // it changed just now: looked at again at the next pass
	}
	return next, f.status(a)
}

// Forgotten implements Service: the file stays.
func (f *Folder) Forgotten(context.Context, int64) error { return nil }

func (f *Folder) put(ctx context.Context, name, text string, h http.Header) (*outbound.Answer, error) {
	h.Set("Content-Type", "text/markdown; charset=utf-8")
	return f.do(ctx, http.MethodPut, f.base+url.PathEscape(name), h, []byte(text))
}

func (f *Folder) do(ctx context.Context, method, address string, h http.Header, body []byte) (*outbound.Answer, error) {
	if h == nil {
		h = http.Header{}
	}
	h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(f.name+":"+f.password)))
	h.Set("Accept-Encoding", "identity") // some servers change the ETag of a compressed answer
	return f.out.Send(ctx, method, address, h, body, 16<<20)
}

func (f *Folder) status(a *outbound.Answer) error {
	switch s := a.Status; {
	case s >= 200 && s < 300:
		return nil
	case s == http.StatusUnauthorized:
		return ErrToken
	case s == http.StatusForbidden:
		return ErrRights
	case s == http.StatusNotFound, s == http.StatusConflict:
		return ErrPlace
	case s == http.StatusTooManyRequests, s == http.StatusLocked:
		return ErrBusy
	case s == http.StatusBadRequest, s == http.StatusRequestEntityTooLarge, s == http.StatusUnprocessableEntity:
		return &Refused{fmt.Sprintf("answered %d", s)}
	case s >= 300 && s < 400:
		return ErrAddress
	default:
		return fmt.Errorf("answered %d", s)
	}
}
