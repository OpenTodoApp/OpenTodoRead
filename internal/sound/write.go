package sound

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// Service is where a model of the owner's answers.
type Service struct {
	URL   string `json:"url,omitempty"`
	Model string `json:"model,omitempty"`
	// Voice is which of the model's voices speaks; a model that listens has none.
	Voice string `json:"voice,omitempty"`
	Key   string `json:"-"`
}

// ErrService says that a service is not complete.
var ErrService = errors.New("the service needs an http or https address and a model")

// Check cleans what the owner wrote and says whether it can be used.
func (s *Service) Check() error {
	s.URL, s.Model, s.Key = strings.TrimRight(strings.TrimSpace(s.URL), "/"), strings.TrimSpace(s.Model), strings.TrimSpace(s.Key)
	s.Voice = strings.TrimSpace(s.Voice)
	u, err := url.Parse(s.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || s.Model == "" || len(s.Model) > 200 || len(s.Voice) > 200 {
		return ErrService
	}
	return nil
}

// Host is the name of the server the sound or the text goes to.
func (s Service) Host() string {
	if u, err := url.Parse(s.URL); err == nil {
		return u.Hostname()
	}
	return ""
}

// Writer writes what is said in a sound.
type Writer struct {
	Service
	HTTP *http.Client
	// plain says that the service refused to say when each thing is said.
	plain bool
}

// status is an answer that is not a good one.
type status int

func (s status) Error() string { return fmt.Sprintf("the service answered %d", int(s)) }

// Refused says whether err is an answer that asking again would not change: a wrong key, model or file.
func Refused(err error) bool {
	var s status
	return errors.As(err, &s) && s >= 400 && s < 500 && s != http.StatusTooManyRequests && s != http.StatusRequestTimeout
}

// Write gives what is said in a sound file of size bytes, with the second of each line counted from its start; -1 when the
// service does not say. Nothing said is no line and no error.
func (w *Writer) Write(ctx context.Context, name string, file io.ReadSeeker, size int64) ([]transcript.Line, error) {
	lines, err := w.write(ctx, name, file, size)
	var s status
	// Some models give the words alone and refuse to be asked for more.
	if !w.plain && errors.As(err, &s) && (s == http.StatusBadRequest || s == http.StatusUnprocessableEntity) {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		again := *w
		again.plain = true
		if lines, err = again.write(ctx, name, file, size); err == nil {
			w.plain = true
		}
	}
	return lines, err
}

func (w *Writer) write(ctx context.Context, name string, file io.Reader, size int64) ([]transcript.Line, error) {
	var form bytes.Buffer
	m := multipart.NewWriter(&form)
	fields := [][2]string{{"model", w.Model}, {"response_format", "verbose_json"}, {"timestamp_granularities[]", "segment"}}
	if w.plain {
		fields = [][2]string{{"model", w.Model}, {"response_format", "json"}}
	}
	for _, f := range fields {
		_ = m.WriteField(f[0], f[1])
	}
	_, _ = m.CreateFormFile("file", name)
	head := form.Len()
	_ = m.Close()
	before, after := form.Bytes()[:head], form.Bytes()[head:]
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.URL+"/audio/transcriptions", io.MultiReader(bytes.NewReader(before), file, bytes.NewReader(after)))
	if err != nil {
		return nil, err
	}
	req.ContentLength = int64(form.Len()) + size
	req.Header.Set("Content-Type", m.FormDataContentType())
	raw, err := send(w.HTTP, req, w.Key, 16<<20)
	if err != nil {
		return nil, err
	}
	var out struct {
		Text     *string `json:"text"`
		Segments []struct {
			Start float64 `json:"start"`
			Text  string  `json:"text"`
		} `json:"segments"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.Text == nil && out.Segments == nil {
		return nil, errors.New("the service answered something unreadable")
	}
	var lines []transcript.Line
	for _, s := range out.Segments {
		if t := strings.TrimSpace(s.Text); t != "" {
			lines = append(lines, transcript.Line{At: int(max(0, s.Start)), Text: t})
		}
	}
	if len(lines) == 0 && out.Text != nil {
		if t := strings.TrimSpace(*out.Text); t != "" {
			lines = append(lines, transcript.Line{At: -1, Text: t})
		}
	}
	return lines, nil
}

// send makes a request with the owner's key and gives the answer's body, up to limit bytes.
func send(h *http.Client, req *http.Request, key string, limit int64) ([]byte, error) {
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := h.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, status(resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err == nil && int64(len(raw)) > limit {
		err = errors.New("the service answered too much")
	}
	return raw, err
}

// Placed gives the lines of a piece of sound that starts at the second at and lasts length: their times counted from the
// start of the whole, and, for a text that came without times, a time for each sentence by how far in the text it is.
func Placed(lines []transcript.Line, at, length float64) []transcript.Line {
	var out []transcript.Line
	for _, l := range lines {
		if l.At >= 0 {
			l.At += int(at)
			out = append(out, l)
			continue
		}
		done := 0
		for _, s := range sentences(l.Text) {
			out = append(out, transcript.Line{At: int(at + length*float64(done)/float64(len(l.Text))), Text: strings.TrimSpace(s)})
			done += len(s)
		}
	}
	return out
}

// sentences cuts a text after what ends a sentence; joined again they are the text.
func sentences(text string) []string {
	var out []string
	from, ends := 0, false
	for i, r := range text {
		switch {
		case strings.ContainsRune(".!?…", r):
			ends = true
		case strings.ContainsRune("。！？", r):
			out, from = append(out, text[from:i+3]), i+3
		case r == ' ' || r == '\n':
			if ends {
				out, from = append(out, text[from:i+1]), i+1
			}
			ends = false
		case !strings.ContainsRune(`"'”’»)`, r):
			ends = false
		}
	}
	if from < len(text) {
		out = append(out, text[from:])
	}
	return out
}

// Silence is a second of nothing, to try a service with.
func Silence() []byte {
	const rate = 16000
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+2*rate))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, struct {
		Size          uint32
		PCM, Channels uint16
		Rate, Bytes   uint32
		Align, Bits   uint16
	}{16, 1, 1, rate, 2 * rate, 2, 16})
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(2*rate))
	b.Write(make([]byte, 2*rate))
	return b.Bytes()
}
