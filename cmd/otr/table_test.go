package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLITable(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		call := r.Method + " " + r.URL.Path
		if r.Method != "GET" {
			sent = append(sent, strings.TrimSpace(call+" "+string(body)))
		}
		switch call {
		case "GET /api/v1/tables":
			_, _ = io.WriteString(w, `{"tables":[{"id":"t1","name":"The sea","cards":2,"written":true}]}`)
		case "POST /api/v1/tables":
			_, _ = io.WriteString(w, `{"id":"t1","name":"The sea"}`)
		case "GET /api/v1/tables/t1":
			_, _ = io.WriteString(w, `{"id":"t1","name":"The sea","groups":[["a","b"]],"cards":[{"id":"b","kind":"quote","words":"Boats leave","title":"Quays","x":10,"y":40},{"id":"a","kind":"article","title":"A regatta","source":"Quay","x":0,"y":0}]}`)
		case "GET /api/v1/tables/t1/text":
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = io.WriteString(w, "# The sea\n")
		case "GET /api/v1/tables/t1/offers":
			_, _ = io.WriteString(w, `{"cards":[{"kind":"quote","markId":7,"words":"Tides"},{"kind":"article","itemId":9,"title":"A pier"},{"kind":"article","keptId":3,"title":"A book"}]}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	for _, c := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"t1", "The sea", "2 cards", "with a text"}},
		{[]string{"the", "sea"}, []string{"A regatta · Quay", "“Boats leave” Quays"}},
		{[]string{"t1", "-text"}, []string{"# The sea"}},
		{[]string{"t1", "-offers", "-q", "sea"}, []string{"-mark 7", "-lay 9", "-kept 3"}},
		{[]string{"-new", "My", "sea", "-collection", "Sea", "-highlights", "-arrange", "meaning"}, []string{"The sea (t1)"}},
		{[]string{"t1", "-lay", "4,5", "-mark", "7", "-note", "A thought", "-off", "b"}, []string{"The sea (t1)"}},
		{[]string{"-rm", "The sea"}, []string{"Removed The sea"}},
		{[]string{"t1", "-json"}, []string{`"groups"`}},
	} {
		var out bytes.Buffer
		if err := run(t.Context(), append([]string{"table"}, c.args...), &out); err != nil {
			t.Fatalf("otr table %v: %v", c.args, err)
		}
		for _, w := range c.want {
			if !strings.Contains(out.String(), w) {
				t.Errorf("otr table %v: no %q in\n%s", c.args, w, out.String())
			}
		}
	}
	all := strings.Join(sent, "\n")
	for _, w := range []string{`POST /api/v1/tables {"collection":"Sea","highlights":true,"name":"My sea"}`, `POST /api/v1/tables/t1/arrange {"by":"meaning"}`,
		`POST /api/v1/tables/t1/cards {"items":[4,5],"marks":[7]}`, `"kind":"note","words":"A thought","x":0,"y":300`, `{"id":"b","off":true}`, `DELETE /api/v1/tables/t1`} {
		if !strings.Contains(all, w) {
			t.Errorf("%s was not sent:\n%s", w, all)
		}
	}
	if err := run(t.Context(), []string{"table", "-note", "lost"}, io.Discard); err == nil {
		t.Error("a note on no table")
	}
}
