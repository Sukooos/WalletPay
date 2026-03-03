// Package domain defines the core business types, enums, and errors for WalletPay.
package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// ──────────────────────────────────────────────────────────
// Charge
// ──────────────────────────────────────────────────────────

// ChargeStatus represents the lifecycle state of a charge.
type ChargeStatus string

const (
	ChargeStatusPending     ChargeStatus = "PENDING"
	ChargeStatusDetected    ChargeStatus = "DETECTED"
	ChargeStatusConfirmed   ChargeStatus = "CONFIRMED"
	ChargeStatusPaid        ChargeStatus = "PAID"
	ChargeStatusExpired     ChargeStatus = "EXPIRED"
	ChargeStatusUnderpaid   ChargeStatus = "UNDERPAID"
	ChargeStatusOverpaid    ChargeStatus = "OVERPAID"
	ChargeStatusLatePayment ChargeStatus = "LATE_PAYMENT"
)

// Charge represents a payment request from a merchant.
type Charge struct {
	ID             string          `json:"id"`
	MerchantID     string          `json:"merchant_id"`
	ExternalID     string          `json:"external_id"`
	Status         ChargeStatus    `json:"status"`
	Amount         decimal.Decimal `json:"amount"`
	FiatCurrency   string          `json:"fiat_currency,omitempty"`
	CryptoCurrency CryptoCurrency  `json:"crypto_currency"`
	Network        Network         `json:"network"`
	DepositAddress string          `json:"deposit_address,omitempty"`
	ReceivedAmount decimal.Decimal `json:"received_amount"`
	CustomerEmail  string          `json:"customer_email,omitempty"`
	Metadata       JSON            `json:"metadata,omitempty"`
	ExpiresAt      time.Time       `json:"expires_at"`
	PaidAt         *time.Time      `json:"paid_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CreateChargeRequest is the input for creating a new charge.
type CreateChargeRequest struct {
	ExternalID     string          `json:"external_id" validate:"required,max=255"`
	Amount         decimal.Decimal `json:"amount" validate:"required"`
	FiatCurrency   string          `json:"fiat_currency,omitempty"`
	CryptoCurrency CryptoCurrency  `json:"crypto_currency" validate:"required"`
	Network        Network         `json:"network" validate:"required"`
	ExpiresIn      int             `json:"expires_in" validate:"required,min=60,max=86400"` // seconds
	Customer       *CustomerInfo   `json:"customer,omitempty"`
	Metadata       JSON            `json:"metadata,omitempty"`
}

// CustomerInfo holds optional customer details.
type CustomerInfo struct {
	Email string `json:"email,omitempty"`
}

// ChargeResponse is the API response for a charge.
type ChargeResponse struct {
	ID        string         `json:"id"`
	Status    ChargeStatus   `json:"status"`
	Payment   *PaymentDetail `json:"payment"`
	CreatedAt time.Time      `json:"created_at"`
}

// PaymentDetail contains deposit info returned to the merchant.
type PaymentDetail struct {
	Address        string          `json:"address"`
	Amount         decimal.Decimal `json:"amount"`
	CryptoCurrency CryptoCurrency  `json:"crypto_currency"`
	Network        Network         `json:"network"`
	ExpiresAt      time.Time       `json:"expires_at"`
}
