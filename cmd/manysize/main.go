// Manysize recibe imágenes, crea los tamaños que diga la configuración, los
// guarda en S3 y los sirve.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jrav-dev/manysize/internal/config"
	"github.com/jrav-dev/manysize/internal/imaging"
	"github.com/jrav-dev/manysize/internal/server"
	"github.com/jrav-dev/manysize/internal/storage"
)

const defaultConfigPath = "/etc/manysize/config.json"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Manysize no puede arrancar:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	env, envErr := config.LoadEnv(os.Getenv)
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = defaultConfigPath
	}
	images, imagesErr := config.LoadImages(path)
	if err := errors.Join(envErr, imagesErr); err != nil {
		return err
	}

	store := storage.New(env.S3)
	if err := waitForStorage(ctx, store, log); err != nil {
		return fmt.Errorf("el almacenamiento S3 no está disponible: %w", err)
	}

	if err := imaging.Startup(); err != nil {
		return fmt.Errorf("libvips: %w", err)
	}
	defer imaging.Shutdown()
	if err := imaging.CheckFormats(images); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              env.Addr,
		Handler:           server.New(images, store, env.APIKey, env.PublicURL, log),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("Manysize en marcha", "addr", env.Addr, "tipos", len(images.Types))

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// Deja terminar las subidas en curso.
	log.Info("parando")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// waitForStorage da tiempo a que arranque el S3 que se levanta a la vez. Si el
// bucket no existe, falla ya: esperar no lo arregla.
func waitForStorage(ctx context.Context, store *storage.S3, log *slog.Logger) error {
	var err error
	for range 10 {
		attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
		err = store.Check(attempt)
		cancel()
		if err == nil || errors.Is(err, storage.ErrNotFound) {
			return err
		}
		log.Info("esperando al almacenamiento")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return err
}
