package server

import (
	"bytes"
	"cmp"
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
	"sync"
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
	s.handle("GET /api/v1/items/{id}/transcript", signedIn, s.transcriptState)
	s.handle("POST /api/v1/items/{id}/transcript", signedIn.demoDenied(), s.startTranscript)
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

// writeAgain is how long to wait before asking again for a piece that failed.
var writeAgain = []time.Duration{5 * time.Second, 30 * time.Second}

var (
	errSound        = &failure{http.StatusBadRequest, "sound_service", "Give the address (http or https) and the name of a speech-to-text model."}
	errNoWriter     = &failure{http.StatusConflict, "no_writer", "No speech-to-text model is set up. The owner chooses one in Settings › Listening."}
	errWriting      = &failure{http.StatusConflict, "writing", "Another episode is being written. One at a time."}
	errWritten      = &failure{http.StatusConflict, "written", "This episode has what is said in it already."}
	errSoundTooMuch = errors.New("the sound is too large")
)

// soundConfig is what the owner set up. Keys are in the AI's secrets file.
type soundConfig struct {
	Write sound.Service `json:"write"`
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
	c.Write.Key, err = s.Store.SoundKey(store.SoundWriteKey)
	return c, err
}

type serviceView struct {
	// Ready says that one is set up. Host is where the sound goes.
	Ready bool   `json:"ready"`
	Model string `json:"model,omitempty"`
	Host  string `json:"host,omitempty"`
	// URL and HasKey are for the app's settings: an agent is not told.
	URL    string `json:"url,omitempty"`
	HasKey bool   `json:"hasKey,omitempty"`
}

func serviceOf(c sound.Service, address bool) serviceView {
	if c.URL == "" {
		return serviceView{}
	}
	v := serviceView{Ready: true, Model: c.Model, Host: c.Host()}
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
	s.answer(w, http.StatusOK, map[string]serviceView{"write": serviceOf(c.Write, !v.token && !s.Demo)})
	return nil
}

// serviceInput is what the owner sends: no address removes the service. A key left out keeps the one saved for the same
// address; "" removes it.
type serviceInput struct {
	URL   string  `json:"url"`
	Model string  `json:"model"`
	Key   *string `json:"key"`
}

func (in *serviceInput) service(old sound.Service) (sound.Service, error) {
	if in == nil {
		return old, nil
	}
	c := sound.Service{URL: in.URL, Model: in.Model}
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
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := errors.Join(s.Store.SetSoundKey(store.SoundWriteKey, c.Write.Key), s.Store.SetSetting(r.Context(), soundSetting, raw)); err != nil {
		return err
	}
	return s.soundServices(w, r, v)
}

// trySoundService sends a second of silence to the model on screen, saved or not.
func (s *Server) trySoundService(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in soundInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, err := s.loadSound(r.Context())
	if err != nil {
		return err
	}
	c, err := in.Write.service(old.Write)
	if err != nil {
		return err
	}
	if c.URL == "" {
		return errSound
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	out := tried{Model: c.Model}
	silence := sound.Silence()
	if _, err := (&sound.Writer{Service: c, HTTP: s.SoundHTTP}).Write(ctx, "silence.wav", bytes.NewReader(silence), int64(len(silence))); err != nil {
		out.failed(err)
	} else {
		out.OK = true
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// writing is the one episode being written. Its pieces outlive a failure, so that going on does not pay for them twice.
type writing struct {
	mu    sync.Mutex
	start chan struct{}
	job   *writeJob
}

type writeJob struct {
	id       int64
	stop     context.CancelFunc // while it runs
	waiting  bool
	err      error
	service  sound.Service
	size     int64     // of the file the pieces are of
	pieces   []float64 // how long each written so far could be, and the next one
	next     float64
	lines    []transcript.Line
	done, of float64 // seconds
}

func (j *writeJob) active() bool { return j != nil && (j.waiting || j.stop != nil) }

type transcriptView struct {
	// State is none, writing, failed or written.
	State string `json:"state"`
	// Seconds is how long the episode is, 0 when nobody knows; Done how much of it is written.
	Seconds int `json:"seconds,omitempty"`
	Done    int `json:"done,omitempty"`
	// By is the model that writes, or wrote, it; Host is where the sound goes. Both empty when none is set up.
	By   string `json:"by,omitempty"`
	Host string `json:"host,omitempty"`
	// Problem and Why are as when a model is tried.
	Problem string `json:"problem,omitempty"`
	Why     string `json:"why,omitempty"`
}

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
func (s *Server) transcriptOf(ctx context.Context, id int64) (*transcriptView, error) {
	it, err := s.episode(ctx, id)
	if err != nil {
		return nil, err
	}
	v := &transcriptView{State: "none", Seconds: it.Seconds}
	if it.Page.Said {
		v.State, v.By = "written", it.Page.SaidBy
		return v, nil
	}
	c, err := s.loadSound(ctx)
	if err != nil {
		return nil, err
	}
	v.By, v.Host = c.Write.Model, c.Write.Host()
	s.writing.mu.Lock()
	defer s.writing.mu.Unlock()
	if j := s.writing.job; j != nil && j.id == id {
		j.tell(v)
	}
	return v, nil
}

// tell adds to v how the writing goes.
func (j *writeJob) tell(v *transcriptView) {
	v.Done = int(j.done)
	v.Seconds = cmp.Or(v.Seconds, int(j.of))
	switch {
	case j.active():
		v.State, v.By, v.Host = "writing", j.service.Model, j.service.Host()
		v.Problem, v.Why = "", ""
	case j.err != nil && !errors.Is(j.err, context.Canceled):
		var t tried
		t.failed(j.err)
		if errors.Is(j.err, errSoundTooMuch) {
			t.Why = "size"
		}
		v.State, v.Problem, v.Why = "failed", t.Problem, t.Why
	}
}

func (s *Server) transcriptState(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	v, err := s.transcriptOf(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// writeTranscript starts writing what is said in an episode; asking again while it is written changes nothing.
func (s *Server) writeTranscript(ctx context.Context, id int64) (*transcriptView, error) {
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
	return v, s.queueWriting(v, id, c.Write)
}

// queueWriting asks for an episode and adds to v that it is asked for: said here, before the writer may be done.
func (s *Server) queueWriting(v *transcriptView, id int64, by sound.Service) error {
	s.writing.mu.Lock()
	defer s.writing.mu.Unlock()
	j := s.writing.job
	switch {
	case j.active() && j.id == id:
		j.tell(v)
		return nil
	case j.active():
		return errWriting
	case !s.aiLimit.allow("ai", s.Now()):
		return errAILimit
	case j == nil || j.id != id || j.service.URL != by.URL || j.service.Model != by.Model:
		j = &writeJob{id: id}
	}
	j.service, j.waiting, j.err = by, true, nil
	s.writing.job = j
	j.tell(v)
	select {
	case s.writing.start <- struct{}{}:
	default:
	}
	return nil
}

func (s *Server) startTranscript(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	v, err := s.writeTranscript(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusAccepted, v)
	return nil
}

func (s *Server) stopWriting(id int64) {
	s.writing.mu.Lock()
	defer s.writing.mu.Unlock()
	if j := s.writing.job; j != nil && j.id == id {
		if j.stop != nil {
			j.stop()
			j.stop = nil
		}
		j.waiting = false // what is written stays, to go on from
	}
}

func (s *Server) stopTranscript(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	if _, err := s.episode(r.Context(), id); err != nil {
		return err
	}
	s.stopWriting(id)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// transcriber writes the episodes asked for, one at a time.
func (s *Server) transcriber(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.writing.start:
		}
		s.writing.mu.Lock()
		j := s.writing.job
		if j == nil || !j.waiting {
			s.writing.mu.Unlock()
			continue
		}
		run, stop := context.WithCancel(ctx)
		j.waiting, j.stop = false, stop
		by := j.service
		s.writing.mu.Unlock()
		err := s.writeEpisode(run, j, by)
		stop()
		if err != nil && run.Err() == nil {
			s.Log.Warn("writing what is said in an episode", "item", j.id, "error", err)
		}
		s.writing.mu.Lock()
		j.stop, j.err = nil, err
		if err == nil && s.writing.job == j {
			s.writing.job = nil
		}
		s.writing.mu.Unlock()
	}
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
	if size != j.size { // another file than last time: the pieces are not of this one
		j.size, j.pieces, j.lines = size, nil, nil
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
	if len(j.lines) == 0 {
		return transcript.ErrNone
	}
	notes, err := s.Store.FeedContent(ctx, it.ID)
	if err != nil {
		return err
	}
	whole := withNotes(notes, j.lines)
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
	for _, most := range j.pieces {
		if _, err := cut.Next(most); err != nil {
			return err
		}
	}
	if len(j.pieces) == 0 {
		j.next = pieceShort
	}
	for {
		p, err := cut.Next(j.next)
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
			of = (p.At + p.Length) * float64(j.size) / float64(read.n)
		}
		s.writing.mu.Lock()
		j.pieces = append(j.pieces, j.next)
		j.lines = append(j.lines, sound.Placed(lines, p.At, p.Length)...)
		j.done, j.of = p.At+p.Length, max(of, p.At+p.Length)
		s.writing.mu.Unlock()
		if len(lines) > 0 && lines[0].At >= 0 {
			j.next = pieceLong
		}
	}
}

// writeWhole sends a file that Read cannot cut. A text without times stays without: over a whole episode a guess would
// be minutes wrong.
func (s *Server) writeWhole(ctx context.Context, j *writeJob, by *sound.Writer, file io.ReadSeeker, name string) error {
	if j.size > wholeLimit {
		return errSoundTooMuch
	}
	lines, err := s.writePiece(ctx, by, name, file, j.size)
	if err != nil {
		return err
	}
	j.lines = lines
	return nil
}

func (s *Server) writePiece(ctx context.Context, by *sound.Writer, name string, file io.ReadSeeker, size int64) ([]transcript.Line, error) {
	for try := 0; ; try++ {
		start := time.Now()
		lines, err := by.Write(ctx, name, file, size)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		s.usedModel(ai.Use{Task: ai.TaskWrite, Model: by.Model, Took: time.Since(start), Err: err})
		if err == nil || sound.Refused(err) || try == len(writeAgain) {
			return lines, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(writeAgain[try]):
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}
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
