// Package service implements the core business logic for WalletPay.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/shopspring/decimal"

	"github.com/Sukooos/walletpay/internal/domain"
	"github.com/Sukooos/walletpay/internal/repository"
)

// ChargeService handles charge creation, retrieval, and lifecycle.
type ChargeService struct {
	charges     *repository.ChargeRepository
	addresses   *repository.AddressRepository
	outbox      *repository.OutboxRepository
	idempotency *repository.IdempotencyRepository
}

func NewChargeService(
	charges *repository.ChargeRepository,
	addresses *repository.AddressRepository,
	outbox *repository.OutboxRepository,
	idempotency *repository.IdempotencyRepository,
) *ChargeService {
	return &ChargeService{
		charges:     charges,
		addresses:   addresses,
		outbox:      outbox,
		idempotency: idempotency,
	}
}

// Create creates a new charge with address reservation inside a single transaction.
func (s *ChargeService) Create(ctx context.Context, merchantID, idempotencyKey string, req *domain.CreateChargeRequest) (*domain.ChargeResponse, error) {
	// Validate input
	if err := validateCreateRequest(req); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	chargeID := "ch_" + ulid.Make().String()

	// Begin transaction
	tx, err := s.charges.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Reserve address from pool
	addr, err := s.addresses.ReserveAddress(ctx, tx, merchantID, req.Network, chargeID)
	if err != nil {
		return nil, err
	}

	expiresAt := now.Add(time.Duration(req.ExpiresIn) * time.Second)

	charge := &domain.Charge{
		ID:             chargeID,
		MerchantID:     merchantID,
		ExternalID:     req.ExternalID,
		Status:         domain.ChargeStatusPending,
		Amount:         req.Amount,
		FiatCurrency:   req.FiatCurrency,
		CryptoCurrency: req.CryptoCurrency,
		Network:        req.Network,
		DepositAddress: addr.Address,
		ReceivedAmount: decimal.Zero,
		Metadata:       req.Metadata,
		ExpiresAt:      expiresAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if req.Customer != nil {
		charge.CustomerEmail = req.Customer.Email
	}

	if err := s.charges.Insert(ctx, tx, charge); err != nil {
		return nil, fmt.Errorf("insert charge: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return toChargeResponse(charge), nil
}

// GetByID retrieves a charge by ID.
func (s *ChargeService) GetByID(ctx context.Context, merchantID, chargeID string) (*domain.ChargeResponse, error) {
	charge, err := s.charges.GetByID(ctx, merchantID, chargeID)
	if err != nil {
		return nil, err
	}
	return toChargeResponse(charge), nil
}

// ListChargesParams holds query parameters for listing charges.
type ListChargesParams struct {
	MerchantID string
	Status     domain.ChargeStatus
	Page       int
	Limit      int
}

// List returns paginated charges.
func (s *ChargeService) List(ctx context.Context, params *ListChargesParams) ([]*domain.ChargeResponse, int, error) {
	offset := (params.Page - 1) * params.Limit
	charges, total, err := s.charges.List(ctx, params.MerchantID, params.Status, params.Limit, offset)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]*domain.ChargeResponse, len(charges))
	for i, c := range charges {
		resp[i] = toChargeResponse(c)
	}
	return resp, total, nil
}

// SummaryResult holds aggregated report data.
type SummaryResult struct {
	TotalCharges int             `json:"total_charges"`
	TotalPaid    decimal.Decimal `json:"total_paid"`
	ByStatus     json.RawMessage `json:"by_status"`
}

// Summary returns aggregated charge statistics for a merchant.
func (s *ChargeService) Summary(ctx context.Context, merchantID string) (*SummaryResult, error) {
	// Placeholder — will be backed by an aggregation query.
	return &SummaryResult{}, nil
}

func toChargeResponse(c *domain.Charge) *domain.ChargeResponse {
	return &domain.ChargeResponse{
		ID:     c.ID,
		Status: c.Status,
		Payment: &domain.PaymentDetail{
			Address:        c.DepositAddress,
			Amount:         c.Amount,
			CryptoCurrency: c.CryptoCurrency,
			Network:        c.Network,
			ExpiresAt:      c.ExpiresAt,
		},
		CreatedAt: c.CreatedAt,
	}
}

func validateCreateRequest(req *domain.CreateChargeRequest) error {
	if req.ExternalID == "" {
		return domain.NewValidationError("external_id is required")
	}
	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return domain.NewValidationError("amount must be positive")
	}
	if !req.CryptoCurrency.IsValid() {
		return domain.NewValidationError("unsupported crypto_currency")
	}
	if !req.Network.IsValid() {
		return domain.NewValidationError("unsupported network")
	}
	if req.ExpiresIn < 60 || req.ExpiresIn > 86400 {
		return domain.NewValidationError("expires_in must be between 60 and 86400 seconds")
	}
	return nil
}
