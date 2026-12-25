package outbound

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

// ErrCompression says that an answer's compression is broken, and what came instead.
var ErrCompression = errors.New("the server sent broken compression")

// unzipped is raw as the site wrote it: at most limit+1 bytes, so that the caller sees when it is longer. Get does this
// itself because Go's transport refuses a whole answer for bytes after its end, which some caches add.
func unzipped(resp *http.Response, raw []byte, limit int64) ([]byte, error) {
	if len(raw) == 0 || !strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		return raw, nil
	}
	body, err := gunzip(raw, limit)
	if err != nil {
		kind, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		return nil, fmt.Errorf("%w (%d bytes of %.40q, starting %x)", ErrCompression, len(raw), kind, raw[:min(len(raw), 8)])
	}
	return body, nil
}

// gunzip reads the gzip members at the start of raw, each checked by its own checksum, and ignores what follows them, as
// browsers and gunzip do.
func gunzip(raw []byte, limit int64) ([]byte, error) {
	rest := bytes.NewReader(raw)
	zr, err := gzip.NewReader(rest)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for {
		zr.Multistream(false)
		if _, err := io.Copy(&out, io.LimitReader(zr, limit+1-int64(out.Len()))); err != nil {
			return nil, err
		}
		if int64(out.Len()) > limit {
			return out.Bytes(), nil
		}
		if zr.Reset(rest) != nil { // the end, or bytes that are not gzip
			return out.Bytes(), nil
		}
	}
}
