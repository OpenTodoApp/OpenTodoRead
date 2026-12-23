package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestSettingsDefaults(t *testing.T) {
	s, err := readSettings(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if s.dataDir != "/data" || s.addr != ":8080" || s.demo || s.publicURL != nil || s.backups != 7 {
		t.Fatalf("defaults: %+v", s)
	}
}

func TestSettingsNamesEveryWrongOne(t *testing.T) {
	_, err := readSettings(env(map[string]string{"OTR_ADDR": "8080", "OTR_PUBLIC_URL": "read.example.com/x", "OTR_DEMO": "maybe", "OTR_BACKUPS": "-1",
		"OTR_LOG_LEVEL": "loud", "OTR_LOG_FORMAT": "xml", "OTR_METRICS_TOKEN": "short", "OTR_OTLP_URL": "collector:4318", "OTR_OTLP_HEADERS": "s3cret", "OTR_PROXY": "ftp://me:s3cret@proxy"}))
	if err == nil {
		t.Fatal("no error")
	}
	for _, name := range []string{"OTR_ADDR", "OTR_DEMO", "OTR_BACKUPS", "OTR_LOG_LEVEL", "OTR_LOG_FORMAT", "OTR_METRICS_TOKEN", "OTR_OTLP_URL", "OTR_OTLP_HEADERS", "OTR_PROXY"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s is not named in %q", name, err)
		}
	}
}

func TestSettingsForWatching(t *testing.T) {
	s, err := readSettings(env(map[string]string{"OTR_LOG_LEVEL": "debug", "OTR_LOG_FORMAT": "json", "OTR_METRICS_TOKEN": "0123456789abcdef0123",
		"OTR_OTLP_URL": "http://collector:4318", "OTR_OTLP_HEADERS": "Authorization=Basic a=b, X-Scope=read"}))
	if err != nil {
		t.Fatal(err)
	}
	if s.otlpURL.Host != "collector:4318" || s.otlpHeader.Get("Authorization") != "Basic a=b" || s.otlpHeader.Get("X-Scope") != "read" {
		t.Errorf("otlp: %+v", s)
	}
	var out strings.Builder
	logger(s, &out).Debug("request", "status", 200)
	if !strings.Contains(out.String(), `"msg":"request","status":200`) {
		t.Errorf("log: %s", out.String())
	}
	if _, err := readSettings(env(map[string]string{"OTR_OTLP_HEADERS": "s3cret"})); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("the header's value is in the error: %v", err)
	}
}

func TestSettingsProxy(t *testing.T) {
	for _, good := range []string{"http://proxy:3128", "https://proxy", "socks5://me:pw@10.0.0.2:1080", "socks5h://proxy:1080/"} {
		if s, err := readSettings(env(map[string]string{"OTR_PROXY": good})); err != nil || s.proxy == nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{"proxy:3128", "ftp://me:s3cret@proxy", "http://", "http://me:s3cret@proxy/path", "http://me:s3cret@pro xy"} {
		if _, err := readSettings(env(map[string]string{"OTR_PROXY": bad})); err == nil || strings.Contains(err.Error(), "s3cret") {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestSettingsPublicAddress(t *testing.T) {
	s, err := readSettings(env(map[string]string{"OTR_PUBLIC_URL": "https://demo-read.open-todo.app/", "OTR_DEMO": "true"}))
	if err != nil {
		t.Fatal(err)
	}
	if s.publicURL.String() != "https://demo-read.open-todo.app" || !s.demo {
		t.Fatalf("got %+v", s)
	}
	for _, bad := range []string{"ftp://x", "https://", "https://a/b", "https://u@a", "https://a?x=1"} {
		if _, err := parseAddress(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestUsage(t *testing.T) {
	if err := run(t.Context(), []string{"nope"}, env(nil)); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("got %v", err)
	}
}

func TestBackupAndRestoreCommands(t *testing.T) {
	data := t.TempDir()
	e := env(map[string]string{"OTR_DATA_DIR": data})
	if err := run(t.Context(), []string{"backup"}, e); err != nil {
		t.Fatal(err)
	}
	archives, _ := filepath.Glob(filepath.Join(data, "backups", "read-*.tar.gz"))
	if len(archives) != 1 {
		t.Fatalf("archives %v", archives)
	}
	if err := run(t.Context(), []string{"restore", archives[0]}, e); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"restore", filepath.Join(data, "nothing.tar.gz")}, e); err == nil {
		t.Fatal("restored nothing")
	}
}

func TestSetupCode(t *testing.T) {
	seen := map[rune]int{}
	for range 2000 {
		code := setupCode()
		if len(code) != 14 || code[4] != '-' || code[9] != '-' {
			t.Fatalf("code %q", code)
		}
		for _, r := range strings.ReplaceAll(code, "-", "") {
			seen[r]++
		}
	}
	if len(seen) != 31 {
		t.Fatalf("%d letters used, want 31", len(seen))
	}
}
