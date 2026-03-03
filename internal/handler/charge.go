package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Sukooos/walletpay/internal/domain"
	"github.com/Sukooos/walletpay/internal/middleware"
	"github.com/Sukooos/walletpay/internal/service"
)

// CreateCharge returns a handler for POST /v1/charges.
func CreateCharge(svc *service.ChargeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		merchantID := middleware.MerchantIDFromContext(r.Context())

		var req domain.CreateChargeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, domain.NewValidationError("invalid JSON body"))
			return
		}

		idempotencyKey := r.Header.Get("Idempotency-Key")

		charge, err := svc.Create(r.Context(), merchantID, idempotencyKey, &req)
		if err != nil {
			slog.Error("failed to create charge",
				"merchant_id", merchantID,
				"error", err,
			)
			writeError(w, err)
			return
		}

		writeSuccess(w, http.StatusCreated, charge)
	}
}

// GetCharge returns a handler for GET /v1/charges/{chargeID}.
func GetCharge(svc *service.ChargeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		merchantID := middleware.MerchantIDFromContext(r.Context())
		chargeID := chi.URLParam(r, "chargeID")

		charge, err := svc.GetByID(r.Context(), merchantID, chargeID)
		if err != nil {
			writeError(w, err)
			return
		}

		writeSuccess(w, http.StatusOK, charge)
	}
}

// ListCharges returns a handler for GET /v1/charges.
func ListCharges(svc *service.ChargeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		merchantID := middleware.MerchantIDFromContext(r.Context())

		params := service.ListChargesParams{
			MerchantID: merchantID,
			Status:     domain.ChargeStatus(r.URL.Query().Get("status")),
			Page:       parseIntDefault(r.URL.Query().Get("page"), 1),
			Limit:      parseIntDefault(r.URL.Query().Get("limit"), 20),
		}

		charges, total, err := svc.List(r.Context(), &params)
		if err != nil {
			writeError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, Envelope{
			Data: charges,
			Meta: &Meta{
				Page:  params.Page,
				Limit: params.Limit,
				Total: total,
			},
		})
	}
}

// ReportSummary returns a handler for GET /v1/reports/summary.
func ReportSummary(svc *service.ChargeService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		merchantID := middleware.MerchantIDFromContext(r.Context())

		summary, err := svc.Summary(r.Context(), merchantID)
		if err != nil {
			writeError(w, err)
			return
		}

		writeSuccess(w, http.StatusOK, summary)
	}
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 {
		return def
	}
	return v
}
