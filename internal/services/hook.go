package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// Hook sends each thing as JSON to an address of the person's: a flow of n8n, Zapier or Make, or a script.
type Hook struct {
	Out *outbound.Client
	URL string
	// Sign signs a message as Standard Webhooks do.
	Sign func(id string, at time.Time, body []byte) string
	Now  func() time.Time
}

// CheckHook refuses an address that is not one a hook can have.
func CheckHook(out *outbound.Client, address string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return "", ErrAddress
	}
	return u.String(), out.Check(u)
}

// Try sends a message that says it is a try.
func (h *Hook) Try(ctx context.Context) error {
	return h.send(ctx, "test", strconv.FormatInt(h.Now().UnixNano(), 36), map[string]string{"message": "OpenTodo Read"})
}

// Ready has nothing to ask.
func (h *Hook) Ready(context.Context) error { return nil }

// Put implements Service. The receiver knows a thing by its id; the message of the same content has the same id, so that a
// repeat after a lost answer can be dropped.
func (h *Hook) Put(ctx context.Context, t Thing, _ *Sent) (Sent, error) {
	if err := h.send(ctx, "kept.saved", fmt.Sprintf("%d_%s", t.ID, t.Sum()[:16]), t); err != nil {
		return Sent{}, err
	}
	return Sent{Ref: strconv.FormatInt(t.ID, 10), Marks: t.marks()}, nil
}

// Forgotten implements Service.
func (h *Hook) Forgotten(ctx context.Context, id int64) error {
	return h.send(ctx, "kept.removed", fmt.Sprintf("%d_removed", id), map[string]int64{"id": id})
}

func (h *Hook) send(ctx context.Context, kind, id string, data any) error {
	now := h.Now().UTC()
	body, err := json.Marshal(map[string]any{"type": kind, "timestamp": now.Format(time.RFC3339), "data": data})
	if err != nil {
		return err
	}
	id = "msg_" + id
	a, err := h.Out.Send(ctx, http.MethodPost, h.URL, http.Header{
		"Content-Type":      {"application/json"},
		"Webhook-Id":        {id},
		"Webhook-Timestamp": {strconv.FormatInt(now.Unix(), 10)},
		"Webhook-Signature": {h.Sign(id, now, body)},
	}, body, 64<<10)
	if err != nil {
		return err
	}
	switch s := a.Status; {
	case s >= 200 && s < 300:
		return nil
	case s == http.StatusTooManyRequests:
		return ErrBusy
	case s == http.StatusUnauthorized, s == http.StatusForbidden:
		return ErrToken
	case s == http.StatusNotFound, s == http.StatusGone:
		return ErrPlace
	case s == http.StatusBadRequest, s == http.StatusRequestEntityTooLarge, s == http.StatusUnprocessableEntity:
		return &Refused{fmt.Sprintf("answered %d", s)}
	default:
		return fmt.Errorf("answered %d", s)
	}
}
