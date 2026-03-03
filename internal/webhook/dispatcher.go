package webhook

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/hibiken/asynq"
	"github.com/oklog/ulid/v2"

	"github.com/Sukooos/walletpay/internal/config"
	"github.com/Sukooos/walletpay/internal/domain"
	"github.com/Sukooos/walletpay/internal/repository"
)

const (
	TypeWebhookDeliver = "webhook:deliver"
	TypeOutboxProcess  = "outbox:process"
)

// Dispatcher reads outbox events and delivers webhooks.
type Dispatcher struct {
	cfg        *config.Config
	outbox     *repository.OutboxRepository
	deliveries *repository.WebhookDeliveryRepository
	client     *http.Client
}

func NewDispatcher(
	cfg *config.Config,
	outbox *repository.OutboxRepository,
	deliveries *repository.WebhookDeliveryRepository,
) *Dispatcher {
	return &Dispatcher{
		cfg:        cfg,
		outbox:     outbox,
		deliveries: deliveries,
		client: &http.Client{
			Timeout: time.Duration(cfg.WebhookTimeoutSec) * time.Second,
		},
	}
}

// HandleOutboxProcess reads pending outbox events and enqueues deliveries.
func (d *Dispatcher) HandleOutboxProcess(ctx context.Context, task *asynq.Task) error {
	events, err := d.outbox.FetchUnpublished(ctx, 50)
	if err != nil {
		return fmt.Errorf("fetch outbox: %w", err)
	}

	for _, evt := range events {
		slog.Info("processing outbox event",
			"event_id", evt.ID,
			"type", evt.EventType,
			"charge_id", evt.ChargeID,
		)

		// In a full implementation, look up the merchant's webhook URL
		// and enqueue a TypeWebhookDeliver task per event.
		_ = d.outbox.MarkPublished(ctx, evt.ID)
	}

	return nil
}

// HandleDeliver attempts to deliver a single webhook.
func (d *Dispatcher) HandleDeliver(ctx context.Context, task *asynq.Task) error {
	// Deserialize event from task payload.
	// In a full implementation:
	// 1. Get event data from payload
	// 2. Look up merchant webhook URL + signing secret
	// 3. Sign the payload
	// 4. POST to merchant
	// 5. Record delivery attempt
	// 6. If failed, schedule retry

	slog.Info("webhook deliver task executed")
	return nil
}

// Deliver sends a signed webhook to a URL and records the result.
func (d *Dispatcher) Deliver(ctx context.Context, url, signingSecret string, event *domain.OutboxEvent, attempt int) error {
	body := []byte(event.Payload)
	timestamp := time.Now().Unix()
	sig := Sign(signingSecret, timestamp, body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-WalletPay-Event-Id", event.ID)
	req.Header.Set("X-WalletPay-Timestamp", fmt.Sprintf("%d", timestamp))
	req.Header.Set("X-WalletPay-Signature", FormatSignatureHeader(sig))

	resp, err := d.client.Do(req)

	delivery := &domain.WebhookDelivery{
		ID:            "dlv_" + ulid.Make().String(),
		OutboxEventID: event.ID,
		MerchantID:    event.MerchantID,
		URL:           url,
		RequestBody:   string(body),
		Attempt:       attempt,
		CreatedAt:     time.Now().UTC(),
	}

	if err != nil {
		delivery.ResponseStatus = 0
		delivery.ResponseBody = err.Error()
		delivery.Success = false
		nextRetry := time.Now().Add(RetryBackoff(attempt))
		delivery.NextRetryAt = &nextRetry
	} else {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		delivery.ResponseStatus = resp.StatusCode
		delivery.ResponseBody = string(respBody)
		delivery.Success = resp.StatusCode >= 200 && resp.StatusCode < 300

		if !delivery.Success && attempt < d.cfg.WebhookMaxRetries {
			nextRetry := time.Now().Add(RetryBackoff(attempt))
			delivery.NextRetryAt = &nextRetry
		}
	}

	if insertErr := d.deliveries.Insert(ctx, delivery); insertErr != nil {
		slog.Error("failed to record webhook delivery", "error", insertErr)
	}

	return nil
}
