// Command gateway runs the API gateway rate limiter service.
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

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/config"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/httpapi"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/seed"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("gateway exited with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	st := store.NewMemoryStore()
	if !cfg.IsProduction() {
		if err := seed.LoadDevelopmentData(st, time.Now().UTC()); err != nil {
			return err
		}
		logger.Info("loaded synthetic development seed data (see sample-data/)")
	}
	server := httpapi.New(cfg, st, logger)
	httpServer := &http.Server{
		Addr: cfg.Addr(), Handler: server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	logger.Info("api gateway listening",
		"addr", cfg.Addr(), "environment", cfg.Environment, "upstream", cfg.UpstreamURL)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("api gateway stopped cleanly")
	return nil
}
