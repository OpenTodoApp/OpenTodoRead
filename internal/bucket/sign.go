package bucket

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
	"time"
)

// AWS Signature Version 4, as OpenTodo signs its backups (its internal/backup/sigv4.go):
// https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv-create-signed-request.html

const (
	algorithm = "AWS4-HMAC-SHA256"
	dateTime  = "20060102T150405Z"
	// ofNothing is the SHA-256 of a request without a body.
	ofNothing = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

type credentials struct{ keyID, secret, region string }

func keyed(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

// escape percent-encodes all but letters, digits and - _ . ~, as the signature wants it; slash says whether / stays.
func escape(s string, slash bool) string {
	const digits = "0123456789ABCDEF"
	var b strings.Builder
	for i := range len(s) {
		c := s[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || strings.IndexByte("-_.~", c) >= 0 || c == '/' && slash {
			b.WriteByte(c)
		} else {
			b.Write([]byte{'%', digits[c>>4], digits[c&15]})
		}
	}
	return b.String()
}

// query writes the parameters in the order and the escaping the signature wants; the address has them so too.
func query(params map[string]string) string {
	all := make([]string, 0, len(params))
	for k, v := range params {
		all = append(all, escape(k, false)+"="+escape(v, false))
	}
	slices.Sort(all)
	return strings.Join(all, "&")
}

// sign adds the date, the hash of the body and the signature to a request, whose address is already escaped as escape and
// query do. It signs the host and every header that is there.
func sign(r *http.Request, body string, c credentials, at time.Time) {
	now := at.UTC().Format(dateTime)
	r.Header.Set("X-Amz-Date", now)
	r.Header.Set("X-Amz-Content-Sha256", body)
	headers := map[string]string{"host": r.URL.Host}
	names := []string{"host"}
	for k, v := range r.Header {
		k = strings.ToLower(k)
		headers[k] = strings.Join(strings.Fields(strings.Join(v, ",")), " ")
		names = append(names, k)
	}
	slices.Sort(names)
	var lines strings.Builder
	for _, k := range names {
		lines.WriteString(k + ":" + headers[k] + "\n")
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, lines.String(), signed, body}, "\n")
	sum := sha256.Sum256([]byte(canonical))
	scope := now[:8] + "/" + c.region + "/s3/aws4_request"
	key := keyed([]byte("AWS4"+c.secret), now[:8])
	for _, part := range []string{c.region, "s3", "aws4_request"} {
		key = keyed(key, part)
	}
	signature := hex.EncodeToString(keyed(key, algorithm+"\n"+now+"\n"+scope+"\n"+hex.EncodeToString(sum[:])))
	r.Header.Set("Authorization", algorithm+" Credential="+c.keyID+"/"+scope+", SignedHeaders="+signed+", Signature="+signature)
}
