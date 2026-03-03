package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sukooos/walletpay/internal/domain"
)

// AddressRepository handles deposit address pool persistence.
type AddressRepository struct {
	pool *pgxpool.Pool
}

func NewAddressRepository(pool *pgxpool.Pool) *AddressRepository {
	return &AddressRepository{pool: pool}
}

// ReserveAddress atomically finds an AVAILABLE address for the given
// merchant+network and marks it RESERVED with the charge ID.
// Returns the reserved address or ErrNoAddressAvailable.
func (r *AddressRepository) ReserveAddress(ctx context.Context, tx pgx.Tx, merchantID string, network domain.Network, chargeID string) (*domain.DepositAddress, error) {
	addr := &domain.DepositAddress{}

	err := tx.QueryRow(ctx,
		`UPDATE deposit_addresses
		 SET status = $1, charge_id = $2, updated_at = now()
		 WHERE id = (
		   SELECT id FROM deposit_addresses
		   WHERE merchant_id = $3
		     AND network = $4
		     AND status = $5
		   ORDER BY created_at ASC
		   LIMIT 1
		   FOR UPDATE SKIP LOCKED
		 )
		 RETURNING id, merchant_id, network, address, status, charge_id, created_at, updated_at`,
		domain.AddressReserved, chargeID, merchantID, network, domain.AddressAvailable,
	).Scan(&addr.ID, &addr.MerchantID, &addr.Network, &addr.Address,
		&addr.Status, &addr.ChargeID, &addr.CreatedAt, &addr.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNoAddressAvailable
	}
	return addr, err
}

// GetByAddress looks up a deposit address by its on-chain address string.
func (r *AddressRepository) GetByAddress(ctx context.Context, network domain.Network, address string) (*domain.DepositAddress, error) {
	addr := &domain.DepositAddress{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, merchant_id, network, address, status, charge_id, created_at, updated_at
		 FROM deposit_addresses
		 WHERE network = $1 AND address = $2`,
		network, address,
	).Scan(&addr.ID, &addr.MerchantID, &addr.Network, &addr.Address,
		&addr.Status, &addr.ChargeID, &addr.CreatedAt, &addr.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return addr, err
}

// ReleaseAddress returns a RESERVED address back to AVAILABLE (e.g., on charge expiry).
func (r *AddressRepository) ReleaseAddress(ctx context.Context, tx pgx.Tx, addressID string) error {
	_, err := tx.Exec(ctx,
		`UPDATE deposit_addresses
		 SET status = $1, charge_id = NULL, updated_at = now()
		 WHERE id = $2 AND status = $3`,
		domain.AddressAvailable, addressID, domain.AddressReserved,
	)
	return err
}
