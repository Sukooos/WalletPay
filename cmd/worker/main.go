package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sukooos/walletpay/internal/config"
	"github.com/Sukooos/walletpay/internal/repository"
	"github.com/Sukooos/walletpay/internal/watcher"
	"github.com/Sukooos/walletpay/internal/webhook"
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

	// ── Asynq server ────────────────────────────────────────
	asynqSrv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr},
		asynq.Config{
			Concurrency: cfg.WorkerConcurrency,
			Queues: map[string]int{
				"critical": 6, // webhook delivery
				"default":  3, // chain watcher
				"low":      1,
			},
			Logger: newAsynqLogger(logger),
		},
	)

	// ── Repositories ────────────────────────────────────────
	chargeRepo := repository.NewChargeRepository(pool)
	addressRepo := repository.NewAddressRepository(pool)
	txRepo := repository.NewTransactionRepository(pool)
	outboxRepo := repository.NewOutboxRepository(pool)
	webhookRepo := repository.NewWebhookDeliveryRepository(pool)

	// ── Workers ─────────────────────────────────────────────
	chainWatcher := watcher.NewChainWatcher(cfg, chargeRepo, addressRepo, txRepo, outboxRepo)
	dispatcher := webhook.NewDispatcher(cfg, outboxRepo, webhookRepo)

	mux := asynq.NewServeMux()
	mux.HandleFunc(watcher.TypeChainPoll, chainWatcher.HandlePoll)
	mux.HandleFunc(webhook.TypeWebhookDeliver, dispatcher.HandleDeliver)

	// ── Scheduler (periodic tasks) ──────────────────────────
	asynqClient := asynq.NewClient(asynq.RedisClientOpt{Addr: cfg.RedisAddr})
	defer asynqClient.Close()

	scheduler := asynq.NewScheduler(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr},
		&asynq.SchedulerOpts{Logger: newAsynqLogger(logger)},
	)

	// Poll chain every 10 seconds
	if _, err := scheduler.Register("@every 10s", asynq.NewTask(watcher.TypeChainPoll, nil)); err != nil {
		slog.Error("failed to register chain poll task", "error", err)
		os.Exit(1)
	}

	// Process outbox every 5 seconds
	if _, err := scheduler.Register("@every 5s", asynq.NewTask(webhook.TypeOutboxProcess, nil)); err != nil {
		slog.Error("failed to register outbox process task", "error", err)
		os.Exit(1)
	}

	mux.HandleFunc(webhook.TypeOutboxProcess, dispatcher.HandleOutboxProcess)

	// ── Start ───────────────────────────────────────────────
	go func() {
		slog.Info("starting scheduler")
		if err := scheduler.Run(); err != nil {
			slog.Error("scheduler error", "error", err)
		}
	}()

	go func() {
		slog.Info("starting worker", "concurrency", cfg.WorkerConcurrency)
		if err := asynqSrv.Run(mux); err != nil {
			slog.Error("worker error", "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	slog.Info("shutting down worker", "signal", sig)

	scheduler.Shutdown()
	asynqSrv.Shutdown()

	slog.Info("worker stopped")
}

// newAsynqLogger adapts slog to asynq's logger interface.
type asynqSlogAdapter struct {
	logger *slog.Logger
}

func newAsynqLogger(l *slog.Logger) *asynqSlogAdapter {
	return &asynqSlogAdapter{logger: l}
}

func (a *asynqSlogAdapter) Debug(args ...interface{}) { a.logger.Debug("asynq", "msg", args) }
func (a *asynqSlogAdapter) Info(args ...interface{})  { a.logger.Info("asynq", "msg", args) }
func (a *asynqSlogAdapter) Warn(args ...interface{})  { a.logger.Warn("asynq", "msg", args) }
func (a *asynqSlogAdapter) Error(args ...interface{}) { a.logger.Error("asynq", "msg", args) }
func (a *asynqSlogAdapter) Fatal(args ...interface{}) { a.logger.Error("asynq:fatal", "msg", args) }
