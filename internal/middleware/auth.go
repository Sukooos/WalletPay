package middleware

import (
	"context"
	"net/http"
)

type contextKey string

const merchantIDKey contextKey = "merchant_id"

// WithMerchantID sets the merchant ID in the context.
func WithMerchantID(ctx context.Context, merchantID string) context.Context {
	return context.WithValue(ctx, merchantIDKey, merchantID)
}

// MerchantIDFromContext retrieves the merchant ID from the context.
func MerchantIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(merchantIDKey).(string)
	return v
}

// MerchantRepository is the interface needed by the auth middleware.
type MerchantRepository interface {
	GetMerchantByAPIKey(ctx context.Context, apiKey string) (merchantID string, err error)
}

// Authenticate returns middleware that validates the Bearer API key
// and injects the merchant ID into the request context.
func Authenticate(repo MerchantRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r)
			if token == "" {
				http.Error(w, `{"error":{"type":"UNAUTHORIZED","message":"missing API key"}}`, http.StatusUnauthorized)
				return
			}

			merchantID, err := repo.GetMerchantByAPIKey(r.Context(), token)
			if err != nil || merchantID == "" {
				http.Error(w, `{"error":{"type":"UNAUTHORIZED","message":"invalid API key"}}`, http.StatusUnauthorized)
				return
			}

			ctx := WithMerchantID(r.Context(), merchantID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractBearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && h[:7] == "Bearer " {
		return h[7:]
	}
	return ""
}
