// Package mock provides a Mock Chain Provider for deterministic demos.
// It exposes POST /dev/simulate_tx to inject fake transactions.
package mock

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"

	"github.com/Sukooos/walletpay/internal/domain"
)

// SimulateTxRequest is the body for POST /dev/simulate_tx.
type SimulateTxRequest struct {
	Network       domain.Network        `json:"network"`
	ToAddress     string                `json:"to_address"`
	Amount        decimal.Decimal       `json:"amount"`
	TxHash        string                `json:"tx_hash"`
	Confirmations int                   `json:"confirmations"`
	Currency      domain.CryptoCurrency `json:"currency,omitempty"`
}

// TxHandler receives simulated transactions and processes them.
type TxHandler interface {
	ProcessSimulatedTx(tx *SimulateTxRequest) error
}

// NewRouter creates the mock chain provider HTTP router.
func NewRouter(handler TxHandler) http.Handler {
	r := chi.NewRouter()

	r.Post("/dev/simulate_tx", func(w http.ResponseWriter, r *http.Request) {
		var req SimulateTxRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
			return
		}

		if req.TxHash == "" || req.ToAddress == "" || req.Network == "" {
			http.Error(w, `{"error":"tx_hash, to_address, and network are required"}`, http.StatusBadRequest)
			return
		}

		slog.Info("simulated tx received",
			"network", req.Network,
			"to_address", req.ToAddress,
			"amount", req.Amount,
			"tx_hash", req.TxHash,
			"confirmations", req.Confirmations,
		)

		if err := handler.ProcessSimulatedTx(&req); err != nil {
			slog.Error("failed to process simulated tx", "error", err)
			http.Error(w, `{"error":"processing failed"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{ //nolint:errcheck
			"status":      "accepted",
			"tx_hash":     req.TxHash,
			"network":     req.Network,
			"accepted_at": time.Now().UTC().Format(time.RFC3339),
		})
	})

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "provider": "mock"}) //nolint:errcheck
	})

	return r
}
