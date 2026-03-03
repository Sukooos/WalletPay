package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
)

// IdempotencyStore is the interface for storing idempotency records.
type IdempotencyStore interface {
	// Get returns the cached response for a key. Returns nil if not found.
	Get(ctx context.Context, key string) ([]byte, error)
	// Set stores the response for a key with a request hash.
	Set(ctx context.Context, key string, requestHash string, response []byte) error
	// GetRequestHash returns the stored request hash for a key.
	GetRequestHash(ctx context.Context, key string) (string, error)
}

// Idempotency returns middleware that handles Idempotency-Key for POST requests.
func Idempotency(store IdempotencyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				// No idempotency key provided — proceed normally.
				next.ServeHTTP(w, r)
				return
			}

			// Read and hash the request body for comparison.
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, `{"error":{"type":"BAD_REQUEST","message":"failed to read body"}}`, http.StatusBadRequest)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))

			hash := hashBody(body)

			// Check if we have a cached response.
			cached, err := store.Get(r.Context(), key)
			if err == nil && cached != nil {
				// Verify the request hash matches.
				storedHash, _ := store.GetRequestHash(r.Context(), key)
				if storedHash != hash {
					http.Error(w, `{"error":{"type":"IDEMPOTENCY_CONFLICT","message":"key reused with different body"}}`, http.StatusUnprocessableEntity)
					return
				}

				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Idempotent-Replay", "true")
				w.WriteHeader(http.StatusCreated)
				w.Write(cached) //nolint:errcheck
				return
			}

			// Capture the response for caching.
			rec := &responseRecorder{ResponseWriter: w, body: &bytes.Buffer{}}
			next.ServeHTTP(rec, r)

			// Only cache successful responses.
			if rec.statusCode >= 200 && rec.statusCode < 300 {
				_ = store.Set(r.Context(), key, hash, rec.body.Bytes())
			}
		})
	}
}

func hashBody(body []byte) string {
	h := sha256.Sum256(body)
	return hex.EncodeToString(h[:])
}

// responseRecorder captures the response body + status code.
type responseRecorder struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}
