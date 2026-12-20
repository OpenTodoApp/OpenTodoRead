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
	publicURL     *url.URL
	dataDir, addr string
	demo          bool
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
	if d := getenv("OTR_DEMO"); d != "" {
		on, err := strconv.ParseBool(d)
		if err != nil {
			errs = append(errs, fmt.Errorf("OTR_DEMO must be true or false, not %q", d))
		}
		s.demo = on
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
