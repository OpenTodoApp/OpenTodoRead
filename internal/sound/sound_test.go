package sound

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/sound/soundtest"
	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

func TestCutterCutsWhereItIsQuiet(t *testing.T) {
	// 100 seconds, with a pause from 50 to 50.5 and another, too early to matter, at 20.
	loud := func(second float64) bool { return !(second >= 50 && second < 50.5) && !(second >= 20 && second < 20.5) }
	picture := append([]byte("ID3\x04\x00\x00\x00\x00\x02\x00"), bytes.Repeat([]byte{0xff, 0xfb}, 128)...)
	about := soundtest.Tone(0.024, loud) // how long the whole is, as encoders write first
	copy(about[13:], "Info")
	file := append(append(append([]byte{}, picture...), about...), soundtest.Tone(100, loud)...)
	file = append(file, append([]byte("TAG"), make([]byte, 125)...)...)
	c := NewCutter(bytes.NewReader(file))
	var all []byte
	var starts []float64
	for {
		p, err := c.Next(60)
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		all, starts = append(all, p.Data...), append(starts, p.At)
	}
	if want := soundtest.Tone(100, loud); !bytes.Equal(all, want) {
		t.Errorf("the pieces are %d bytes, not the %d of the sound", len(all), len(want))
	}
	if len(starts) != 2 || starts[1] < 50 || starts[1] > 50.5 {
		t.Errorf("cut at %v, not in the pause at 50", starts)
	}
}

func TestCutterRefusesWhatIsNotSound(t *testing.T) {
	for name, file := range map[string]string{"empty": "", "a page": "<html>" + strings.Repeat("Sign in. ", 1000)} {
		if _, err := NewCutter(strings.NewReader(file)).Next(60); !errors.Is(err, ErrNotMP3) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWriter(t *testing.T) {
	for name, c := range map[string]struct {
		code         int
		body, reject string
		want         []transcript.Line
		asks         int
	}{
		"with times": {200, `{"text":"One. Two.","segments":[{"start":0.4,"text":" One."},{"start":2.9,"text":" Two."}]}`, "",
			[]transcript.Line{{At: 0, Text: "One."}, {At: 2, Text: "Two."}}, 1},
		"without times":       {200, `{"text":"One. Two."}`, "", []transcript.Line{{At: -1, Text: "One. Two."}}, 1},
		"refuses to say when": {200, `{"text":"One."}`, "verbose_json", []transcript.Line{{At: -1, Text: "One."}}, 2},
		"nothing said":        {200, `{"text":""}`, "", nil, 1},
	} {
		asks := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			asks++
			f, h, err := r.FormFile("file")
			if err != nil || r.URL.Path != "/v1/audio/transcriptions" || r.Header.Get("Authorization") != "Bearer sk" || r.FormValue("model") != "m" {
				t.Errorf("%s: %s %v %v", name, r.URL, r.Header, err)
				return
			}
			if got, _ := io.ReadAll(f); string(got) != "the sound" || h.Filename != "e.mp3" {
				t.Errorf("%s: sent %q as %q", name, got, h.Filename)
			}
			if c.reject != "" && r.FormValue("response_format") == c.reject {
				w.WriteHeader(400)
				return
			}
			w.WriteHeader(c.code)
			_, _ = io.WriteString(w, c.body)
		}))
		w := &Writer{Service: Service{URL: srv.URL + "/v1/", Model: "m", Key: "sk"}, HTTP: srv.Client()}
		if err := w.Check(); err != nil {
			t.Fatal(err)
		}
		got, err := w.Write(context.Background(), "e.mp3", strings.NewReader("the sound"), 9)
		if err != nil || len(got) != len(c.want) || asks != c.asks {
			t.Errorf("%s: %v %v after %d", name, got, err, asks)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: %v", name, got[i])
			}
		}
		srv.Close()
	}
}

func TestPlaced(t *testing.T) {
	timed := Placed([]transcript.Line{{At: 3, Text: "a"}}, 60.7, 30)
	if len(timed) != 1 || timed[0].At != 63 {
		t.Errorf("timed: %v", timed)
	}
	guessed := Placed([]transcript.Line{{At: -1, Text: "First is 1.5 long. Then “this!” And that。终わり"}}, 100, 47)
	var texts []string
	last := -1
	for _, l := range guessed {
		texts = append(texts, l.Text)
		if l.At < 100 || l.At > 147 || l.At < last {
			t.Errorf("at %d after %d", l.At, last)
		}
		last = l.At
	}
	if got := strings.Join(texts, "|"); got != "First is 1.5 long.|Then “this!”|And that。|终わり" {
		t.Error(got)
	}
}

func TestSilenceIsAWav(t *testing.T) {
	if s := Silence(); len(s) != 44+32000 || string(s[8:12]) != "WAVE" {
		t.Error(len(s))
	}
}

func TestToneIsAsLongAsItSays(t *testing.T) {
	p, err := NewCutter(bytes.NewReader(soundtest.Tone(10, func(float64) bool { return true }))).Next(60)
	if err != nil || math.Abs(p.Length-10) > 0.05 {
		t.Fatalf("%v %v", p, err)
	}
}
