package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// A model at home may need many minutes, and browsers and proxies close a request that says nothing for one or a few.
// So a request that prefers "respond-async" (RFC 7240) is answered soon either way: with the result, or with 202 while
// the work goes on; the same request sent again waits for the same work (OpenSpec: assistant, "An answer outlives its
// connection").
const (
	// patientMost is how many of these works there are at once, and patientKept how long a result nobody came for stays.
	patientMost = 20
	patientKept = 10 * time.Minute
	// answersIn is within how long such a request is answered: less than nginx (60 s) and Cloudflare (100 s) wait.
	answersIn = 40 * time.Second
)

type patientWorks struct {
	mu  sync.Mutex
	all map[[sha256.Size]byte]*patientWork
}

// patientWork is a request being answered apart from its connection. It is written by its goroutine alone, and read once
// done is closed.
type patientWork struct {
	done   chan struct{}
	header http.Header
	status int
	body   bytes.Buffer
}

func (p *patientWork) Header() http.Header { return p.header }

func (p *patientWork) WriteHeader(status int) {
	if p.status == 0 {
		p.status = status
	}
}

func (p *patientWork) Write(b []byte) (int, error) {
	p.WriteHeader(http.StatusOK)
	return p.body.Write(b)
}

// patiently lets a request to h be answered while its work goes on, when it prefers so.
func (s *Server) patiently(h handler) handler {
	return func(w http.ResponseWriter, r *http.Request, v *visitor) error {
		if !strings.Contains(strings.ToLower(r.Header.Get("Prefer")), "respond-async") {
			return h(w, r, v)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return err
		}
		// The parts are quoted, so that none can pass for another.
		key := sha256.Sum256(fmt.Appendf(nil, "%q %q %t %q", r.Method, r.URL.RequestURI(), v.token, body))
		p, err := s.patientWork(key, func(p *patientWork) {
			// Whoever closed the page finds the answer when they are back.
			r := r.Clone(context.WithoutCancel(r.Context()))
			r.Body = io.NopCloser(bytes.NewReader(body))
			if err := h(p, r, v); err != nil {
				s.fail(p, r, err)
			}
		})
		if err != nil {
			return err
		}
		soon := time.NewTimer(s.answersIn)
		defer soon.Stop()
		w.Header().Set("Preference-Applied", "respond-async")
		select {
		case <-p.done:
		case <-soon.C:
			s.answer(w, http.StatusAccepted, map[string]bool{"waiting": true})
			return nil
		case <-r.Context().Done():
			return r.Context().Err()
		}
		s.patient.forget(key, p) // sent again, it is a new request
		for name, values := range p.header {
			w.Header()[name] = values
		}
		w.WriteHeader(p.status)
		_, _ = w.Write(p.body.Bytes()) // #nosec G705 -- what the route itself wrote: JSON, sent as such
		return nil
	}
}

// patientWork is the work of this key: the one under way or not yet taken, or do, started now.
func (s *Server) patientWork(key [sha256.Size]byte, do func(*patientWork)) (*patientWork, error) {
	s.patient.mu.Lock()
	defer s.patient.mu.Unlock()
	if p := s.patient.all[key]; p != nil {
		return p, nil
	}
	if len(s.patient.all) >= patientMost {
		return nil, errAILimit
	}
	p := &patientWork{done: make(chan struct{}), header: http.Header{}}
	if s.patient.all == nil {
		s.patient.all = map[[sha256.Size]byte]*patientWork{}
	}
	s.patient.all[key] = p
	go func() {
		defer func() {
			if recover() != nil { // the value may hold data
				p.status, p.body = 0, bytes.Buffer{}
				s.fail(p, &http.Request{}, errors.New("panic"))
			}
			p.WriteHeader(http.StatusOK)
			close(p.done)
			time.AfterFunc(patientKept, func() { s.patient.forget(key, p) })
		}()
		do(p)
	}()
	return p, nil
}

func (l *patientWorks) forget(key [sha256.Size]byte, p *patientWork) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.all[key] == p {
		delete(l.all, key)
	}
}
