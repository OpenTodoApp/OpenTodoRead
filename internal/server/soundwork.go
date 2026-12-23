package server

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/sound"
)

// soundWork is what a sound service does for one article at a time, in the background and only when asked, as it costs money
// or hours of a computer: writing what is said in an episode (writing.go), or saying an article (speaking.go). What a
// job made so far (K) outlives a failure, so that going on does not pay for it twice.
type soundWork[K any] struct {
	mu    sync.Mutex
	start chan struct{}
	job   *soundJob[K]
}

type soundJob[K any] struct {
	id       int64
	stop     context.CancelFunc // while it runs
	waiting  bool
	err      error
	service  sound.Service
	done, of float64 // seconds of sound
	made     K
}

func newSoundWork[K any]() soundWork[K] { return soundWork[K]{start: make(chan struct{}, 1)} }

func (j *soundJob[K]) active() bool { return j != nil && (j.waiting || j.stop != nil) }

// queue asks for an article and adds to v that it is asked for: said here, before the work may be done. Asked again while it
// is being done, nothing changes; another meanwhile is busy.
func (k *soundWork[K]) queue(v *soundWorkView, id int64, doing string, by sound.Service, busy error, allowed func() bool) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	j := k.job
	switch {
	case j.active() && j.id == id:
		j.tell(v, doing)
		return nil
	case j.active():
		return busy
	case !allowed():
		return errAILimit
	case j == nil || j.id != id || j.service.URL != by.URL || j.service.Model != by.Model || j.service.Voice != by.Voice:
		j = &soundJob[K]{id: id}
	}
	j.service, j.waiting, j.err = by, true, nil
	k.job = j
	j.tell(v, doing)
	select {
	case k.start <- struct{}{}:
	default:
	}
	return nil
}

// halt stops an article. What is made stays, to go on from. It says whether there was something to stop.
func (k *soundWork[K]) halt(id int64) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	j := k.job
	if j == nil || j.id != id || !j.active() {
		return false
	}
	if j.stop != nil {
		j.stop()
		j.stop = nil
	}
	j.waiting = false
	return true
}

// run does what is asked for until ctx ends.
func (k *soundWork[K]) run(ctx context.Context, do func(context.Context, *soundJob[K], sound.Service) error, failed func(id int64, err error)) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-k.start:
		}
		k.mu.Lock()
		j := k.job
		if j == nil || !j.waiting {
			k.mu.Unlock()
			continue
		}
		run, stop := context.WithCancel(ctx)
		j.waiting, j.stop = false, stop
		by := j.service
		k.mu.Unlock()
		err := do(run, j, by)
		stop()
		if err != nil && run.Err() == nil {
			failed(j.id, err)
		}
		k.mu.Lock()
		j.stop, j.err = nil, err
		if err == nil && k.job == j {
			k.job = nil
		}
		k.mu.Unlock()
	}
}

// soundWorkView is how the work on an article goes, or what it would take.
type soundWorkView struct {
	// State is none, writing or making, failed, and written or made.
	State string `json:"state"`
	// Seconds is how long the sound is, 0 when nobody knows; Done how much of it is written or made.
	Seconds int `json:"seconds,omitempty"`
	Done    int `json:"done,omitempty"`
	// Characters is how much text would be sent to be said.
	Characters int `json:"characters,omitempty"`
	// By is the model that does it, or did it, and Voice the voice; Host is where the sound or the text goes. All empty when
	// none is set up.
	By    string `json:"by,omitempty"`
	Voice string `json:"voice,omitempty"`
	Host  string `json:"host,omitempty"`
	// Problem and Why are as when a model is tried.
	Problem string `json:"problem,omitempty"`
	Why     string `json:"why,omitempty"`
}

// tell adds to v how the work on an article goes; doing is its name while it lasts.
func (k *soundWork[K]) tell(v *soundWorkView, id int64, doing string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if j := k.job; j != nil && j.id == id {
		j.tell(v, doing)
	}
}

func (j *soundJob[K]) tell(v *soundWorkView, doing string) {
	v.Done = int(j.done + .5)
	v.Seconds = cmp.Or(v.Seconds, int(j.of))
	switch {
	case j.active():
		v.State, v.By, v.Voice, v.Host = doing, j.service.Model, j.service.Voice, j.service.Host()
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

// soundAgain is how long to wait before asking a service again for a piece that failed.
var soundAgain = []time.Duration{5 * time.Second, 30 * time.Second}

// askSound asks a service for a piece, a few times when it may help, and counts what it is used for.
func (s *Server) askSound(ctx context.Context, task, model string, ask func() error) error {
	for try := 0; ; try++ {
		start := time.Now()
		err := ask()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.usedModel(ai.Use{Task: task, Model: model, Took: time.Since(start), Err: err})
		if err == nil || sound.Refused(err) || try == len(soundAgain) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(soundAgain[try]):
		}
	}
}

// soundState answers with how the work on the article of a request goes.
func (s *Server) soundState(status int, of func(context.Context, int64) (*soundWorkView, error)) func(http.ResponseWriter, *http.Request, *visitor) error {
	return func(w http.ResponseWriter, r *http.Request, _ *visitor) error {
		id, err := itemID(r)
		if err != nil {
			return err
		}
		v, err := of(r.Context(), id)
		if err != nil {
			return err
		}
		s.answer(w, status, v)
		return nil
	}
}
