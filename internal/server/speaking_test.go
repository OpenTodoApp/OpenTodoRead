package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/sound/soundtest"
)

// A voice the owner set up says an article, only when asked, and once; the sound says where each paragraph starts.
func TestSayingAnArticle(t *testing.T) {
	soundAgain = nil
	var asked, broken atomic.Int32
	var said atomic.Value
	said.Store("")
	paragraph := strings.Repeat("The wind has a voice. ", 30)
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>Blog</title>`)
		for _, n := range []string{"one", "two"} {
			fmt.Fprintf(w, `<item><title>%[1]s</title><guid>%[1]s</guid><description>&lt;p&gt;%[2]s&lt;/p&gt;&lt;p&gt;Second of %[1]s. %[2]s&lt;/p&gt;</description></item>`, n, paragraph)
		}
		fmt.Fprint(w, `<item><title>heard</title><guid>h</guid><description>Notes.</description><enclosure url="/h.mp3" type="audio/mpeg"/></item></channel></rss>`)
	}))
	defer pod.Close()
	voice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Input, Voice string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		if n := asked.Add(1); r.Header.Get("Authorization") != "Bearer sk-voice" || n == broken.Load() {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		said.Store(said.Load().(string) + in.Voice + ": " + in.Input[:min(10, len(in.Input))] + "|")
		_, _ = w.Write(soundtest.Tone(12, func(float64) bool { return true }))
	}))
	defer voice.Close()
	s := newServer(t, "http://localhost:8080", false)
	b, at, _ := listener(t, s, pod.URL)
	ctx, stop := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { s.speaker(ctx); close(ended) }()
	defer func() { stop(); <-ended }()
	until := func(state string) map[string]any {
		t.Helper()
		for range 500 {
			if v := b.must(200, "GET", at["one"]+"/sound", nil); v["state"] == state {
				return v
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("never %s: %v", state, b.must(200, "GET", at["one"]+"/sound", nil))
		return nil
	}
	set := func(status int, speak map[string]any) map[string]any {
		return b.must(status, "PUT", "/api/v1/sound", map[string]any{"speak": speak})
	}

	b.must(409, "POST", at["one"]+"/sound", nil) // no voice
	b.must(409, "GET", at["heard"]+"/sound", nil)
	set(400, map[string]any{"url": voice.URL, "model": "tts"})
	if v := b.must(200, "POST", "/api/v1/sound/try", map[string]any{"speak": map[string]any{"url": voice.URL, "model": "tts", "voice": "alba", "key": "sk-voice"}}); v["ok"] != true {
		t.Fatalf("try: %v", v)
	}
	if v := set(200, map[string]any{"url": voice.URL, "model": "tts", "voice": "alba", "key": "sk-voice"})["speak"].(map[string]any); v["voice"] != "alba" || v["hasKey"] != true {
		t.Fatalf("set: %v", v)
	}
	if v := b.must(200, "GET", at["one"]+"/sound", nil); v["state"] != "none" || v["voice"] != "alba" || v["host"] != "127.0.0.1" || v["characters"].(float64) < 1300 {
		t.Fatalf("before: %v", v)
	}

	// It stops at the third passage: the title and the first paragraph are not said twice.
	said.Store("")
	broken.Store(asked.Load() + 3)
	b.must(202, "POST", at["one"]+"/sound", nil)
	if v := until("failed"); v["why"] != "key" || v["done"] != 24.0 {
		t.Fatalf("failed: %v", v)
	}
	b.must(202, "POST", at["one"]+"/sound", nil)
	if v := until("made"); v["seconds"] != 36.0 || said.Load() != "alba: one|alba: The wind h|alba: Second of |" {
		t.Fatalf("made: %v, said %v", v, said.Load())
	}
	b.must(409, "POST", at["one"]+"/sound", nil)
	spoken := b.must(200, "GET", at["one"], nil)["item"].(map[string]any)["spoken"].(map[string]any)
	if fmt.Sprint(spoken["marks"]) != "[map[at:0 place:0] map[at:24 place:660]]" || spoken["voice"] != "alba" {
		t.Fatalf("spoken: %v", spoken)
	}

	// It plays, whole and in parts, and only for who is signed in.
	w, _ := b.call("GET", at["one"]+"/audio", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "audio/mpeg" || w.Header().Get("Accept-Ranges") != "bytes" || w.Body.Len() < 36*1000 {
		t.Fatalf("audio: %d %v, %d bytes", w.Code, w.Header(), w.Body.Len())
	}
	(&browser{t: t, s: s}).must(401, "GET", at["one"]+"/audio", nil)
	b.must(404, "GET", at["two"]+"/audio", nil)

	// Removed, its file goes too.
	files, _ := os.ReadDir(filepath.Join(s.Store.Dir(), soundsFolder))
	b.must(204, "DELETE", at["one"]+"/sound", nil)
	after, _ := os.ReadDir(filepath.Join(s.Store.Dir(), soundsFolder))
	if len(files) != 1 || len(after) != 0 {
		t.Errorf("files: %v, then %v", files, after)
	}
	b.must(404, "GET", at["one"]+"/audio", nil)
	if v := b.must(200, "GET", at["one"], nil)["item"].(map[string]any); v["spoken"] != nil {
		t.Errorf("still spoken: %v", v["spoken"])
	}
	demo := newServer(t, "http://localhost:8080", true)
	d := &browser{t: t, s: demo}
	d.must(200, "GET", "/api/v1/status", nil)
	d.must(403, "POST", "/api/v1/items/1/sound", nil)
}
