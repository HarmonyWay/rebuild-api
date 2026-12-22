package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HarmonyWay/rebuild-api.git/internal/httpserver"
	"github.com/HarmonyWay/rebuild-api.git/internal/logger"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("../.env", ".env")
	log := logger.New(os.Getenv("LOG_LEVEL"))
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	// Plan routes stay unavailable until verified auth and durable jobs are wired.
	server := &http.Server{Addr: addr, Handler: httpserver.New(nil, nil), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	log.Info("http server starting", "addr", addr)
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server failed", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("http shutdown failed", "error", err)
			_ = server.Close()
		}
	}
}
