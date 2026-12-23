package sound

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/sound/soundtest"
)

func TestPassages(t *testing.T) {
	long := strings.Repeat("A sentence of some words, said by someone. ", 90)
	text := "One 😀.\nTwo.\n" + strings.TrimSpace(long) + "\n" + strings.Repeat("x", 4000) + "\nLast."
	all := Passages(text)
	if len(all) < 6 || !strings.HasPrefix(all[0].Text, "One 😀.\nTwo.\nA sentence") || fmt.Sprint(all[0].Starts, all[0].Offsets) != "[0 8 13] [0 8 13]" {
		t.Fatalf("%d, first %q %v %v", len(all), all[0].Text, all[0].Starts, all[0].Offsets)
	}
	said := ""
	for i, p := range all {
		if n := length(p.Text); n > passageMost || n != p.Size || len(p.Starts) != len(p.Offsets) {
			t.Errorf("passage %d has %d characters (%d), starts %v", i, n, p.Size, p.Starts)
		}
		said += p.Text
	}
	bare := func(s string) string { return strings.Join(strings.Fields(s), "") }
	if bare(said) != bare(text) {
		t.Error("the passages are not the text")
	}
	if last := all[len(all)-1]; !strings.HasSuffix(last.Text, "Last.") || last.Starts[len(last.Starts)-1] != length(text)-5 {
		t.Errorf("last %q at %v of %d", last.Text, last.Starts, length(text))
	}
	if Passages("") != nil {
		t.Error("nothing is said as something")
	}
}

func TestSayAndJoin(t *testing.T) {
	loud := func(float64) bool { return true }
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		if r.URL.Path != "/v1/audio/speech" || in["voice"] != "alba" || in["model"] != "tts" || in["response_format"] != "mp3" || r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(400)
			return
		}
		if in["input"] == "wav" {
			_, _ = w.Write(Silence())
			return
		}
		_, _ = w.Write(append([]byte("ID3\x04\x00\x00\x00\x00\x00\x02ab"), soundtest.Tone(12, loud)...))
	}))
	defer s.Close()
	by := &Speaker{Service: Service{URL: s.URL + "/v1", Model: "tts", Voice: "alba", Key: "k"}, HTTP: s.Client()}
	one, err := by.Say(context.Background(), "Hello.")
	if err != nil || math.Abs(Length(one)-12) > .1 {
		t.Fatalf("%v, %f s", err, Length(one))
	}
	if _, err := by.Say(context.Background(), "wav"); err == nil {
		t.Error("what is not MP3 is kept")
	}
	whole, err := Join([][]byte{one, one, one})
	if err != nil {
		t.Fatal(err)
	}
	h, ok := header(whole)
	if !ok || string(whole[h.sideInfo():][:4]) != "Xing" || math.Abs(Length(whole)-36) > .1 {
		t.Fatalf("joined: %v %q, %f s", ok, whole[:40], Length(whole))
	}
	if half := whole[h.sideInfo()+16+50]; half < 124 || half > 132 {
		t.Errorf("half of it starts at %d of 256", half)
	}
	if _, err := Join(nil); err == nil {
		t.Error("nothing is a sound")
	}
}
