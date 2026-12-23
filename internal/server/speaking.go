package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/sound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// An article said by a voice of a service the owner set up (OpenSpec: listening, "A better voice"). Only when asked and one
// article at a time; the sound is kept in the data folder, so it is made once.
func (s *Server) speakingRoutes() {
	s.handle("GET /api/v1/items/{id}/sound", signedIn, s.soundState(http.StatusOK, s.speechOf))
	s.handle("POST /api/v1/items/{id}/sound", signedIn.demoDenied(), s.soundState(http.StatusAccepted, s.makeSpeech))
	s.handle("DELETE /api/v1/items/{id}/sound", signedIn.demoDenied(), s.removeSpeech)
}

const (
	soundsFolder = "sounds"
	// speechMost is the longest text said, in characters: about three hours.
	speechMost = 150_000
	// charactersASecond is how fast a voice speaks, about, to say how long a text is before it is said.
	charactersASecond = 15.0
)

var (
	errNoSpeaker = &failure{http.StatusConflict, "no_speaker", "No voice is set up. The owner chooses one in Settings › Listening."}
	errSpeaking  = &failure{http.StatusConflict, "speaking", "The sound of another article is being made. One at a time."}
	errSpoken    = &failure{http.StatusConflict, "spoken", "This article has its sound already."}
	errNoText    = &failure{http.StatusConflict, "no_text", "This article has no text to say."}
	errIsEpisode = &failure{http.StatusConflict, "episode", "An episode has its own sound."}
	errTextLong  = &failure{http.StatusConflict, "too_long", fmt.Sprintf("This article is longer than %d characters.", speechMost)}
)

// saidSoFar is what is made of the sound of a text.
type saidSoFar struct {
	hash   string
	pieces [][]byte
	marks  []store.SoundMark
}

func hashOf(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:12])
}

// spokenText is the text of an article as it is said, and as its sound is known by.
func spokenText(it *store.Item) string { return content.Text(it.Content, content.MaxText) }

func (s *Server) soundFile(name string) string {
	return filepath.Join(s.Store.Dir(), soundsFolder, filepath.Base(name))
}

// spoken is the sound made of an article as its text is now; nil when there is none.
func (s *Server) spoken(ctx context.Context, it *store.Item) (*store.ItemSound, error) {
	if it.HasAudio() {
		return nil, nil
	}
	a, err := s.Store.Sound(ctx, it.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if a.TextHash != hashOf(spokenText(it)) {
		return nil, nil
	}
	// A backup has the database without the sounds.
	if _, err := os.Stat(s.soundFile(a.File)); err != nil {
		return nil, nil
	}
	return a, nil
}

// speechOf says whether an article has its sound, how the making goes, or what it would take.
func (s *Server) speechOf(ctx context.Context, id int64) (*soundWorkView, error) {
	it, err := s.Store.Item(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	if it.HasAudio() {
		return nil, errIsEpisode
	}
	a, err := s.spoken(ctx, it)
	if err != nil {
		return nil, err
	}
	if a != nil {
		return &soundWorkView{State: "made", By: a.Model, Voice: a.Voice, Seconds: int(a.Seconds + .5)}, nil
	}
	c, err := s.loadSound(ctx)
	if err != nil {
		return nil, err
	}
	n := utf8.RuneCountInString(spokenText(it))
	v := &soundWorkView{State: "none", By: c.Speak.Model, Voice: c.Speak.Voice, Host: c.Speak.Host(),
		Characters: n, Seconds: int(math.Ceil(float64(n) / charactersASecond))}
	s.speaking.tell(v, id, "making")
	return v, nil
}

// makeSpeech starts making the sound of an article; asked again meanwhile, nothing changes.
func (s *Server) makeSpeech(ctx context.Context, id int64) (*soundWorkView, error) {
	if s.Demo {
		return nil, errDemo
	}
	v, err := s.speechOf(ctx, id)
	if err != nil {
		return nil, err
	}
	c, err := s.loadSound(ctx)
	switch {
	case err != nil:
		return nil, err
	case v.State == "made":
		return nil, errSpoken
	case v.Characters == 0:
		return nil, errNoText
	case v.Characters > speechMost:
		return nil, errTextLong
	case c.Speak.URL == "":
		return nil, errNoSpeaker
	}
	return v, s.speaking.queue(v, id, "making", c.Speak, errSpeaking, s.soundAllowed)
}

// stopSpeech stops making the sound of an article or, when nothing is being made, removes the one there is.
func (s *Server) stopSpeech(ctx context.Context, id int64) error {
	if s.speaking.halt(id) {
		return nil
	}
	if _, err := s.Store.Item(ctx, id); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	s.soundFiles.Lock()
	defer s.soundFiles.Unlock()
	if err := s.Store.SetSound(ctx, id, nil, s.Now()); err != nil {
		return err
	}
	s.sweepSounds(ctx)
	return nil
}

func (s *Server) removeSpeech(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	if err := s.stopSpeech(r.Context(), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// speaker makes the sounds asked for, one at a time.
func (s *Server) speaker(ctx context.Context) {
	s.soundFiles.Lock()
	s.sweepSounds(ctx)
	s.soundFiles.Unlock()
	s.speaking.run(ctx, s.sayArticle, func(id int64, err error) {
		s.Log.Warn("making the sound of an article", "item", id, "error", err)
	})
}

// sayArticle has the text of an article said passage by passage, and keeps the sound with the second each paragraph starts at.
func (s *Server) sayArticle(ctx context.Context, j *soundJob[saidSoFar], service sound.Service) error {
	it, err := s.Store.Item(ctx, j.id)
	if err != nil {
		return err
	}
	text := spokenText(it)
	if hash := hashOf(text); hash != j.made.hash { // another text than last time
		s.speaking.mu.Lock()
		j.made, j.done = saidSoFar{hash: hash}, 0
		s.speaking.mu.Unlock()
	}
	passages := sound.Passages(text)
	if title := strings.TrimSpace(it.Title); title != "" && len(passages) > 0 && !strings.EqualFold(title, strings.SplitN(text, "\n", 2)[0]) {
		passages = append([]sound.Passage{{Text: title, Starts: []int{0}, Offsets: []int{0}}}, passages...)
	}
	by := &sound.Speaker{Service: service, HTTP: s.SoundHTTP}
	for _, p := range passages[len(j.made.pieces):] {
		var mp3 []byte
		if err := s.askSound(ctx, ai.TaskSpeak, service.Model, func() (err error) {
			mp3, err = by.Say(ctx, p.Text)
			return err
		}); err != nil {
			return err
		}
		length := sound.Length(mp3)
		s.speaking.mu.Lock()
		for i, start := range p.Starts {
			at := j.done + length*float64(p.Offsets[i])/float64(max(1, p.Size))
			if n := len(j.made.marks); n > 0 && j.made.marks[n-1].Place == start {
				continue // the title is said at the place of the first paragraph
			}
			j.made.marks = append(j.made.marks, store.SoundMark{Place: start, At: math.Round(at*10) / 10})
		}
		j.made.pieces, j.done = append(j.made.pieces, mp3), j.done+length
		s.speaking.mu.Unlock()
	}
	whole, err := sound.Join(j.made.pieces)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%d-%s.mp3", it.ID, hashOf(service.Model+"\n"+service.Voice+"\n"+text+fmt.Sprint(s.Now().UnixNano())))
	s.soundFiles.Lock()
	defer s.soundFiles.Unlock()
	if err := s.keepSound(name, whole); err != nil {
		return err
	}
	err = s.Store.SetSound(ctx, it.ID, &store.ItemSound{File: name, TextHash: j.made.hash, Model: service.Model, Voice: service.Voice,
		Seconds: j.done, Marks: j.made.marks}, s.Now())
	s.sweepSounds(ctx)
	return err
}

func (s *Server) keepSound(name string, mp3 []byte) error {
	if err := os.MkdirAll(filepath.Join(s.Store.Dir(), soundsFolder), 0o700); err != nil {
		return err
	}
	part := s.soundFile(name) + ".part"
	if err := os.WriteFile(part, mp3, 0o600); err != nil {
		_ = os.Remove(part)
		return err
	}
	return os.Rename(part, s.soundFile(name))
}

// sweepSounds removes the files of the sounds that no article has any more. The caller holds soundFiles, so that a file
// just written is not taken for one of these.
func (s *Server) sweepSounds(ctx context.Context) {
	files, err := os.ReadDir(filepath.Join(s.Store.Dir(), soundsFolder))
	if err != nil {
		return // no sound was ever made
	}
	kept, err := s.Store.SoundFiles(ctx)
	if err != nil {
		return
	}
	for _, f := range files {
		if !kept[f.Name()] {
			_ = os.Remove(s.soundFile(f.Name()))
		}
	}
}

// playSpoken answers with the sound made of an article, or a part of it.
func (s *Server) playSpoken(w http.ResponseWriter, r *http.Request, it *store.Item) error {
	a, err := s.spoken(r.Context(), it)
	if err != nil {
		return err
	}
	if a == nil {
		return errAudio
	}
	f, err := os.Open(s.soundFile(a.File))
	if err != nil {
		return errAudio
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Content-Type", "audio/mpeg")
	h.Set("Content-Disposition", "inline")
	h.Set("Cache-Control", "private, no-cache") // it may be made again with another voice
	h.Set("ETag", `"`+strings.TrimSuffix(a.File, ".mp3")+`"`)
	http.ServeContent(w, r, "", info.ModTime(), f)
	return nil
}
