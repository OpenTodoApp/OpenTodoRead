package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSitting(t *testing.T) {
	asked := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.RawQuery
		_, _ = io.WriteString(w, `{"takes":14,"pieces":[{"item":{"id":4,"title":"Tides","source":"Sea"},"as":"read","minutes":6},{"item":{"id":9,"title":"Whales","source":"Pod"},"as":"listen","minutes":8,"of":50}]}`)
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	var out bytes.Buffer
	if err := run(t.Context(), []string{"sitting", "15", "-speed", "1.5"}, &out); err != nil {
		t.Fatal(err)
	}
	if asked != "minutes=15&speed=1.5" || !strings.Contains(out.String(), "8 min of 50") || !strings.Contains(out.String(), "14 min") {
		t.Errorf("%s: %s", asked, out.String())
	}
	if err := run(t.Context(), []string{"sitting"}, &out); err == nil {
		t.Error("no minutes")
	}
}
