package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/bucket"
	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

type settings struct {
	// publicURL is the address people open; nil when it is not set.
	publicURL                *url.URL
	dataDir, addr, setupCode string
	demo, allowPrivate       bool
	// proxy is what sources are read through; nil reads them directly.
	proxy *url.URL
	// backups is how many daily backups to keep; 0 keeps none.
	backups int
	// logLevel and logJSON are how the log is written.
	logLevel slog.Level
	logJSON  bool
	// metricsToken reads /metrics and nothing else; empty leaves it to the owner's own token.
	metricsToken string
	// otlpURL is the collector traces go to, with otlpHeader; nil sends none.
	otlpURL    *url.URL
	otlpHeader http.Header
	// sso is the OpenID Connect provider the owner signs in with; nil without one.
	sso *oidc.Config
	// storage is where the owner wants the originals of books and documents; nil keeps them in the data folder.
	storage *bucket.Config
}

// readSettings reads the OTR_ variables through getenv and names every one that is wrong. None is required.
func readSettings(getenv func(string) string) (settings, error) {
	or := func(value, otherwise string) string {
		if value == "" {
			return otherwise
		}
		return value
	}
	s := settings{dataDir: or(getenv("OTR_DATA_DIR"), "/data"), addr: or(getenv("OTR_ADDR"), ":8080")}
	var errs []error
	if _, port, err := net.SplitHostPort(s.addr); err != nil || port == "" {
		errs = append(errs, fmt.Errorf("OTR_ADDR must look like :8080, not %q", s.addr))
	}
	if v := strings.TrimSpace(getenv("OTR_PUBLIC_URL")); v != "" {
		u, err := parseAddress(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("OTR_PUBLIC_URL %w", err))
		}
		s.publicURL = u
	}
	flag := func(name string) bool {
		d := getenv(name)
		if d == "" {
			return false
		}
		on, err := strconv.ParseBool(d)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be true or false, not %q", name, d))
		}
		return on
	}
	s.demo = flag("OTR_DEMO")
	s.allowPrivate = flag("OTR_ALLOW_PRIVATE")
	if v := strings.TrimSpace(getenv("OTR_PROXY")); v != "" {
		u, err := outbound.ParseProxy(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("OTR_PROXY %w", err))
		}
		s.proxy = u
	}
	s.backups = 7
	if v := strings.TrimSpace(getenv("OTR_BACKUPS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 365 {
			errs = append(errs, fmt.Errorf("OTR_BACKUPS must be how many daily backups to keep, 0 to 365, not %q", v))
		}
		s.backups = n
	}
	s.setupCode = strings.TrimSpace(getenv("OTR_SETUP_CODE"))
	if n := len(strings.NewReplacer("-", "", " ", "").Replace(s.setupCode)); n > 0 && n < 12 {
		errs = append(errs, errors.New("OTR_SETUP_CODE must have 12 characters or more, besides - and spaces; leave it out to get one in the log"))
	}
	if v := strings.TrimSpace(getenv("OTR_LOG_LEVEL")); v != "" {
		if err := s.logLevel.UnmarshalText([]byte(v)); err != nil {
			errs = append(errs, fmt.Errorf("OTR_LOG_LEVEL must be debug, info, warn or error, not %q", v))
		}
	}
	switch v := strings.ToLower(strings.TrimSpace(getenv("OTR_LOG_FORMAT"))); v {
	case "", "text":
	case "json":
		s.logJSON = true
	default:
		errs = append(errs, fmt.Errorf("OTR_LOG_FORMAT must be text or json, not %q", v))
	}
	s.metricsToken = strings.TrimSpace(getenv("OTR_METRICS_TOKEN"))
	if n := len(s.metricsToken); n > 0 && n < 20 {
		errs = append(errs, errors.New("OTR_METRICS_TOKEN must have 20 characters or more, such as the answer of: openssl rand -hex 24"))
	}
	if v := strings.TrimSpace(getenv("OTR_OTLP_URL")); v != "" {
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			errs = append(errs, errors.New("OTR_OTLP_URL must be the address of an OTLP/HTTP collector, such as http://collector:4318"))
		} else {
			s.otlpURL = u
		}
	}
	if v := strings.TrimSpace(getenv("OTR_OTLP_HEADERS")); v != "" {
		s.otlpHeader = http.Header{}
		for pair := range strings.SplitSeq(v, ",") {
			name, value, ok := strings.Cut(pair, "=")
			if name = strings.TrimSpace(name); !ok || name == "" {
				// The value may be a password: it is not repeated.
				errs = append(errs, errors.New("OTR_OTLP_HEADERS must look like Authorization=Basic abc,X-Scope=read"))
				break
			}
			s.otlpHeader.Set(name, strings.TrimSpace(value))
		}
	}
	storage := bucket.Config{URL: strings.TrimSpace(getenv("OTR_S3_URL")), Bucket: strings.TrimSpace(getenv("OTR_S3_BUCKET")),
		Region: strings.TrimSpace(getenv("OTR_S3_REGION")), KeyID: strings.TrimSpace(getenv("OTR_S3_KEY_ID")), Secret: strings.TrimSpace(getenv("OTR_S3_SECRET"))}
	if storage != (bucket.Config{}) {
		if err := storage.Check(); err != nil {
			errs = append(errs, err)
		} else if !s.demo { // which takes no file
			s.storage = &storage
		}
	}
	sso := oidc.Config{Issuer: strings.TrimSpace(getenv("OTR_OIDC_ISSUER")), ClientID: strings.TrimSpace(getenv("OTR_OIDC_CLIENT_ID")),
		ClientSecret: strings.TrimSpace(getenv("OTR_OIDC_CLIENT_SECRET")), Name: or(strings.TrimSpace(getenv("OTR_OIDC_DISPLAY_NAME")), "SSO"),
		Only: flag("OTR_OIDC_SSO_ONLY")}
	switch {
	case sso.Issuer == "" && sso.ClientID == "" && sso.ClientSecret == "":
	case sso.Issuer == "" || sso.ClientID == "":
		errs = append(errs, errors.New("OTR_OIDC_ISSUER and OTR_OIDC_CLIENT_ID are needed together"))
	default:
		if err := oidc.ValidateIssuer(sso.Issuer); err != nil {
			errs = append(errs, fmt.Errorf("OTR_OIDC_ISSUER %w", err))
		}
		if strings.TrimSpace(getenv("OTR_PUBLIC_URL")) == "" {
			errs = append(errs, errors.New("OTR_OIDC_ISSUER needs OTR_PUBLIC_URL, the address the provider sends you back to"))
		}
		if utf8.RuneCountInString(sso.Name) > 60 {
			errs = append(errs, errors.New("OTR_OIDC_DISPLAY_NAME must have at most 60 characters"))
		}
		if !s.demo { // nobody signs in to the demo
			s.sso = &sso
		}
	}
	return s, errors.Join(errs...)
}

// parseAddress accepts an http or https address with a host and nothing after it but an optional "/".
func parseAddress(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	switch {
	case err != nil:
		return nil, fmt.Errorf("is not an address: %q", raw)
	case u.Scheme != "http" && u.Scheme != "https":
		return nil, fmt.Errorf("must start with https:// or http://, not %q", raw)
	case u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/"):
		return nil, fmt.Errorf("must be only a scheme and a host, such as https://read.example.com, not %q", raw)
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
}
