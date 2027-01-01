// Package bucket keeps files in S3-compatible storage that the owner named: AWS, MinIO, Garage, R2, B2. It makes four
// signed requests (put, get, list, delete) over net/http, without a library of theirs.
package bucket

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrMissing says that the storage answers, and has no such file.
var ErrMissing = errors.New("not in the storage")

// Config is what the owner gives of their storage.
type Config struct {
	// URL is the address of the service, without the bucket, and Bucket its name, with a folder in it after a "/" if they
	// want one.
	URL, Bucket, Region, KeyID string
	Secret                     string
}

// String leaves the secret out, whoever prints it.
func (c Config) String() string { return c.URL + "/" + c.Bucket }

// GoString is String for %#v.
func (c Config) GoString() string { return c.String() }

// LogValue is String for the log.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// Check says what is wrong with what the owner gave.
func (c Config) Check() error {
	u, err := url.Parse(c.URL)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("OTR_S3_URL must be the address of the service without the bucket, such as https://s3.eu-central-1.amazonaws.com")
	}
	name, _, _ := strings.Cut(c.Bucket, "/")
	if name == "" || c.KeyID == "" || c.Secret == "" {
		return errors.New("OTR_S3_URL needs OTR_S3_BUCKET, OTR_S3_KEY_ID and OTR_S3_SECRET")
	}
	if strings.ContainsAny(c.Bucket, "?#\\") || strings.Contains(c.Bucket, "..") || strings.Contains(c.Bucket, "//") || strings.HasSuffix(c.Bucket, "/") {
		return errors.New("OTR_S3_BUCKET must be a bucket's name, or a folder in it such as books/read")
	}
	return nil
}

// Bucket is a folder of the owner's bucket.
type Bucket struct {
	base, folder string // the bucket's own address, and the folder in it, ending in "/"
	as           credentials
	http         *http.Client
	now          func() time.Time
}

// Open is the folder named folder of the storage in c, which Check found right. client follows no redirect to another site.
func Open(c Config, folder string, client *http.Client, now func() time.Time) *Bucket {
	name, in, _ := strings.Cut(c.Bucket, "/")
	if in != "" {
		in += "/"
	}
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	return &Bucket{base: strings.TrimRight(c.URL, "/") + "/" + escape(name, false), folder: in + folder + "/",
		as: credentials{c.KeyID, c.Secret, region}, http: client, now: now}
}

// ask sends one request. The caller closes the body of an answer, which is a success: any other is an error.
func (b *Bucket) ask(ctx context.Context, method, key string, params map[string]string, body io.Reader, size int64, hash string) (*http.Response, error) {
	address := b.base
	if key != "" {
		address += "/" + escape(key, true)
	}
	if len(params) > 0 {
		address += "?" + query(params)
	}
	r, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, err
	}
	r.ContentLength = size
	sign(r, hash, b.as, b.now())
	resp, err := b.http.Do(r)
	if err != nil {
		return nil, fmt.Errorf("the storage of originals: %w", err)
	}
	if resp.StatusCode/100 == 2 {
		return resp, nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound && key != "" {
		return nil, ErrMissing
	}
	var said struct{ Code string }
	_ = xml.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&said)
	return nil, fmt.Errorf("the storage of originals answered %d %q to %s", resp.StatusCode, said.Code, method)
}

// Put sends a file, whose SHA-256 is signed with it: the storage refuses one that arrives different.
func (b *Bucket) Put(ctx context.Context, name, hash string, body io.Reader, size int64) error {
	resp, err := b.ask(ctx, http.MethodPut, b.folder+name, nil, io.NopCloser(body), size, hash)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// Get reads a file; ErrMissing when it is not there.
func (b *Bucket) Get(ctx context.Context, name string) (io.ReadCloser, error) {
	resp, err := b.ask(ctx, http.MethodGet, b.folder+name, nil, nil, 0, ofNothing)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// Delete removes a file; one that is not there is removed already.
func (b *Bucket) Delete(ctx context.Context, name string) error {
	resp, err := b.ask(ctx, http.MethodDelete, b.folder+name, nil, nil, 0, ofNothing)
	if errors.Is(err, ErrMissing) {
		return nil
	} else if err != nil {
		return err
	}
	return resp.Body.Close()
}

// List gives every file of the folder with its size.
func (b *Bucket) List(ctx context.Context) (map[string]int64, error) {
	all := map[string]int64{}
	params := map[string]string{"list-type": "2", "prefix": b.folder}
	for {
		resp, err := b.ask(ctx, http.MethodGet, "", params, nil, 0, ofNothing)
		if err != nil {
			return nil, err
		}
		var page struct {
			XMLName  xml.Name `xml:"ListBucketResult"`
			Next     string   `xml:"NextContinuationToken"`
			More     bool     `xml:"IsTruncated"`
			Contents []struct {
				Key  string
				Size int64
			}
		}
		err = errors.Join(xml.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&page), resp.Body.Close())
		if err != nil {
			return nil, fmt.Errorf("the storage of originals: its list cannot be read: %w", err)
		}
		for _, f := range page.Contents {
			if name, in := strings.CutPrefix(f.Key, b.folder); in {
				all[name] = f.Size
			}
		}
		if !page.More || page.Next == "" {
			return all, nil
		}
		params["continuation-token"] = page.Next
	}
}
