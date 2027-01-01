package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Shaping the collections (OpenSpec change shape-collections): making, naming, nesting, joining, ordering, colouring
// and removing them, on the API, MCP and the CLI. What moves many articles can be taken back as any change of many.
func (s *Server) shapeRoutes() {
	s.handle("POST /api/v1/labels", signedIn, s.makeLabel)
	s.handle("PUT /api/v1/labels", signedIn, s.orderLabels)
	s.handle("PATCH /api/v1/labels/{label}", signedIn, s.changeLabel)
	s.handle("DELETE /api/v1/labels/{label}", signedIn, s.removeLabel)
}

var (
	errLabelName  = &failure{http.StatusBadRequest, "label", "A collection has a name of up to 200 characters and 4 levels, such as Technology/Databases, and cannot go inside itself. Its colour is one of " + strings.Join(store.Hues, ", ") + "."}
	errLabelThere = &failure{http.StatusConflict, "there", "There is a collection with that name already. With merge they become one."}
)

func labelErr(err error) error {
	switch {
	case errors.Is(err, store.ErrLabel):
		return errLabelName
	case errors.Is(err, store.ErrLabelThere):
		return errLabelThere
	case errors.Is(err, store.ErrNotFound):
		return errNoCollection
	}
	return err
}

// labelChange is one change to a collection: another whole name, another colour, or both.
type labelChange struct {
	To    *string `json:"to"`
	Merge bool    `json:"merge"`
	// Hue is a colour; empty for the one of its name.
	Hue *string `json:"hue"`
}

// labelChanged is what a change did: what the collection is called now, how many things went with it, and the name that
// takes it back.
type labelChanged struct {
	Label   string `json:"label"`
	Changed int    `json:"changed"`
	Undo    string `json:"undo,omitempty"`
}

func (s *Server) shaped(done *store.Shaped) labelChanged {
	s.wakeLinker()
	return labelChanged{Label: done.Label, Changed: done.Changed, Undo: s.canUndo(func(ctx context.Context) error { return s.Store.Reshape(ctx, done) })}
}

func (s *Server) reshape(ctx context.Context, label string, c labelChange) (out labelChanged, err error) {
	if c.To == nil && c.Hue == nil {
		return out, errLabelName
	}
	out.Label = label
	if c.Hue != nil {
		if err := s.Store.ColorLabel(ctx, label, *c.Hue, s.Now()); err != nil {
			return out, labelErr(err)
		}
	}
	if c.To != nil && *c.To != label {
		done, err := s.Store.RenameLabel(ctx, label, *c.To, c.Merge, s.Now())
		if err != nil {
			return out, labelErr(err)
		}
		if done.Label != label {
			out = s.shaped(done)
		}
	}
	return out, nil
}

func (s *Server) makeLabel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Label string `json:"label"`
		Hue   string `json:"hue"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	label, err := s.newCollection(r.Context(), in.Label, in.Hue)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]string{"label": label})
	return nil
}

func (s *Server) newCollection(ctx context.Context, name, hue string) (string, error) {
	label, err := s.Store.MakeLabel(ctx, name, s.Now())
	if err == nil && hue != "" {
		err = s.Store.ColorLabel(ctx, label, hue, s.Now())
	}
	return label, labelErr(err)
}

func (s *Server) changeLabel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in labelChange
	if err := read(r, &in); err != nil {
		return err
	}
	// Whoever asked may go on to something else: what was begun is done, and can be taken back.
	out, err := s.reshape(context.WithoutCancel(r.Context()), r.PathValue("label"), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

func (s *Server) removeCollection(ctx context.Context, label string) (labelChanged, error) {
	done, err := s.Store.RemoveLabel(ctx, label, s.Now())
	if err != nil {
		return labelChanged{}, labelErr(err)
	}
	return s.shaped(done), nil
}

func (s *Server) removeLabel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	out, err := s.removeCollection(context.WithoutCancel(r.Context()), r.PathValue("label"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

func (s *Server) orderLabels(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Labels []string `json:"labels"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.OrderLabels(r.Context(), in.Labels, s.Now()); err != nil {
		return labelErr(err)
	}
	return s.labels(w, r, v)
}

// shapeTool is the tool change_collection.
func (s *Server) shapeTool(ctx context.Context, decode func(any) error) (any, error) {
	var in struct {
		Do    string
		Label string
		To    *string
		Merge bool
		Hue   *string
		Order []string
		Undo  string
	}
	if err := decode(&in); err != nil {
		return nil, err
	}
	switch in.Do {
	case "make":
		hue := ""
		if in.Hue != nil {
			hue = *in.Hue
		}
		label, err := s.newCollection(ctx, in.Label, hue)
		return map[string]string{"label": label}, err
	case "change":
		return s.reshape(ctx, in.Label, labelChange{in.To, in.Merge, in.Hue})
	case "remove":
		return s.removeCollection(ctx, in.Label)
	case "order":
		return map[string]any{"ordered": len(in.Order)}, labelErr(s.Store.OrderLabels(ctx, in.Order, s.Now()))
	case "undo":
		return map[string]any{"undone": true}, s.takeBack(ctx, in.Undo)
	}
	return nil, &failure{http.StatusBadRequest, "do", "do is make, change, remove, order or undo."}
}
