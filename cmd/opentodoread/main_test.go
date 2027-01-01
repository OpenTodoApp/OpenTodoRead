package main

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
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

func TestSettingsProvider(t *testing.T) {
	whole := map[string]string{"OTR_PUBLIC_URL": "https://read.example.com", "OTR_OIDC_ISSUER": "https://sso.example.com/realms/home", "OTR_OIDC_CLIENT_ID": "read", "OTR_OIDC_CLIENT_SECRET": "s3cret"}
	with := func(name, value string) func(string) string {
		m := maps.Clone(whole)
		m[name] = value
		return env(m)
	}
	s, err := readSettings(env(whole))
	if err != nil || s.sso == nil || s.sso.Name != "SSO" || s.sso.Only || s.sso.ClientSecret != "s3cret" {
		t.Fatalf("%+v %v", s.sso, err)
	}
	if s, err := readSettings(with("OTR_OIDC_SSO_ONLY", "true")); err != nil || !s.sso.Only {
		t.Errorf("only: %v", err)
	}
	if s, err := readSettings(with("OTR_DEMO", "true")); err != nil || s.sso != nil {
		t.Errorf("the demo has a provider: %v", err)
	}
	if s, err := readSettings(env(map[string]string{"OTR_OIDC_SSO_ONLY": "true"})); err != nil || s.sso != nil {
		t.Errorf("without a provider: %v", err)
	}
	for name, value := range map[string]string{"OTR_PUBLIC_URL": " ", "OTR_OIDC_CLIENT_ID": "", "OTR_OIDC_ISSUER": "http://sso.example.com", "OTR_OIDC_SSO_ONLY": "maybe",
		"OTR_OIDC_DISPLAY_NAME": strings.Repeat("x", 61)} {
		if _, err := readSettings(with(name, value)); err == nil || !strings.Contains(err.Error(), name) || strings.Contains(err.Error(), "s3cret") {
			t.Errorf("%s=%s: %v", name, value, err)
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

func TestResetPassword(t *testing.T) {
	ctx := t.Context()
	data := t.TempDir()
	e := env(map[string]string{"OTR_DATA_DIR": data})
	var out strings.Builder
	if err := resetPassword(ctx, e, &out); err == nil || !strings.Contains(err.Error(), "no account yet") || out.Len() != 0 {
		t.Fatalf("without an owner: %v, %q", err, out.String())
	}

	// The store stays open, as a running server's does.
	st, err := store.Open(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if _, err := st.SetOwner(ctx, "a@example.com", "A", "a forgotten password", time.Now()); err != nil {
		t.Fatal(err)
	}
	session, err := st.StartSession(ctx, "a phone", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := resetPassword(ctx, env(map[string]string{"OTR_DATA_DIR": data, "OTR_DEMO": "true"}), &out); err == nil || out.Len() != 0 {
		t.Fatalf("on the demo: %v, %q", err, out.String())
	}
	if _, err := st.Session(ctx, session, time.Now()); err != nil {
		t.Fatalf("a refused reset signed out: %v", err)
	}

	// The provider may be what does not work any more, and the only way in: the new password is one again.
	kept, err := st.Session(ctx, session, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetIdentity(ctx, store.Identity{Issuer: "https://sso.example.com", Subject: "ada"}, kept); err != nil {
		t.Fatal(err)
	}
	if err := resetPassword(ctx, e, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Identity(ctx); !errors.Is(err, store.ErrNotFound) || !strings.Contains(out.String(), "disconnected") {
		t.Errorf("the provider is still connected: %v, %q", err, out.String())
	}
	found := regexp.MustCompile(`(?m)^New password: ((?:[A-Z2-9]{4}-){4}[A-Z2-9]{4})$`).FindStringSubmatch(out.String())
	if found == nil {
		t.Fatalf("printed %q", out.String())
	}
	if !strings.Contains(out.String(), "Email address: a@example.com\n") {
		t.Errorf("the address to sign in with is not in %q", out.String())
	}
	if _, err := st.SignIn(ctx, "a@example.com", found[1]); err != nil {
		t.Errorf("the new password: %v", err)
	}
	if _, err := st.SignIn(ctx, "a@example.com", "a forgotten password"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the old password: %v", err)
	}
	if _, err := st.Session(ctx, session, time.Now()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a device is still signed in: %v", err)
	}

	// Chosen in the environment, it is set and never said.
	chosen := func(password string) (string, error) {
		var out strings.Builder
		err := resetPassword(ctx, env(map[string]string{"OTR_DATA_DIR": data, "OTR_NEW_PASSWORD": password}), &out)
		return out.String(), err
	}
	if said, err := chosen("too short"); err == nil || strings.Contains(err.Error()+said, "too short") {
		t.Errorf("a short password: %v, %q", err, said)
	}
	if _, err := st.SignIn(ctx, "a@example.com", found[1]); err != nil {
		t.Errorf("a refused password changed it: %v", err)
	}
	if said, err := chosen("chosen by hand"); err != nil || said == "" || strings.Contains(said, "chosen by hand") {
		t.Errorf("a chosen password: %v, %q", err, said)
	}
	if _, err := st.SignIn(ctx, "a@example.com", "chosen by hand"); err != nil {
		t.Errorf("the chosen password: %v", err)
	}

	if err := run(ctx, []string{"reset-password", "my own"}, e); err == nil || strings.Contains(err.Error(), "my own") {
		t.Errorf("a password as an argument: %v", err)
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

// Shared hosting may have no /proc, which is where Linux says what program is running.
func TestItselfWithoutProc(t *testing.T) {
	gone := func() (string, error) { return "", errors.New("readlink /proc/self/exe: no such file or directory") }
	dir := t.TempDir()
	program := filepath.Join(dir, "opentodoread")
	if err := os.WriteFile(program, nil, 0o700); err != nil { // #nosec G306 -- it must be a program
		t.Fatal(err)
	}
	t.Chdir(dir)
	t.Setenv("PATH", dir)
	for _, started := range []string{program, "./opentodoread", "opentodoread"} {
		if got := itself(gone, started); got != program {
			t.Errorf("started as %q: %q", started, got)
		}
	}
	if got := itself(gone, "elsewhere"); got == "" {
		t.Error("nothing to start: a PDF would be read inside the server")
	}
	if got := itself(func() (string, error) { return "/usr/bin/opentodoread", nil }, "x"); got != "/usr/bin/opentodoread" {
		t.Error(got)
	}
}

func TestSettingsStorage(t *testing.T) {
	all := map[string]string{"OTR_S3_URL": "http://minio:9000", "OTR_S3_BUCKET": "books/read", "OTR_S3_KEY_ID": "id", "OTR_S3_SECRET": "s3cret"}
	s, err := readSettings(env(all))
	if err != nil || s.storage == nil {
		t.Fatalf("%v, %v", s.storage, err)
	}
	if s, err := readSettings(env(nil)); err != nil || s.storage != nil {
		t.Errorf("without variables: %v, %v", s.storage, err)
	}
	for name := range all {
		half := maps.Clone(all)
		delete(half, name)
		if _, err := readSettings(env(half)); err == nil || strings.Contains(err.Error(), "s3cret") {
			t.Errorf("without %s: %v", name, err)
		}
	}
	all["OTR_DEMO"] = "true"
	if s, err := readSettings(env(all)); err != nil || s.storage != nil {
		t.Errorf("on the demo: %v, %v", s.storage, err)
	}
}
