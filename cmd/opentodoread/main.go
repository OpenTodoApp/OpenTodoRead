// Command opentodoread serves OpenTodo Read: the sources a person follows, fetched, put in order and read in one place.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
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
	default:
		return errors.New("usage: opentodoread [healthcheck | version]")
	}
}

func serve(ctx context.Context, getenv func(string) string) error {
	set, err := readSettings(getenv)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	st, err := store.Open(ctx, set.dataDir)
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
	fetcher := &fetch.Fetcher{Store: st, Client: client, Signer: signer, Log: log, Now: time.Now, Spread: fetch.RandomSpread}
	code := set.setupCode
	if code == "" {
		code = setupCode()
	}
	app := server.New(server.Config{PublicURL: set.publicURL, Demo: set.demo, Version: version, SetupCode: code, Store: st,
		Fetcher: fetcher, Client: client, ModelHTTP: outbound.ForModel("OpenTodoRead/" + version), Signer: signer, App: web.App(),
		Log: log, Now: time.Now})
	fetcher.Added = app.Added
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
	log.Info("ready", "address", set.publicURL.String(), "listening", listener.Addr().String(), "demo", set.demo)
	if has, err := st.HasUsers(ctx); err != nil {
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

// setupCode is 12 letters and digits that are hard to mix up, in three groups.
func setupCode() string {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	var out []byte
	for i, c := range b {
		if i > 0 && i%4 == 0 {
			out = append(out, '-')
		}
		out = append(out, alphabet[int(c)%len(alphabet)])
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
