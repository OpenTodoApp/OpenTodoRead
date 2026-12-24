package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"slices"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The names of the settings that hold the owner's face and their photo.
const (
	faceSetting    = "face"
	pictureSetting = "picture"
)

// The app crops a photo to a square of pictureSide and sends it as a JPEG; a larger body is not one of its own.
const (
	pictureSide = 256
	maxPicture  = 512 << 10
)

// face is how the owner is drawn: their initials, a cover drawn by the app, or their photo.
type face struct {
	Kind string `json:"kind"`
	Hue  string `json:"hue,omitempty"`
	// Version changes with the photo, so that a browser keeps one and asks again for another.
	Version string `json:"version,omitempty"`
}

const facePhoto = "photo"

var (
	faceKinds = []string{"initials", "sun", "arches", "tiles", "peaks", "moon"}
	faceHues  = []string{"red", "orange", "yellow", "lime", "green", "teal", "cyan", "blue", "indigo", "violet", "pink", "slate"}

	errFace    = &failure{http.StatusBadRequest, "face", "Choose one of the drawings and one of the colours."}
	errPicture = &failure{http.StatusBadRequest, "picture", "The photo must be a square JPEG of 256 by 256 pixels."}
	errOwnPass = &failure{http.StatusForbidden, "wrong_password", "That is not your password."}
)

func (s *Server) profileRoutes() {
	// The person changes who they are in the app: a token never does, and the demo's visitors have nobody to be.
	mine := signedIn.demoDenied().humansOnly()
	s.handle("PATCH /api/v1/me", mine, s.rename)
	s.handle("PUT /api/v1/me/email", mine, s.changeEmail)
	s.handle("PUT /api/v1/me/face", mine, s.setFace)
	s.handle("PUT /api/v1/me/picture", mine, s.setPicture)
	s.handle("GET /api/v1/me/picture", signedIn, s.picture)
}

// face reads the owner's face; nil when they never chose one.
func (s *Server) face(ctx context.Context) (*face, error) {
	kept, err := s.Store.Setting(ctx, faceSetting)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f face
	return &f, json.Unmarshal(kept, &f)
}

func (s *Server) keepFace(ctx context.Context, f face) error {
	kept, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, faceSetting, kept)
}

// answerMe answers with the person as they are after a change.
func (s *Server) answerMe(w http.ResponseWriter, r *http.Request) error {
	owner, err := s.Store.Owner(r.Context())
	if err != nil {
		return err
	}
	me, err := s.personOf(r.Context(), owner)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"me": me})
	return nil
}

func (s *Server) rename(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	name, ok := nameFits(in.Name)
	if !ok {
		return errName
	}
	if err := s.Store.SetName(r.Context(), name); err != nil {
		return err
	}
	return s.answerMe(w, r)
}

// changeEmail changes the address the owner signs in with. It asks for the password, so that a browser left open does
// not give the server away, and keeps every sign-in: whoever wrote the address wrong is still in, and can change it.
func (s *Server) changeEmail(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	email, ok := emailFits(in.Email)
	if !ok {
		return errEmail
	}
	if ok, err := s.Store.PasswordIs(r.Context(), in.Password); err != nil {
		return err
	} else if !ok {
		return errOwnPass
	}
	if err := s.Store.SetEmail(r.Context(), email); err != nil {
		return err
	}
	return s.answerMe(w, r)
}

// setFace chooses the initials or a cover, and forgets the photo.
func (s *Server) setFace(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Kind string `json:"kind"`
		Hue  string `json:"hue"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if !slices.Contains(faceKinds, in.Kind) || !slices.Contains(faceHues, in.Hue) {
		return errFace
	}
	if err := s.keepFace(r.Context(), face{Kind: in.Kind, Hue: in.Hue}); err != nil {
		return err
	}
	if err := s.Store.DeleteSetting(r.Context(), pictureSetting); err != nil {
		return err
	}
	return s.answerMe(w, r)
}

// setPicture keeps the owner's photo. It is drawn again, so nothing else that was in the file, such as where it was
// taken, is kept.
func (s *Server) setPicture(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	// The size is read before the pixels: a small file can say it is enormous.
	size, err := jpeg.DecodeConfig(bytes.NewReader(body))
	if err != nil || size.Width != pictureSide || size.Height != pictureSide {
		return errPicture
	}
	img, err := jpeg.Decode(bytes.NewReader(body))
	if err != nil {
		return errPicture
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 88}); err != nil {
		return err
	}
	sum := sha256.Sum256(out.Bytes())
	if err := s.Store.SetSetting(r.Context(), pictureSetting, out.Bytes()); err != nil {
		return err
	}
	if err := s.keepFace(r.Context(), face{Kind: facePhoto, Version: hex.EncodeToString(sum[:6])}); err != nil {
		return err
	}
	return s.answerMe(w, r)
}

func (s *Server) picture(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	body, err := s.Store.Setting(r.Context(), pictureSetting)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	return serveImage(w, "image/jpeg", body)
}
