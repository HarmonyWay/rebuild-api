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
	"github.com/HarmonyWay/rebuild-api/internal/checkins"
	"github.com/HarmonyWay/rebuild-api/internal/config"
	"github.com/HarmonyWay/rebuild-api/internal/db"
	"github.com/HarmonyWay/rebuild-api/internal/httpserver"
	"github.com/HarmonyWay/rebuild-api/internal/jobs"
	"github.com/HarmonyWay/rebuild-api/internal/llm"
	"github.com/HarmonyWay/rebuild-api/internal/logger"
	"github.com/HarmonyWay/rebuild-api/internal/metrics"
	"github.com/HarmonyWay/rebuild-api/internal/plans"
	"github.com/HarmonyWay/rebuild-api/internal/questionnaire"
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
	log := logger.New(os.Stdout, cfg.LogLevel)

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

	userRepo := users.NewRepository(pool)
	authService, err := auth.NewService(
		userRepo,
		sessions.NewRepository(pool),
		auth.NewTokens(cfg.JWTSecret),
	)
	if err != nil {
		return err
	}

	llmClient := llm.NewOpenAICompatClient(cfg.LLM.BaseURL, cfg.LLM.APIKey, cfg.LLM.Model, cfg.LLM.Timeout)
	generator := llm.NewPlanGenerator(llmClient, log, cfg.LLM.Model,
		cfg.LLM.Temperature, cfg.LLM.MaxOutputTokens, cfg.LLM.MaxRetries)
	planRepo := plans.NewRepository(pool)
	answers := questionnaire.NewRepository(pool)
	workers := jobs.NewPlanWorkers(planRepo, generator, log, cfg.Plans.Workers)
	planService := plans.NewService(planRepo, answers, cfg.Plans.DailyLimit, workers.Wake)

	// Workers stop after the HTTP server, so no plan is queued after they leave.
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	defer stopWorkers()
	workersDone := make(chan struct{})
	go func() {
		defer close(workersDone)
		workers.Run(workerCtx)
	}()

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpserver.NewHandler(httpserver.Deps{
			Log:           log,
			Auth:          authService,
			Questionnaire: answers,
			Plans:         planService,
			Checkins:      checkins.NewService(checkins.NewRepository(pool), planRepo, userRepo),
			Metrics:       metrics.NewService(metrics.NewRepository(pool), metrics.NewExclusions(cfg.MetricsExclude)),
			AdminUserIDs:  cfg.AdminUserIDs,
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
		stopWorkers()
		<-workersDone
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	shutdownErr := srv.Shutdown(shutdownCtx)
	// Interrupted plans go back to the queue for the next start.
	stopWorkers()
	<-workersDone
	if shutdownErr != nil && !errors.Is(shutdownErr, http.ErrServerClosed) {
		return fmt.Errorf("shutdown: %w", shutdownErr)
	}
	return nil
}
