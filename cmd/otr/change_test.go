package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChange(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		asked = append(asked, strings.TrimSpace(r.Method+" "+r.URL.String()+" "+string(body)))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/items/ids":
			_, _ = io.WriteString(w, `{"ids":[7,8,9]}`)
		case "/api/v1/items/bulk":
			_, _ = io.WriteString(w, `{"changed":2,"undo":"CODE"}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	do := func(args ...string) (string, string, error) {
		asked = nil
		var out bytes.Buffer
		err := run(t.Context(), append([]string{"change"}, args...), &out)
		return out.String(), strings.Join(asked, "; "), err
	}
	for _, c := range []struct{ args, asked, said string }{
		{"skip -source s1 -not 8", `GET /api/v1/items/ids?source=s1; POST /api/v1/items/bulk {"do":"skip","ids":[7,9]}`, "otr change undo CODE"},
		{"skip -source s1 -preview", `GET /api/v1/items/ids?source=s1`, "3 articles"},
		{"label Work 7 8", `POST /api/v1/items/bulk {"do":"label","ids":[7,8],"label":"Work"}`, "2 changed"},
		{"later 7 -until someday", `POST /api/v1/items/bulk {"do":"later","ids":[7],"until":"someday"}`, "2 changed"},
		{"label Work 7 kept:3", `POST /api/v1/items/bulk {"do":"label","ids":[7],"kept":[3],"label":"Work"}`, "2 changed"},
		{"forget 3", `POST /api/v1/items/bulk {"do":"forget","ids":null,"kept":[3]}`, "otr change undo CODE"},
		{"undo CODE", `POST /api/v1/items/bulk/undo {"undo":"CODE"}`, "Undone"},
	} {
		out, got, err := do(strings.Fields(c.args)...)
		if err != nil || got != c.asked || !strings.Contains(out, c.said) {
			t.Errorf("%s: %v\n%s\n%s", c.args, err, got, out)
		}
	}
	for _, bad := range []string{"", "skip", "skip 7 -source s1", "label", "skip seven", "undo"} {
		if _, got, err := do(strings.Fields(bad)...); err == nil || got != "" {
			t.Errorf("%q: %v, asked %s", bad, err, got)
		}
	}
}
