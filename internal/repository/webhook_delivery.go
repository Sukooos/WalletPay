package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sukooos/walletpay/internal/domain"
)

// WebhookDeliveryRepository handles webhook delivery attempt persistence.
type WebhookDeliveryRepository struct {
	pool *pgxpool.Pool
}

func NewWebhookDeliveryRepository(pool *pgxpool.Pool) *WebhookDeliveryRepository {
	return &WebhookDeliveryRepository{pool: pool}
}

// Insert records a webhook delivery attempt.
func (r *WebhookDeliveryRepository) Insert(ctx context.Context, d *domain.WebhookDelivery) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO webhook_deliveries
		 (id, outbox_event_id, merchant_id, url, request_body,
		  response_status, response_body, success, attempt, next_retry_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		d.ID, d.OutboxEventID, d.MerchantID, d.URL, d.RequestBody,
		d.ResponseStatus, d.ResponseBody, d.Success, d.Attempt, d.NextRetryAt, d.CreatedAt,
	)
	return err
}

// GetAttemptCount returns how many delivery attempts exist for an event.
func (r *WebhookDeliveryRepository) GetAttemptCount(ctx context.Context, outboxEventID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM webhook_deliveries WHERE outbox_event_id = $1`,
		outboxEventID,
	).Scan(&count)
	return count, err
}
