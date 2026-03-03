package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Sukooos/walletpay/internal/config"
	"github.com/Sukooos/walletpay/internal/handler"
	"github.com/Sukooos/walletpay/internal/middleware"
	"github.com/Sukooos/walletpay/internal/repository"
	"github.com/Sukooos/walletpay/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// ── Logger ──────────────────────────────────────────────
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel(),
	}))
	slog.SetDefault(logger)

	// ── Postgres ────────────────────────────────────────────
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	// ── Redis ───────────────────────────────────────────────
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	defer rdb.Close()

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("failed to ping redis", "error", err)
		os.Exit(1)
	}

	// ── Repositories ────────────────────────────────────────
	merchantRepo := repository.NewMerchantRepository(pool)
	chargeRepo := repository.NewChargeRepository(pool)
	addressRepo := repository.NewAddressRepository(pool)
	outboxRepo := repository.NewOutboxRepository(pool)
	idempotencyRepo := repository.NewIdempotencyRepository(rdb)

	// ── Services ────────────────────────────────────────────
	chargeSvc := service.NewChargeService(chargeRepo, addressRepo, outboxRepo, idempotencyRepo)
	_ = merchantRepo // used by auth middleware

	// ── Router ──────────────────────────────────────────────
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.Logger(logger))
	r.Use(middleware.Recoverer)
	r.Use(chiMiddleware.Timeout(30 * time.Second))

	// Health
	r.Get("/health", handler.Health(pool, rdb))

	// API v1
	r.Route("/v1", func(r chi.Router) {
		r.Use(middleware.Authenticate(merchantRepo))

		r.Route("/charges", func(r chi.Router) {
			r.With(middleware.Idempotency(idempotencyRepo)).Post("/", handler.CreateCharge(chargeSvc))
			r.Get("/", handler.ListCharges(chargeSvc))
			r.Get("/{chargeID}", handler.GetCharge(chargeSvc))
		})

		r.Get("/reports/summary", handler.ReportSummary(chargeSvc))
	})

	// ── Server ──────────────────────────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.APIPort),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	errCh := make(chan error, 1)
	go func() {
		slog.Info("API server starting", "port", cfg.APIPort)
		errCh <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		slog.Info("shutting down", "signal", sig)
	case err := <-errCh:
		slog.Error("server error", "error", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced shutdown", "error", err)
	}

	slog.Info("server stopped")
}
