package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/sound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// What is said in an episode that publishes no transcript, written by a speech-to-text model the owner set up
// (OpenSpec: listening, "Writing what is said"). Only when asked and one episode at a time, as it costs money or hours
// of a computer; what it wrote is kept as the podcast's own transcript is, so it is written once.
func (s *Server) writingRoutes() {
	s.handle("GET /api/v1/sound", signedIn, s.soundServices)
	s.handle("PUT /api/v1/sound", signedIn.demoDenied().humansOnly(), s.setSoundServices)
	s.handle("POST /api/v1/sound/try", signedIn.demoDenied().humansOnly(), s.trySoundService)
	s.handle("GET /api/v1/items/{id}/transcript", signedIn, s.soundState(http.StatusOK, s.transcriptOf))
	s.handle("POST /api/v1/items/{id}/transcript", signedIn.demoDenied(), s.soundState(http.StatusAccepted, s.writeTranscript))
	s.handle("DELETE /api/v1/items/{id}/transcript", signedIn.demoDenied(), s.stopTranscript)
}

const (
	soundSetting = "sound"
	// episodeLimit is the largest sound file read; a file that is not MP3 goes whole to the model, up to wholeLimit.
	episodeLimit = 1 << 30
	wholeLimit   = 100 << 20
	downloadWait = time.Hour
	// A piece is as long as this, in seconds: the model that does not say when each thing is said gets short ones, so
	// that a time is never far from true. The first piece is short, to know which it is.
	pieceShort = 60
	pieceLong  = 240
)

var (
	errSound        = &failure{http.StatusBadRequest, "sound_service", "Give the address (http or https) and the name of the model."}
	errVoice        = &failure{http.StatusBadRequest, "voice", "Give the name of a voice of the model."}
	errNoWriter     = &failure{http.StatusConflict, "no_writer", "No speech-to-text model is set up. The owner chooses one in Settings › Listening."}
	errWriting      = &failure{http.StatusConflict, "writing", "Another episode is being written. One at a time."}
	errWritten      = &failure{http.StatusConflict, "written", "This episode has what is said in it already."}
	errSoundTooMuch = errors.New("the sound is too large")
)

// soundConfig is what the owner set up. Keys are in the AI's secrets file.
type soundConfig struct {
	Write sound.Service `json:"write"`
	Speak sound.Service `json:"speak"`
}

func (s *Server) loadSound(ctx context.Context) (c soundConfig, err error) {
	raw, err := s.Store.Setting(ctx, soundSetting)
	if errors.Is(err, store.ErrNotFound) {
		return c, nil
	} else if err != nil {
		return c, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, err
	}
	if c.Write.Key, err = s.Store.SoundKey(store.SoundWriteKey); err != nil {
		return c, err
	}
	c.Speak.Key, err = s.Store.SoundKey(store.SoundSpeakKey)
	return c, err
}

type serviceView struct {
	// Ready says that one is set up. Host is where the sound or the text goes.
	Ready bool   `json:"ready"`
	Model string `json:"model,omitempty"`
	Voice string `json:"voice,omitempty"`
	Host  string `json:"host,omitempty"`
	// URL and HasKey are for the app's settings: an agent is not told.
	URL    string `json:"url,omitempty"`
	HasKey bool   `json:"hasKey,omitempty"`
}

func serviceOf(c sound.Service, address bool) serviceView {
	if c.URL == "" {
		return serviceView{}
	}
	v := serviceView{Ready: true, Model: c.Model, Voice: c.Voice, Host: c.Host()}
	if address {
		v.URL, v.HasKey = c.URL, c.Key != ""
	}
	return v
}

func (s *Server) soundServices(w http.ResponseWriter, r *http.Request, v *visitor) error {
	c, err := s.loadSound(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]serviceView{"write": serviceOf(c.Write, !v.token && !s.Demo), "speak": serviceOf(c.Speak, !v.token && !s.Demo)})
	return nil
}

// serviceInput is what the owner sends: no address removes the service. A key left out keeps the one saved for the same
// address; "" removes it.
type serviceInput struct {
	URL   string  `json:"url"`
	Model string  `json:"model"`
	Voice string  `json:"voice"`
	Key   *string `json:"key"`
}

func (in *serviceInput) service(old sound.Service) (sound.Service, error) {
	if in == nil {
		return old, nil
	}
	c := sound.Service{URL: in.URL, Model: in.Model, Voice: in.Voice}
	if strings.TrimSpace(c.URL) == "" && strings.TrimSpace(c.Model) == "" {
		return sound.Service{}, nil
	}
	if c.Check() != nil {
		return c, errSound
	}
	switch {
	case in.Key != nil:
		c.Key = strings.TrimSpace(*in.Key)
	case old.URL == c.URL:
		c.Key = old.Key
	}
	return c, nil
}

type soundInput struct {
	Write *serviceInput `json:"write"`
	Speak *serviceInput `json:"speak"`
}

func (s *Server) setSoundServices(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in soundInput
	if err := read(r, &in); err != nil {
		return err
	}
	c, err := s.loadSound(r.Context())
	if err != nil {
		return err
	}
	if c.Write, err = in.Write.service(c.Write); err != nil {
		return err
	}
	if c.Speak, err = in.Speak.service(c.Speak); err != nil {
		return err
	}
	if c.Speak.URL != "" && c.Speak.Voice == "" {
		return errVoice
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := errors.Join(s.Store.SetSoundKey(store.SoundWriteKey, c.Write.Key), s.Store.SetSoundKey(store.SoundSpeakKey, c.Speak.Key), s.Store.SetSetting(r.Context(), soundSetting, raw)); err != nil {
		return err
	}
	return s.soundServices(w, r, v)
}

// trySoundService sends a second of silence, or a word to say, to the service on screen, saved or not.
func (s *Server) trySoundService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in soundInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, err := s.loadSound(r.Context())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	var c sound.Service
	var try func() error
	if in.Speak != nil {
		if c, err = in.Speak.service(old.Speak); err == nil && c.Voice == "" {
			err = errVoice
		}
		try = func() error {
			_, err := (&sound.Speaker{Service: c, HTTP: s.SoundHTTP}).Say(ctx, "Read.")
			return err
		}
	} else {
		c, err = in.Write.service(old.Write)
		try = func() error {
			silence := sound.Silence()
			_, err := (&sound.Writer{Service: c, HTTP: s.SoundHTTP}).Write(ctx, "silence.wav", bytes.NewReader(silence), int64(len(silence)))
			return err
		}
	}
	if err != nil {
		return err
	}
	if c.URL == "" {
		return errSound
	}
	out := tried{Model: c.Model}
	if err := try(); err != nil {
		out.failed(err)
	} else {
		out.OK = true
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// writtenSoFar is what is written of an episode.
type writtenSoFar struct {
	size   int64     // of the file the pieces are of
	pieces []float64 // how long each written so far could be, and the next one
	next   float64
	lines  []transcript.Line
}

type writeJob = soundJob[writtenSoFar]

func (s *Server) episode(ctx context.Context, id int64) (*store.Item, error) {
	it, err := s.Store.Item(ctx, id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, errNotFound
	case err != nil:
		return nil, err
	case !it.HasAudio():
		return nil, errAudio
	}
	return it, nil
}

// transcriptOf says how the writing of an episode goes, or what it would take.
func (s *Server) transcriptOf(ctx context.Context, id int64) (*soundWorkView, error) {
	it, err := s.episode(ctx, id)
	if err != nil {
		return nil, err
	}
	v := &soundWorkView{State: "none", Seconds: it.Seconds}
	if it.Page.Said {
		v.State, v.By = "written", it.Page.SaidBy
		return v, nil
	}
	c, err := s.loadSound(ctx)
	if err != nil {
		return nil, err
	}
	v.By, v.Host = c.Write.Model, c.Write.Host()
	s.writing.tell(v, id, "writing")
	return v, nil
}

// writeTranscript starts writing what is said in an episode; asking again while it is written changes nothing.
func (s *Server) writeTranscript(ctx context.Context, id int64) (*soundWorkView, error) {
	if s.Demo {
		return nil, errDemo
	}
	v, err := s.transcriptOf(ctx, id)
	if err != nil {
		return nil, err
	}
	if v.State == "written" {
		return nil, errWritten
	}
	c, err := s.loadSound(ctx)
	if err != nil {
		return nil, err
	}
	if c.Write.URL == "" {
		return nil, errNoWriter
	}
	return v, s.writing.queue(v, id, "writing", c.Write, errWriting, s.soundAllowed)
}

func (s *Server) soundAllowed() bool { return s.aiLimit.allow("ai", s.Now()) }

func (s *Server) stopTranscript(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	if _, err := s.episode(r.Context(), id); err != nil {
		return err
	}
	s.writing.halt(id)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// transcriber writes the episodes asked for, one at a time.
func (s *Server) transcriber(ctx context.Context) {
	s.writing.run(ctx, s.writeEpisode, func(id int64, err error) {
		s.Log.Warn("writing what is said in an episode", "item", id, "error", err)
	})
}

// writeEpisode fetches the sound of an episode, has it written piece by piece, and keeps the words with their times.
func (s *Server) writeEpisode(ctx context.Context, j *writeJob, service sound.Service) error {
	it, err := s.Store.Item(ctx, j.id)
	if err != nil {
		return err
	}
	file, name, err := s.episodeFile(ctx, it)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if size != j.made.size { // another file than last time: the pieces are not of this one
		j.made = writtenSoFar{size: size}
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	by := &sound.Writer{Service: service, HTTP: s.SoundHTTP}
	if strings.HasSuffix(name, ".mp3") {
		err = s.writePieces(ctx, j, by, file, it.Seconds)
	} else {
		err = s.writeWhole(ctx, j, by, file, name)
	}
	if err != nil {
		return err
	}
	if len(j.made.lines) == 0 {
		return transcript.ErrNone
	}
	notes, err := s.Store.FeedContent(ctx, it.ID)
	if err != nil {
		return err
	}
	whole := withNotes(notes, j.made.lines)
	if err := s.Store.SetPage(ctx, it.ID, whole, content.Text(whole, content.MaxText), true, service.Model, s.Now()); err != nil {
		return err
	}
	s.wakeVectors()
	return nil
}

func (s *Server) writePieces(ctx context.Context, j *writeJob, by *sound.Writer, file io.Reader, seconds int) error {
	read := &counted{r: file}
	cut := sound.NewCutter(read)
	// What an earlier try wrote is passed over.
	for _, most := range j.made.pieces {
		if _, err := cut.Next(most); err != nil {
			return err
		}
	}
	if len(j.made.pieces) == 0 {
		j.made.next = pieceShort
	}
	for {
		p, err := cut.Next(j.made.next)
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		lines, err := s.writePiece(ctx, by, "episode.mp3", bytes.NewReader(p.Data), int64(len(p.Data)))
		if err != nil {
			return err
		}
		of := float64(seconds)
		if of == 0 && read.n > 0 {
			of = (p.At + p.Length) * float64(j.made.size) / float64(read.n)
		}
		s.writing.mu.Lock()
		j.made.pieces = append(j.made.pieces, j.made.next)
		j.made.lines = append(j.made.lines, sound.Placed(lines, p.At, p.Length)...)
		j.done, j.of = p.At+p.Length, max(of, p.At+p.Length)
		s.writing.mu.Unlock()
		if len(lines) > 0 && lines[0].At >= 0 {
			j.made.next = pieceLong
		}
	}
}

// writeWhole sends a file that Read cannot cut. A text without times stays without: over a whole episode a guess would
// be minutes wrong.
func (s *Server) writeWhole(ctx context.Context, j *writeJob, by *sound.Writer, file io.ReadSeeker, name string) error {
	if j.made.size > wholeLimit {
		return errSoundTooMuch
	}
	lines, err := s.writePiece(ctx, by, name, file, j.made.size)
	if err != nil {
		return err
	}
	j.made.lines = lines
	return nil
}

func (s *Server) writePiece(ctx context.Context, by *sound.Writer, name string, file io.ReadSeeker, size int64) (lines []transcript.Line, err error) {
	err = s.askSound(ctx, ai.TaskWrite, by.Model, func() (err error) {
		if _, err = file.Seek(0, io.SeekStart); err == nil {
			lines, err = by.Write(ctx, name, file, size)
		}
		return err
	})
	return lines, err
}

type counted struct {
	r io.Reader
	n int64
}

func (c *counted) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// episodeFile fetches the sound of an episode, as its player would, into a file that is gone once closed. Its name says what
// it is: what is MP3 can be cut.
func (s *Server) episodeFile(ctx context.Context, it *store.Item) (f *os.File, name string, err error) {
	login, err := s.Store.SourceLogin(it.SourceID)
	if err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, downloadWait)
	defer cancel()
	a, err := s.Client.Open(ctx, outbound.Request{URL: it.EnclosureURL, Login: login, Accept: "audio/*,*/*;q=0.5", Proxy: it.Page.Proxy})
	if err != nil {
		return nil, "", errors.Join(errAudio, err)
	}
	defer func() { _ = a.Body.Close() }()
	kind := soundType(a.Header.Get("Content-Type"), it.EnclosureType)
	if a.StatusCode != http.StatusOK || kind == "" {
		return nil, "", errAudio
	}
	if f, err = os.CreateTemp(s.Store.Dir(), ".episode-"); err != nil {
		return nil, "", err
	}
	_ = os.Remove(f.Name()) // gone from the folder at once, and from the disk when closed, even after a crash
	n, err := io.Copy(f, io.LimitReader(a.Body, episodeLimit+1))
	if err == nil && n > episodeLimit {
		err = errSoundTooMuch
	}
	start := make([]byte, 3)
	if err == nil {
		_, err = f.ReadAt(start, 0)
	}
	if err != nil {
		_ = f.Close()
		return nil, "", err
	}
	if string(start) == "ID3" || start[0] == 0xff && start[1]&0xe6 == 0xe2 {
		return f, "episode.mp3", nil
	}
	return f, "episode" + soundExt(kind, it.EnclosureURL), nil
}

// soundExt is the ending services know a file that is not MP3 by.
func soundExt(kind, address string) string {
	switch kind {
	case "audio/mp4", "audio/x-m4a", "audio/m4a", "audio/aac", "video/mp4":
		return ".m4a"
	case "audio/ogg", "audio/opus", "application/ogg", "video/ogg":
		return ".ogg"
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav"
	case "audio/flac", "audio/x-flac":
		return ".flac"
	case "audio/webm":
		return ".webm"
	}
	if u, err := url.Parse(address); err == nil {
		if ext := strings.ToLower(path.Ext(u.Path)); len(ext) > 1 && len(ext) <= 5 && ext != ".mp3" && mime.TypeByExtension(ext) != "" {
			return ext
		}
	}
	return ".m4a"
}

// withNotes is what an episode with its words shows: the notes of its feed, then what is said.
func withNotes(notes string, lines []transcript.Line) string {
	said := transcript.HTML(transcript.Paragraphs(lines))
	if notes == "" {
		return said
	}
	return notes + "\n<hr>\n" + said
}
