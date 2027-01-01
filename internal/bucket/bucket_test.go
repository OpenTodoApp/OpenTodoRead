package bucket

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// at is the moment of the examples in AWS's documentation.
var at = time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)

// The two examples with a query of "Signature Calculations for the Authorization Header" in the S3 API reference.
func TestSign(t *testing.T) {
	for q, want := range map[string]string{
		"lifecycle=":          "fea454ca298b7da1c68078a5d1bdbfbbe0d65c699e0f91ac7a200a0136783543",
		"max-keys=2&prefix=J": "34b48302e7b5fa45bde8084f4b7868a86f0a534bc59db6670ed5711ef69dc6f7",
	} {
		r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://examplebucket.s3.amazonaws.com/?"+q, nil)
		if err != nil {
			t.Fatal(err)
		}
		sign(r, ofNothing, credentials{"AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1"}, at)
		if got := r.Header.Get("Authorization"); !strings.HasSuffix(got, "Signature="+want) {
			t.Errorf("%s: %s", q, got)
		}
	}
}

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestBucket(t *testing.T) {
	held := map[string]string{"/books/mine/other/" + hashOf("x"): "x"}
	c := Config{Bucket: "books/mine", Region: "garage", KeyID: "id", Secret: "a secret"}
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		// As the storage does: signed again with what arrived.
		again, _ := http.NewRequest(r.Method, "http://"+r.Host+r.URL.RequestURI(), nil)
		when, _ := time.Parse(dateTime, r.Header.Get("X-Amz-Date"))
		sign(again, r.Header.Get("X-Amz-Content-Sha256"), credentials{"id", "a secret", "garage"}, when)
		if again.Header.Get("Authorization") != r.Header.Get("Authorization") || hashOf(string(body)) != r.Header.Get("X-Amz-Content-Sha256") {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "<Error><Code>SignatureDoesNotMatch</Code></Error>")
			return
		}
		switch file, there := held[r.URL.Path]; {
		case r.Method == http.MethodPut:
			held[r.URL.Path] = string(body)
		case r.Method == http.MethodDelete:
			delete(held, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Query().Get("list-type") == "2": // one a page
			keys := []string{}
			for k := range held {
				if k = strings.TrimPrefix(k, "/books/"); strings.HasPrefix(k, r.URL.Query().Get("prefix")) && k > r.URL.Query().Get("continuation-token") {
					keys = append(keys, k)
				}
			}
			first := ""
			for _, k := range keys {
				if first == "" || k < first {
					first = k
				}
			}
			_, _ = fmt.Fprintf(w, `<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><IsTruncated>%t</IsTruncated><NextContinuationToken>%s</NextContinuationToken><Contents><Key>%s</Key><Size>%d</Size></Contents></ListBucketResult>`,
				len(keys) > 1, first, first, len(held["/books/"+first]))
		case there:
			_, _ = io.WriteString(w, file)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer storage.Close()
	c.URL = storage.URL
	if err := c.Check(); err != nil {
		t.Fatal(err)
	}
	b := Open(c, "read-1", storage.Client(), time.Now)
	ctx := t.Context()
	for _, s := range []string{"one", "three"} {
		if err := b.Put(ctx, hashOf(s), hashOf(s), strings.NewReader(s), int64(len(s))); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.Put(ctx, hashOf("one"), hashOf("one"), strings.NewReader("0ne"), 3); err == nil {
		t.Error("a file that changed on the way was taken")
	}
	all, err := b.List(ctx)
	if err != nil || len(all) != 2 || all[hashOf("one")] != 3 || all[hashOf("three")] != 5 {
		t.Errorf("listed %v, %v", all, err)
	}
	body, err := b.Get(ctx, hashOf("three"))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := io.ReadAll(body); !bytes.Equal(got, []byte("three")) || body.Close() != nil {
		t.Errorf("got %q", got)
	}
	if err := errors.Join(b.Delete(ctx, hashOf("three")), b.Delete(ctx, hashOf("three"))); err != nil {
		t.Error(err)
	}
	if _, err := b.Get(ctx, hashOf("three")); !errors.Is(err, ErrMissing) {
		t.Errorf("after deleting: %v", err)
	}
	c.Secret = "another"
	_, err = Open(c, "read-1", storage.Client(), time.Now).List(ctx)
	if err == nil || !strings.Contains(err.Error(), "SignatureDoesNotMatch") || strings.Contains(err.Error(), c.Secret) {
		t.Errorf("with a wrong secret: %v", err)
	}
}

func TestConfig(t *testing.T) {
	good := Config{URL: "https://s3.example.com", Bucket: "books", KeyID: "id", Secret: "do not say"}
	if err := good.Check(); err != nil {
		t.Error(err)
	}
	for _, said := range []string{good.String(), fmt.Sprintf("%v %+v %#v", good, good, good), good.LogValue().String()} {
		if strings.Contains(said, good.Secret) {
			t.Errorf("the secret is in %q", said)
		}
	}
	for _, change := range []func(*Config){
		func(c *Config) { c.URL = "" }, func(c *Config) { c.URL = "s3.example.com" }, func(c *Config) { c.URL = "https://a:b@s3.example.com" },
		func(c *Config) { c.Bucket = "" }, func(c *Config) { c.Bucket = "books/../other" }, func(c *Config) { c.Bucket = "books/" },
		func(c *Config) { c.KeyID = "" }, func(c *Config) { c.Secret = "" },
	} {
		bad := good
		change(&bad)
		if err := bad.Check(); err == nil {
			t.Errorf("%v was taken", bad)
		} else if strings.Contains(err.Error(), good.Secret) {
			t.Errorf("the secret is in %q", err)
		}
	}
}
