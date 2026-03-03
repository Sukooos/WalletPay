package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/Sukooos/walletpay/internal/domain"
)

// ChargeRepository handles charge persistence.
type ChargeRepository struct {
	pool *pgxpool.Pool
}

func NewChargeRepository(pool *pgxpool.Pool) *ChargeRepository {
	return &ChargeRepository{pool: pool}
}

// Insert creates a new charge. Used inside a transaction.
func (r *ChargeRepository) Insert(ctx context.Context, tx pgx.Tx, c *domain.Charge) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO charges
		 (id, merchant_id, external_id, status, amount, fiat_currency, crypto_currency,
		  network, deposit_address, received_amount, customer_email, metadata, expires_at, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		c.ID, c.MerchantID, c.ExternalID, c.Status, c.Amount, c.FiatCurrency,
		c.CryptoCurrency, c.Network, c.DepositAddress, c.ReceivedAmount,
		c.CustomerEmail, c.Metadata, c.ExpiresAt, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

// GetByID retrieves a charge by ID, scoped to merchant.
func (r *ChargeRepository) GetByID(ctx context.Context, merchantID, chargeID string) (*domain.Charge, error) {
	c := &domain.Charge{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, merchant_id, external_id, status, amount, fiat_currency,
		        crypto_currency, network, deposit_address, received_amount,
		        customer_email, metadata, expires_at, paid_at, created_at, updated_at
		 FROM charges
		 WHERE id = $1 AND merchant_id = $2`,
		chargeID, merchantID,
	).Scan(
		&c.ID, &c.MerchantID, &c.ExternalID, &c.Status, &c.Amount, &c.FiatCurrency,
		&c.CryptoCurrency, &c.Network, &c.DepositAddress, &c.ReceivedAmount,
		&c.CustomerEmail, &c.Metadata, &c.ExpiresAt, &c.PaidAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return c, err
}

// List retrieves charges for a merchant with optional status filter and pagination.
func (r *ChargeRepository) List(ctx context.Context, merchantID string, status domain.ChargeStatus, limit, offset int) ([]*domain.Charge, int, error) {
	// Count total
	var total int
	countQuery := `SELECT count(*) FROM charges WHERE merchant_id = $1`
	args := []interface{}{merchantID}

	if status != "" {
		countQuery += ` AND status = $2`
		args = append(args, status)
	}
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Fetch page
	query := `SELECT id, merchant_id, external_id, status, amount, fiat_currency,
	                 crypto_currency, network, deposit_address, received_amount,
	                 customer_email, metadata, expires_at, paid_at, created_at, updated_at
	          FROM charges
	          WHERE merchant_id = $1`
	fetchArgs := []interface{}{merchantID}

	if status != "" {
		query += ` AND status = $2`
		fetchArgs = append(fetchArgs, status)
	}
	query += ` ORDER BY created_at DESC LIMIT $` + itoa(len(fetchArgs)+1) + ` OFFSET $` + itoa(len(fetchArgs)+2)
	fetchArgs = append(fetchArgs, limit, offset)

	rows, err := r.pool.Query(ctx, query, fetchArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var charges []*domain.Charge
	for rows.Next() {
		c := &domain.Charge{}
		if err := rows.Scan(
			&c.ID, &c.MerchantID, &c.ExternalID, &c.Status, &c.Amount, &c.FiatCurrency,
			&c.CryptoCurrency, &c.Network, &c.DepositAddress, &c.ReceivedAmount,
			&c.CustomerEmail, &c.Metadata, &c.ExpiresAt, &c.PaidAt, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		charges = append(charges, c)
	}
	return charges, total, rows.Err()
}

// UpdateStatus updates a charge status (with optional received amount and paid_at).
func (r *ChargeRepository) UpdateStatus(ctx context.Context, tx pgx.Tx, chargeID string, status domain.ChargeStatus, received decimal.Decimal, paidAt *time.Time) error {
	_, err := tx.Exec(ctx,
		`UPDATE charges
		 SET status = $1, received_amount = $2, paid_at = $3, updated_at = now()
		 WHERE id = $4`,
		status, received, paidAt, chargeID,
	)
	return err
}

// BeginTx starts a new database transaction.
func (r *ChargeRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func itoa(i int) string {
	return string(rune('0' + i))
}
