package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/config"
	"github.com/efzynx/MyPOS/backend/internal/httpapi"
	"github.com/efzynx/MyPOS/backend/internal/postgres"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/efzynx/MyPOS/backend/internal/store"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx := context.Background()

	var repo repository.Repository
	if cfg.DatabaseURL != "" {
		if cfg.TokenSecret == "" {
			logger.Error("MYPOS_TOKEN_SECRET is required when DATABASE_URL is set")
			os.Exit(1)
		}
		postgresRepo, err := postgres.New(ctx, cfg.DatabaseURL)
		if err != nil {
			logger.Error("connect to PostgreSQL failed", "error", err)
			os.Exit(1)
		}
		defer postgresRepo.Close()
		repo = postgresRepo
		logger.Info("using PostgreSQL repository")
	} else {
		if cfg.TokenSecret == "" {
			buf := make([]byte, 32)
			if _, err := rand.Read(buf); err != nil {
				logger.Error("generate development token secret failed", "error", err)
				os.Exit(1)
			}
			cfg.TokenSecret = hex.EncodeToString(buf)
			logger.Warn("MYPOS_TOKEN_SECRET is not set, using an ephemeral development secret")
		}
		repo = store.NewSeeded(cfg.DummyPassword)
		logger.Warn("DATABASE_URL is not set, using in-memory dummy data")
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.New(repo, cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api listening", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("api stopped", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("api shutdown failed", "error", err)
		os.Exit(1)
	}
}
