package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// How long to wait for the model (OpenSpec: assistant, "How long to wait for the model"). It is not in the AI's
// configuration: that one holds a key, which a token cannot change.
const aiWaitSetting = "ai_wait"

// aiWaits are the minutes to choose from; the first is Read's own. outbound.ForModel waits a little longer than the last.
var aiWaits = []int{3, 10, 30, 60}

var errAIWait = &failure{http.StatusBadRequest, "ai_wait", "Choose to wait 3, 10, 30 or 60 minutes."}

func errAISlow(minutes int) *failure {
	return &failure{http.StatusGatewayTimeout, "ai_slow", fmt.Sprintf("The AI did not answer in %d minutes. Settings › AI says how long to wait.", minutes)}
}

// modelWait is how long the person waits for the model.
func (s *Server) modelWait(ctx context.Context) time.Duration {
	n := aiWaits[0]
	raw, err := s.Store.Setting(ctx, aiWaitSetting)
	if err == nil {
		if chosen, err := strconv.Atoi(string(raw)); err == nil && slices.Contains(aiWaits, chosen) {
			n = chosen
		}
	} else if !errors.Is(err, store.ErrNotFound) && ctx.Err() == nil {
		s.Log.Warn("reading how long to wait for the AI", "error", err)
	}
	return time.Duration(n) * s.minute
}

func (s *Server) saveModelWait(ctx context.Context, minutes int) error {
	if !slices.Contains(aiWaits, minutes) {
		return errAIWait
	}
	return s.Store.SetSetting(ctx, aiWaitSetting, []byte(strconv.Itoa(minutes)))
}

// askModel is every request to the model: it waits as long as the person does, and fails with errAISlow after that.
func (s *Server) askModel(ctx context.Context, m *ai.Model, p ai.Prompt) (string, error) {
	return s.askWithin(ctx, m, p, s.modelWait(ctx))
}

func (s *Server) askWithin(ctx context.Context, m *ai.Model, p ai.Prompt, wait time.Duration) (string, error) {
	waiting, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	out, err := m.Complete(waiting, p)
	if err != nil && ctx.Err() == nil && errors.Is(waiting.Err(), context.DeadlineExceeded) {
		return "", errAISlow(int(wait / s.minute))
	}
	return out, err
}

type aiWaitView struct {
	Minutes int   `json:"minutes"`
	Choices []int `json:"choices"`
}

func (s *Server) viewModelWait(ctx context.Context) aiWaitView {
	return aiWaitView{int(s.modelWait(ctx) / s.minute), aiWaits}
}

func (s *Server) getModelWait(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	s.answer(w, http.StatusOK, s.viewModelWait(r.Context()))
	return nil
}

func (s *Server) putModelWait(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Minutes int `json:"minutes"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.saveModelWait(r.Context(), in.Minutes); err != nil {
		return err
	}
	return s.getModelWait(w, r, v)
}
