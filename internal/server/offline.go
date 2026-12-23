package server

import "net/http"

// What the app copies to the device to read without a network (OpenSpec: shell, "Reading offline"). The server says
// what and in which order; the app takes each article by its own route, and again only when its version changes.
func (s *Server) offlineRoutes() {
	s.handle("GET /api/v1/offline", signedIn, s.offline)
}

func (s *Server) offline(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	o, err := s.Store.Offline(r.Context(), s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, o)
	return nil
}
