package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type settings struct {
	publicURL                *url.URL
	dataDir, addr, setupCode string
	demo, allowPrivate       bool
	// backups is how many daily backups to keep; 0 keeps none.
	backups int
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
	public := or(getenv("OTR_PUBLIC_URL"), "http://localhost"+s.addr)
	if u, err := parseAddress(public); err != nil {
		errs = append(errs, fmt.Errorf("OTR_PUBLIC_URL %w", err))
	} else {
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
