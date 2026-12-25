package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

var (
	errAudio    = &failure{http.StatusNotFound, "no_audio", "There is no sound to play here."}
	errPosition = &failure{http.StatusBadRequest, "position", "A position is a number of seconds from the start, in an episode that has sound."}
)

const audioRoute = "GET /api/v1/items/{id}/audio"

// audio plays the sound made of an article (speaking.go), or passes on that of an episode, so that its host does not learn who listens (OpenSpec: listening). It takes
// an article, never an address; what comes back is passed on only when it is sound, and nothing is kept.
func (s *Server) audio(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	it, err := s.Store.Item(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	if !it.HasAudio() {
		return s.playSpoken(w, r, it)
	}
	login, err := s.Store.SourceLogin(it.SourceID)
	if err != nil {
		return err
	}
	ask := outbound.Request{URL: it.EnclosureURL, Login: login, Accept: "audio/*,*/*;q=0.5", Proxy: it.Page.Proxy}
	whole := func(ctx context.Context) (*http.Response, error) { return s.Client.Open(ctx, ask) }
	ranged := ask
	ranged.Range, ranged.IfRange = r.Header.Get("Range"), r.Header.Get("If-Range")
	a, err := s.Client.Open(r.Context(), ranged)
	if r.Context().Err() != nil {
		return r.Context().Err() // the player went elsewhere in the episode, or away
	}
	if err != nil {
		s.Log.Info("an episode does not play", "item", id, "error", err)
		return errAudio
	}
	defer func() { _ = a.Body.Close() }()
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	// no-transform: a proxy that compressed it would take away its size and its parts.
	h.Set("Cache-Control", "private, max-age=86400, no-transform")
	switch a.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
	case http.StatusRequestedRangeNotSatisfiable:
		h.Set("Content-Range", a.Header.Get("Content-Range"))
		w.WriteHeader(a.StatusCode)
		return nil
	default:
		s.Log.Info("an episode does not play", "item", id, "status", a.StatusCode)
		return errAudio
	}
	kind := soundType(a.Header.Get("Content-Type"), it.EnclosureType)
	if kind == "" {
		return errAudio
	}
	size := a.ContentLength
	if size < 0 && wantsPart(r, a) {
		size = s.soundSize(r.Context(), it.EnclosureURL, whole)
	}
	status, body := a.StatusCode, io.Reader(a.Body)
	var given *soundPart
	if size > 0 && wantsPart(r, a) {
		if p, ok := partOf(ranged.Range, size); ok {
			if p.first >= size {
				h.Set("Content-Range", fmt.Sprintf("bytes */%d", size))
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return nil
			}
			if _, err := io.CopyN(io.Discard, a.Body, p.first); err != nil {
				if r.Context().Err() != nil {
					return r.Context().Err()
				}
				s.Log.Info("an episode does not play", "item", id, "error", err)
				return errAudio
			}
			given, status, body = &p, http.StatusPartialContent, io.LimitReader(a.Body, p.last-p.first+1)
		}
	}
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", "inline")
	for _, name := range []string{"Accept-Ranges", "Content-Length", "Content-Range", "ETag", "Last-Modified"} {
		if v := a.Header.Get(name); v != "" {
			h.Set(name, v)
		}
	}
	if a.StatusCode == http.StatusOK && size > 0 {
		h.Set("Accept-Ranges", "bytes") // from here, whatever the host says
	}
	if given != nil {
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", given.first, given.last, given.size))
		h.Set("Content-Length", strconv.FormatInt(given.last-given.first+1, 10))
	}
	w.WriteHeader(status)
	if _, err := io.Copy(w, body); err != nil {
		panic(http.ErrAbortHandler) // cut short: the player must not take it for the end
	}
	return nil
}

// soundType is the media type to play an answer as: its own when it is sound (or the video container that sound comes
// in too), the feed's when the answer says only that it is a file, and "" when it is something else.
func soundType(answered, feed string) string {
	t, _, _ := mime.ParseMediaType(answered)
	switch {
	case t == "audio/mp3", t == "audio/x-mp3", t == "audio/x-mpeg", t == "audio/mpeg3", t == "audio/x-mpeg-3":
		return "audio/mpeg" // its one name, which players and proxies know
	case strings.HasPrefix(t, "audio/"), t == "video/mp4", t == "video/mpeg", t == "video/ogg", t == "application/ogg":
		return t
	case t == "", t == "application/octet-stream", t == "binary/octet-stream", t == "application/force-download":
		if f, _, _ := mime.ParseMediaType(feed); strings.HasPrefix(f, "audio/") {
			return f
		}
		return "audio/mpeg"
	}
	return ""
}

// episodeMost is the longest episode, in seconds: a week.
const episodeMost = 7 * 24 * 3600

// setHeard keeps where the person stopped in an episode; it answers whether that is its end.
func (s *Server) setHeard(ctx context.Context, id int64, at, seconds float64, finished bool) (bool, error) {
	for _, n := range []float64{at, seconds} {
		if n < 0 || n > episodeMost {
			return false, errPosition
		}
	}
	done, err := s.Store.SetHeard(ctx, id, int(at), int(math.Round(seconds)), finished, s.Now())
	switch {
	case errors.Is(err, store.ErrNotFound):
		return false, errNotFound
	case errors.Is(err, store.ErrNoAudio):
		return false, errPosition
	}
	return done, err
}

// sayHeard adds to an article told to an agent that it is an episode, how long, and where the person stopped.
func sayHeard(a map[string]any, it *store.Item) {
	if !it.HasAudio() {
		return
	}
	a["audio"] = it.EnclosureURL
	if it.Seconds > 0 {
		a["duration"] = it.Seconds
	}
	if it.Heard > 0 {
		a["position"] = it.Heard
	}
}
