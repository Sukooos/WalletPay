package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// ──────────────────────────────────────────────────────────
// Deposit Address (Address Pool)
// ──────────────────────────────────────────────────────────

// AddressStatus represents the lifecycle of a deposit address.
type AddressStatus string

const (
	AddressAvailable AddressStatus = "AVAILABLE"
	AddressReserved  AddressStatus = "RESERVED"
	AddressRetired   AddressStatus = "RETIRED"
)

// DepositAddress is a merchant-owned address in the pool.
type DepositAddress struct {
	ID         string        `json:"id"`
	MerchantID string        `json:"merchant_id"`
	Network    Network       `json:"network"`
	Address    string        `json:"address"`
	Status     AddressStatus `json:"status"`
	ChargeID   *string       `json:"charge_id,omitempty"` // set when RESERVED
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

// ──────────────────────────────────────────────────────────
// Chain Transaction
// ──────────────────────────────────────────────────────────

// ChainTransaction represents an on-chain transfer detected by the watcher.
type ChainTransaction struct {
	ID            string          `json:"id"`
	Network       Network         `json:"network"`
	TxHash        string          `json:"tx_hash"`
	FromAddress   string          `json:"from_address"`
	ToAddress     string          `json:"to_address"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      CryptoCurrency  `json:"currency"`
	Confirmations int             `json:"confirmations"`
	DetectedAt    time.Time       `json:"detected_at"`
	CreatedAt     time.Time       `json:"created_at"`
}

// ChargeTransaction maps a charge to one or more chain transactions.
type ChargeTransaction struct {
	ID            string    `json:"id"`
	ChargeID      string    `json:"charge_id"`
	TransactionID string    `json:"transaction_id"`
	CreatedAt     time.Time `json:"created_at"`
}
