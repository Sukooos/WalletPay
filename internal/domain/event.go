package domain

import "time"

// ──────────────────────────────────────────────────────────
// Outbox Event (transactional outbox pattern)
// ──────────────────────────────────────────────────────────

// EventType represents the type of webhook event.
type EventType string

const (
	EventChargeDetected    EventType = "charge.detected"
	EventChargeConfirmed   EventType = "charge.confirmed"
	EventChargePaid        EventType = "charge.paid"
	EventChargeExpired     EventType = "charge.expired"
	EventChargeUnderpaid   EventType = "charge.underpaid"
	EventChargeOverpaid    EventType = "charge.overpaid"
	EventChargeLatePayment EventType = "charge.late_payment"
)

// OutboxEvent is an event written in the same DB transaction as the
// charge status update, guaranteeing at-least-once delivery.
type OutboxEvent struct {
	ID          string     `json:"id"`
	EventType   EventType  `json:"type"`
	Payload     JSON       `json:"payload"`
	ChargeID    string     `json:"charge_id"`
	MerchantID  string     `json:"merchant_id"`
	Published   bool       `json:"published"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ──────────────────────────────────────────────────────────
// Webhook Delivery
// ──────────────────────────────────────────────────────────

// WebhookDelivery records each delivery attempt of an outbox event.
type WebhookDelivery struct {
	ID             string     `json:"id"`
	OutboxEventID  string     `json:"outbox_event_id"`
	MerchantID     string     `json:"merchant_id"`
	URL            string     `json:"url"`
	RequestBody    string     `json:"-"`
	ResponseStatus int        `json:"response_status"`
	ResponseBody   string     `json:"-"`
	Success        bool       `json:"success"`
	Attempt        int        `json:"attempt"`
	NextRetryAt    *time.Time `json:"next_retry_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
