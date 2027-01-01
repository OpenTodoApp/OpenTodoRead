// Command opentodoread serves OpenTodo Read: the sources a person follows, fetched, put in order and read in one place.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // the image has no time zones of its own; the statistics count the person's days

	"github.com/OpenTodoApp/OpenTodoRead/internal/backup"
	"github.com/OpenTodoApp/OpenTodoRead/internal/bucket"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/document"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/server"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/web"
)

// version is set by the release build with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "opentodoread:", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string) error {
	switch {
	case len(args) == 0:
		return serve(ctx, getenv)
	case len(args) == 1 && args[0] == "healthcheck":
		return healthcheck(ctx, getenv)
	case len(args) == 1 && args[0] == "version":
		fmt.Println(version)
		return nil
	case len(args) == 1 && args[0] == "backup":
		return makeBackup(ctx, getenv)
	case len(args) == 1 && args[0] == "reset-password":
		return resetPassword(ctx, getenv, os.Stdout)
	case len(args) == 1 && args[0] == document.Command: // the server runs itself like this (internal/document/apart.go)
		return document.ServeApart(os.Stdin, os.Stdout)
	case len(args) == 2 && args[0] == "restore":
		return restore(ctx, args[1], getenv)
	default:
		return errors.New("usage: opentodoread [healthcheck | version | backup | restore ARCHIVE | reset-password]")
	}
}

// openStore opens the data folder, with the owner's storage for the originals when they named one.
func openStore(ctx context.Context, set settings) (*store.Store, error) {
	st, err := store.Open(ctx, set.dataDir)
	if err != nil || set.storage == nil {
		return st, err
	}
	place, err := st.OriginalsPlace(ctx)
	if err != nil {
		return nil, errors.Join(err, st.Close())
	}
	st.KeepOriginalsIn(bucket.Open(*set.storage, place, outbound.ForStorage("OpenTodoRead/"+version), time.Now))
	return st, nil
}

func serve(ctx context.Context, getenv func(string) string) error {
	set, err := readSettings(getenv)
	if err != nil {
		return err
	}
	log := logger(set, os.Stderr)
	st, err := openStore(ctx, set)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	key, err := st.Key(ctx, "image_key")
	if err != nil {
		return err
	}
	signer := content.Signer{Key: key}
	client := outbound.New("OpenTodoRead/"+version+" (+https://github.com/OpenTodoApp/OpenTodoRead)", set.allowPrivate)
	if set.proxy != nil {
		client.Through(set.proxy)
	}
	var tracer *observe.Tracer
	if set.otlpURL != nil {
		tracer = &observe.Tracer{URL: set.otlpURL.String(), Header: set.otlpHeader, Client: outbound.ForCollector("OpenTodoRead/" + version),
			Version: version, Log: log, Now: time.Now}
	}
	watch := observe.New(time.Now, tracer)
	fetcher := &fetch.Fetcher{Store: st, Client: client, Signer: signer, Log: log, Now: time.Now, Spread: fetch.RandomSpread, Observe: watch}
	code := set.setupCode
	if code == "" {
		code = setupCode()
	}
	var backups *backup.Backups
	if !set.demo && set.backups > 0 {
		backups = &backup.Backups{Store: st, DataDir: set.dataDir, Keep: set.backups, Version: version}
	}
	var sso *oidc.Provider
	if set.sso != nil {
		sso = oidc.New(*set.sso, outbound.ForSignIn("OpenTodoRead/"+version), time.Now)
	}
	app := server.New(server.Config{Program: itself(os.Executable, os.Args[0]), PublicURL: set.publicURL, Demo: set.demo, Backups: backups, Storage: set.storage != nil, Version: version, SetupCode: code, Store: st,
		Fetcher: fetcher, Client: client, ModelHTTP: outbound.ForModel("OpenTodoRead/" + version), SoundHTTP: outbound.ForSound("OpenTodoRead/" + version), Signer: signer, App: web.App(),
		Log: log, Observe: watch, MetricsToken: set.metricsToken, SSO: sso, Now: time.Now})
	fetcher.Added = app.Added
	if set.demo {
		if err := app.PrepareDemo(ctx); err != nil {
			return err
		}
	}
	srv := &http.Server{
		Handler:           app,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelDebug),
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", set.addr)
	if err != nil {
		return err
	}
	address := "any this server is reached at"
	if set.publicURL != nil {
		address = set.publicURL.String()
	}
	log.Info("ready", "address", address, "listening", listener.Addr().String(), "demo", set.demo, "traces", set.otlpURL != nil, "proxy", set.proxy != nil, "sso", set.sso != nil, "storage", set.storage != nil)
	if has, err := st.HasOwner(ctx); err != nil {
		return err
	} else if !has && !set.demo {
		log.Warn("open the address and make the owner's account with this code", "code", code)
	}
	// The background work ends before the store closes (defers run last first): it is told to stop and waited for.
	work, stopWork := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() {
		stopWork()
		workers.Wait()
	}()
	workers.Go(func() { fetcher.Run(work) })
	workers.Go(func() { app.Run(work) })
	workers.Go(func() { tracer.Run(work) })
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	grace, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(grace)
}

// logger writes the log as the owner asked: text or JSON, from the level they chose.
func logger(set settings, out io.Writer) *slog.Logger {
	options := &slog.HandlerOptions{Level: set.logLevel}
	if set.logJSON {
		return slog.New(slog.NewJSONHandler(out, options))
	}
	return slog.New(slog.NewTextHandler(out, options))
}

// makeBackup makes a backup of the data folder now, beside the daily ones; the server may be running.
func makeBackup(ctx context.Context, getenv func(string) string) error {
	set, err := readSettings(getenv)
	if err != nil {
		return err
	}
	st, err := openStore(ctx, set)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()
	made, err := (&backup.Backups{Store: st, DataDir: set.dataDir, Keep: max(set.backups, 1), Version: version}).Make(ctx, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("%s/%s/%s (%d bytes)\n", set.dataDir, backup.Folder, made.Name, made.Size)
	for _, title := range made.Missing {
		fmt.Printf("Without the original of %q, which is missing or damaged.\n", title)
	}
	return nil
}

// restore replaces the data folder's database and secrets with those of an archive; the server must be stopped.
func restore(ctx context.Context, archive string, getenv func(string) string) error {
	set, err := readSettings(getenv)
	if err != nil {
		return err
	}
	m, missing, err := backup.Restore(ctx, archive, set.dataDir, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Restored the backup of %s (app %s). What it replaced is beside it, named *.before-restore-*. Start the server.\n",
		m.CreatedAt, m.AppVersion)
	if len(missing) > 0 {
		fmt.Printf("Originals of books and documents not found, or damaged: %d. Their text and highlights are there. To put one back, copy the file of that name into %s, or bring the same file in again in the app.\n",
			len(missing), filepath.Join(set.dataDir, store.OriginalsFolder))
		for _, o := range missing {
			fmt.Printf("  %s  %q\n", o.Hash, o.Title)
		}
	}
	return nil
}

// resetPassword gives the owner a new password, for whoever forgot it, and prints it once; the server may be running.
// Reaching the data folder is the proof that the server is theirs. OTR_NEW_PASSWORD chooses the password instead, for a
// host whose terminal cannot be used, and is never printed; an argument would end up in a shell's history.
func resetPassword(ctx context.Context, getenv func(string) string, out io.Writer) error {
	set, err := readSettings(getenv)
	if err != nil {
		return err
	}
	if set.demo {
		return errors.New("nobody signs in to the demo with a password")
	}
	st, err := openStore(ctx, set)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()
	owner, err := st.Owner(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("%s has no account yet: open the server's address to make it", set.dataDir)
	}
	if err != nil {
		return err
	}
	password := getenv("OTR_NEW_PASSWORD")
	said := "The password is now the one in OTR_NEW_PASSWORD. Every device is signed out. Sign in with it, then remove the variable.\n"
	if password == "" {
		password = code(5)
		said = "New password: " + password + "\nEvery device is signed out. Sign in with it, then choose your own in the settings.\n"
	} else if !server.PasswordFits(password) {
		return errors.New("OTR_NEW_PASSWORD must have at least 10 characters")
	}
	// Only the provider may sign in (OTR_OIDC_SSO_ONLY), and it may be what does not work any more: without its identity
	// the password does again.
	if _, err := st.Identity(ctx); err == nil {
		said += "Your provider (OpenID Connect) is disconnected: connect it again in the settings.\n"
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	if err := st.ForgetIdentity(ctx, nil); err != nil {
		return err
	}
	if err := st.SetPassword(ctx, password, nil); err != nil {
		return err
	}
	// Whoever changed the address may have forgotten it too, or have written it wrong.
	_, err = io.WriteString(out, "Email address: "+owner.Email+"\n"+said)
	return err
}

// itself is the server's own program, which it starts again to read a PDF apart. Linux says where it is in /proc, which some
// shared hosting does not have: there it is the name it was started by, looked for as a shell does. When that is not it
// either, everything works but reading PDFs.
func itself(executable func() (string, error), started string) string {
	if program, err := executable(); err == nil {
		return program
	}
	if found, err := exec.LookPath(started); err == nil {
		started = found
	}
	if whole, err := filepath.Abs(started); err == nil {
		return whole
	}
	return started
}

// setupCode is what makes the owner's account on a new server.
func setupCode() string { return code(3) }

// code is groups of four letters and digits that are hard to mix up, almost 20 random bits each.
func code(groups int) string {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	// A byte from 248 up is drawn again, so every letter is as likely (248 is 8 × 31).
	const fair = 256 - 256%len(alphabet)
	var out []byte
	b := make([]byte, 1)
	for n := 0; n < 4*groups; {
		_, _ = rand.Read(b)
		if int(b[0]) >= fair {
			continue
		}
		if n > 0 && n%4 == 0 {
			out = append(out, '-')
		}
		out = append(out, alphabet[int(b[0])%len(alphabet)])
		n++
	}
	return string(out)
}

// healthcheck asks the server in the same container whether it is up; the image has no shell and no curl.
func healthcheck(ctx context.Context, getenv func(string) string) error {
	addr := getenv("OTR_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+port+"/healthz", nil)
	if err != nil {
		return err
	}
	answer, err := http.DefaultClient.Do(r)
	if err != nil {
		return err
	}
	defer func() { _ = answer.Body.Close() }()
	if answer.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answers %s", answer.Status)
	}
	return nil
}
