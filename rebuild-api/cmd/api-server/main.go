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

	"github.com/HarmonyWay/rebuild-api/internal/auth"
	"github.com/HarmonyWay/rebuild-api/internal/config"
	"github.com/HarmonyWay/rebuild-api/internal/db"
	"github.com/HarmonyWay/rebuild-api/internal/httpserver"
	"github.com/HarmonyWay/rebuild-api/internal/logger"
	"github.com/HarmonyWay/rebuild-api/internal/sessions"
	"github.com/HarmonyWay/rebuild-api/internal/users"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api-server:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	log := logger.New(os.Stdout, cfg.IsDevelopment())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	version, err := db.Migrate(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	log.Info("database schema is up to date", "version", version)

	authService, err := auth.NewService(
		users.NewRepository(pool),
		sessions.NewRepository(pool),
		auth.NewTokens(cfg.JWTSecret),
	)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpserver.NewHandler(httpserver.Deps{
			Log:           log,
			Auth:          authService,
			PingDB:        pool.Ping,
			WebAppURL:     cfg.WebAppURL,
			SecureCookies: !cfg.IsDevelopment(),
			TrustProxy:    cfg.TrustProxy,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	log.Info("server started", "addr", cfg.HTTPAddr, "env", cfg.Env)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}
