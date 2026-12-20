package embed

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWords(t *testing.T) {
	texts := []string{
		"SQLite 3.50 released with faster JSON functions and a new query planner for large databases",
		"The new SQLite release makes JSON functions faster; its query planner handles large databases better",
		"Il Consiglio europeo approva il bilancio agricolo dopo una lunga trattativa a Bruxelles",
	}
	v, err := Words{}.Embed(context.Background(), texts)
	if err != nil {
		t.Fatal(err)
	}
	same, other, limit := Dot(v[0], v[1]), Dot(v[0], v[2]), Words{}.Threshold()
	t.Logf("same news %.2f, other news %.2f", same, other)
	if same < limit || other >= limit {
		t.Fatalf("same news %.2f, other news %.2f, threshold %.2f", same, other, limit)
	}
	if d := Dot(v[0], v[0]); d < 0.999 || d > 1.001 {
		t.Fatalf("not of length 1: %f", d)
	}
	if got := Decode(Encode(v[0])); Dot(got, v[0]) < 0.999 {
		t.Fatal("encoding changed the vector")
	}
}

func TestRemote(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		var in struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if r.URL.Path != "/v1/embeddings" || json.NewDecoder(r.Body).Decode(&in) != nil || in.Model != "nomic" {
			http.Error(w, "no", http.StatusBadRequest)
			return
		}
		// Out of order, as a server may answer.
		_, _ = w.Write([]byte(`{"data":[{"index":1,"embedding":[0,3]},{"index":0,"embedding":[4,0]}]}`))
	}))
	defer srv.Close()
	if _, err := NewRemote(Config{URL: "ftp://x", Model: "m"}, srv.Client()); err == nil {
		t.Fatal("an ftp address was accepted")
	}
	r, err := NewRemote(Config{URL: srv.URL + "/v1/", Model: "nomic", Key: "k"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	v, err := r.Embed(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if v[0][0] != 1 || v[1][1] != 1 || auth != "Bearer k" || r.Name() != "remote:nomic" {
		t.Fatalf("got %v, auth %q", v, auth)
	}
	if _, err := r.Embed(context.Background(), []string{"only one"}); err == nil {
		t.Fatal("two vectors for one text were accepted")
	}
}
