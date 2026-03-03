// Package watcher implements chain monitoring.
// MVP uses a Mock Chain Provider; real chain adapters are plugged via the Provider interface.
package watcher

import (
	"context"
	"log/slog"

	"github.com/hibiken/asynq"

	"github.com/Sukooos/walletpay/internal/config"
	"github.com/Sukooos/walletpay/internal/repository"
)

const TypeChainPoll = "chain:poll"

// ChainWatcher polls the chain provider for new transactions to watched addresses.
type ChainWatcher struct {
	cfg       *config.Config
	charges   *repository.ChargeRepository
	addresses *repository.AddressRepository
	txs       *repository.TransactionRepository
	outbox    *repository.OutboxRepository
}

func NewChainWatcher(
	cfg *config.Config,
	charges *repository.ChargeRepository,
	addresses *repository.AddressRepository,
	txs *repository.TransactionRepository,
	outbox *repository.OutboxRepository,
) *ChainWatcher {
	return &ChainWatcher{
		cfg:       cfg,
		charges:   charges,
		addresses: addresses,
		txs:       txs,
		outbox:    outbox,
	}
}

// HandlePoll is the asynq handler that polls for new transactions.
func (w *ChainWatcher) HandlePoll(ctx context.Context, task *asynq.Task) error {
	slog.Info("chain watcher poll executed")

	// MVP: In mock mode, transactions are pushed via POST /dev/simulate_tx.
	// The mock provider processes them and the watcher picks up changes
	// from the chain_transactions table.
	//
	// Real implementation would:
	// 1. Query the chain provider for new blocks/txs
	// 2. Filter for watched addresses (RESERVED deposit_addresses)
	// 3. Insert chain_transactions (dedup by network+tx_hash)
	// 4. Update charge status + write outbox event in one TX
	// 5. Enqueue webhook delivery

	return nil
}
