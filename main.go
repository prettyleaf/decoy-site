// Command decoy-site serves the public site of a small, invite-only
// package mirror: pages, docs, a status page, sign-in, an API and the
// registry endpoints, all answering like a real service. It keeps no
// accounts and stores nothing.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(0)
	cfg, err := loadConfig(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	srv, err := newServer(cfg)
	if err != nil {
		log.Fatalf("load site: %v", err)
	}
	if len(cfg.Values) < len(placeholderKeys) {
		log.Printf("note: some SITE_* values are unset; CHANGEME_* placeholders stay as they are in the files")
	}

	var ln net.Listener
	if sock, ok := strings.CutPrefix(cfg.Listen, "unix:"); ok {
		os.Remove(sock)
		ln, err = net.Listen("unix", sock)
		if err == nil {
			os.Chmod(sock, 0o660)
		}
	} else {
		ln, err = net.Listen("tcp", cfg.Listen)
	}
	if err != nil {
		log.Fatal(err)
	}

	hs := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(discard{}, "", 0),
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		sh, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(sh)
	}()
	log.Printf("listening on %s", cfg.Listen)
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
