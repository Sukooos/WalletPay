// Package watcher defines the Provider interface for chain data sources.
package watcher

import (
	"context"

	"github.com/Sukooos/walletpay/internal/domain"
)

// Provider abstracts chain data access. MVP uses MockProvider;
// real implementations wrap RPC/API calls.
type Provider interface {
	// GetTransactions returns new transactions to the given addresses
	// since the last known block/cursor.
	GetTransactions(ctx context.Context, network domain.Network, addresses []string) ([]domain.ChainTransaction, error)
}
