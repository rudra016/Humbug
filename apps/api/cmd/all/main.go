// Command all runs the whole backend in one process: it applies migrations,
// then serves the HTTP API and runs the River worker side by side. It suits a
// single free web service (Render); /app/api and /app/worker split them when
// the worker needs its own machine.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/db"
	"github.com/rudra016/humbug/apps/api/internal/httpapi"
	"github.com/rudra016/humbug/apps/api/internal/jobs"
)

func main() {
	if err := run(); err != nil {
		slog.Error("backend stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.DatabaseURLUnpooled == "" {
		return errors.New("DATABASE_URL_UNPOOLED is required: migrations and the worker need the direct connection")
	}
	// Direct connection for migrations and River (LISTEN/NOTIFY doesn't pass
	// Neon's pooler); the pooled one, when set, for API requests.
	direct, err := db.Open(ctx, cfg.DatabaseURLUnpooled)
	if err != nil {
		return err
	}
	defer direct.Close()
	if err := db.Migrate(ctx, direct); err != nil {
		return err
	}
	slog.Info("migrations applied")

	apiPool := direct
	if cfg.DatabaseURL != "" && cfg.DatabaseURL != cfg.DatabaseURLUnpooled {
		if apiPool, err = db.Open(ctx, cfg.DatabaseURL); err != nil {
			return err
		}
		defer apiPool.Close()
	}

	worker, err := river.NewClient(riverpgxv5.New(direct), &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: jobs.Workers(direct, cfg),
		Logger:  slog.Default(),
	})
	if err != nil {
		return err
	}
	if err := worker.Start(ctx); err != nil {
		return err
	}
	slog.Info("worker started")

	if cfg.ClerkSecretKey == "" {
		slog.Warn("CLERK_SECRET_KEY is not set: /v1 routes will answer 503")
	}
	handler, err := httpapi.NewRouter(cfg, apiPool)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", cfg.Addr)
		errc <- srv.ListenAndServe()
	}()

	var serveErr error
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			serveErr = err
		}
	case <-ctx.Done():
	}
	// Stop taking requests, then let running jobs finish or hand them back.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	return errors.Join(serveErr, srv.Shutdown(shutdownCtx), worker.Stop(shutdownCtx))
}
