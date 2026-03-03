package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sukooos/walletpay/internal/domain"
)

// TransactionRepository handles chain transaction persistence.
type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

// Insert stores a new chain transaction. The unique constraint on
// (network, tx_hash) provides deduplication.
func (r *TransactionRepository) Insert(ctx context.Context, tx pgx.Tx, ct *domain.ChainTransaction) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO chain_transactions
		 (id, network, tx_hash, from_address, to_address, amount, currency,
		  confirmations, detected_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		 ON CONFLICT (network, tx_hash) DO NOTHING`,
		ct.ID, ct.Network, ct.TxHash, ct.FromAddress, ct.ToAddress,
		ct.Amount, ct.Currency, ct.Confirmations, ct.DetectedAt, ct.CreatedAt,
	)
	return err
}

// LinkToCharge creates a charge_transaction mapping.
func (r *TransactionRepository) LinkToCharge(ctx context.Context, tx pgx.Tx, ct *domain.ChargeTransaction) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO charge_transactions (id, charge_id, transaction_id, created_at)
		 VALUES ($1,$2,$3,$4)
		 ON CONFLICT DO NOTHING`,
		ct.ID, ct.ChargeID, ct.TransactionID, ct.CreatedAt,
	)
	return err
}

// Exists checks if a chain transaction already exists (for dedup).
func (r *TransactionRepository) Exists(ctx context.Context, network domain.Network, txHash string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM chain_transactions WHERE network = $1 AND tx_hash = $2)`,
		network, txHash,
	).Scan(&exists)
	return exists, err
}
