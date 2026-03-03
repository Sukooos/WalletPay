// Package repository implements Postgres-backed data access using pgx.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sukooos/walletpay/internal/domain"
)

// MerchantRepository handles merchant and API key persistence.
type MerchantRepository struct {
	pool *pgxpool.Pool
}

func NewMerchantRepository(pool *pgxpool.Pool) *MerchantRepository {
	return &MerchantRepository{pool: pool}
}

// GetMerchantByAPIKey looks up a merchant by their API key.
// Returns the merchant ID or an error.
func (r *MerchantRepository) GetMerchantByAPIKey(ctx context.Context, apiKey string) (string, error) {
	var merchantID string
	err := r.pool.QueryRow(ctx,
		`SELECT k.merchant_id
		 FROM api_keys k
		 JOIN merchants m ON m.id = k.merchant_id
		 WHERE k.key_hash = digest($1, 'sha256')
		   AND k.is_active = true
		   AND m.is_active = true`,
		apiKey,
	).Scan(&merchantID)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrUnauthorized
	}
	return merchantID, err
}

// GetMerchantByID retrieves a merchant by ID.
func (r *MerchantRepository) GetMerchantByID(ctx context.Context, id string) (*domain.Merchant, error) {
	m := &domain.Merchant{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, webhook_url, is_active, created_at, updated_at
		 FROM merchants WHERE id = $1`,
		id,
	).Scan(&m.ID, &m.Name, &m.WebhookURL, &m.IsActive, &m.CreatedAt, &m.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return m, err
}
