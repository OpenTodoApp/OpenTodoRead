package server

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"sync"
)

// The OpenAPI 3.1 description of the REST API (OpenSpec change openapi), as OpenTodo has: recorded from what the
// server's own tests send and receive, never written by hand, so it cannot drift from the code.
// UPDATE_OPENAPI=1 go test ./internal/server writes docs/openapi.json and the compressed copy the server embeds; a
// plain test run fails when either is out of date, or when a route is in neither the tests nor the summaries.

//go:embed openapi.json.gz
var openAPIEmbedded []byte

// openAPIDevVersion is info.version in the files, replaced when served.
const openAPIDevVersion = "0.0.0-dev"

// openAPIAnonymous is info.version without a session or token: the version of the API (/api/v1), not of the server.
const openAPIAnonymous = "1"

// openAPIServed is the description with one version, compressed, and its ETag; built once.
type openAPIServed struct {
	once sync.Once
	gz   []byte
	etag string
	err  error
}

func (o *openAPIServed) build(version string) {
	o.once.Do(func() {
		zr, err := gzip.NewReader(bytes.NewReader(openAPIEmbedded))
		if err != nil {
			o.err = err
			return
		}
		raw, err := io.ReadAll(io.LimitReader(zr, 16<<20))
		if err != nil {
			o.err = err
			return
		}
		if version == "" {
			version = "dev"
		}
		raw = bytes.Replace(raw, []byte(`"version": "`+openAPIDevVersion+`"`), []byte(`"version": "`+strings.ReplaceAll(version, `"`, "")+`"`), 1)
		var buf bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		_, _ = zw.Write(raw)
		_ = zw.Close()
		o.gz = buf.Bytes()
		sum := sha256.Sum256(o.gz)
		o.etag = `"` + hex.EncodeToString(sum[:8]) + `"`
	})
}

// openAPI answers the description: gzip when the client takes it, 304 for a matching ETag, cacheable for an hour, and
// readable from any site (it describes routes, not anyone's data). The server's version is only told to someone
// signed in, as /api/v1/status does.
func (s *Server) openAPI(w http.ResponseWriter, r *http.Request, v *visitor) error {
	served, version, cache := &s.openAPIAnonymous, openAPIAnonymous, "public, max-age=3600"
	if v != nil {
		served, version, cache = &s.openAPISigned, s.Version, "private, max-age=3600"
	}
	served.build(version)
	if served.err != nil {
		return served.err
	}
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Cache-Control", cache)
	h.Set("ETag", served.etag)
	h.Set("Vary", "Accept-Encoding, Authorization, Cookie")
	h.Set("Access-Control-Allow-Origin", "*")
	if r.Header.Get("If-None-Match") == served.etag {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		_, _ = w.Write(served.gz)
		return nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(served.gz))
	if err != nil {
		return err
	}
	_, _ = io.CopyN(w, zr, 16<<20) // our own file, bounded all the same
	return nil
}
