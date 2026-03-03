package domain

import "time"

// ──────────────────────────────────────────────────────────
// Merchant & API Key
// ──────────────────────────────────────────────────────────

// Merchant represents a registered merchant.
type Merchant struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	WebhookURL string    `json:"webhook_url"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// APIKey represents a merchant's API credentials.
type APIKey struct {
	ID         string     `json:"id"`
	MerchantID string     `json:"merchant_id"`
	KeyHash    string     `json:"-"` // stored hashed, never exposed
	Prefix     string     `json:"prefix"`
	IsActive   bool       `json:"is_active"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// MerchantWebhook holds webhook configuration per merchant.
type MerchantWebhook struct {
	ID            string    `json:"id"`
	MerchantID    string    `json:"merchant_id"`
	URL           string    `json:"url"`
	SigningSecret string    `json:"-"` // never exposed in API
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}
