package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sukooos/walletpay/internal/domain"
)

// OutboxRepository handles outbox event persistence.
type OutboxRepository struct {
	pool *pgxpool.Pool
}

func NewOutboxRepository(pool *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{pool: pool}
}

// Insert writes an outbox event inside a transaction.
func (r *OutboxRepository) Insert(ctx context.Context, tx pgx.Tx, evt *domain.OutboxEvent) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO outbox_events
		 (id, event_type, payload, charge_id, merchant_id, published, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		evt.ID, evt.EventType, evt.Payload, evt.ChargeID, evt.MerchantID, false, evt.CreatedAt,
	)
	return err
}

// FetchUnpublished retrieves up to `limit` unpublished outbox events.
func (r *OutboxRepository) FetchUnpublished(ctx context.Context, limit int) ([]*domain.OutboxEvent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, event_type, payload, charge_id, merchant_id, published, created_at
		 FROM outbox_events
		 WHERE published = false
		 ORDER BY created_at ASC
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domain.OutboxEvent
	for rows.Next() {
		e := &domain.OutboxEvent{}
		if err := rows.Scan(&e.ID, &e.EventType, &e.Payload, &e.ChargeID, &e.MerchantID, &e.Published, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// MarkPublished marks an outbox event as published.
func (r *OutboxRepository) MarkPublished(ctx context.Context, eventID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE outbox_events SET published = true, published_at = now() WHERE id = $1`,
		eventID,
	)
	return err
}
