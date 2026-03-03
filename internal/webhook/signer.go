// Package webhook implements the outbox-driven webhook dispatcher with
// HMAC-SHA256 signature, retries with exponential backoff, and delivery logging.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

// Sign computes HMAC-SHA256(secret, timestamp + "." + body) and returns the hex signature.
func Sign(secret string, timestamp int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks a webhook signature.
func Verify(secret string, timestamp int64, body []byte, signature string) bool {
	expected := Sign(secret, timestamp, body)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// RetryBackoff returns the delay before the next retry attempt.
// Uses exponential backoff: 30s, 2m, 10m, 30m, 1h, 2h, 4h, 8h, ...
func RetryBackoff(attempt int) time.Duration {
	backoffs := []time.Duration{
		30 * time.Second,
		2 * time.Minute,
		10 * time.Minute,
		30 * time.Minute,
		1 * time.Hour,
		2 * time.Hour,
		4 * time.Hour,
		8 * time.Hour,
	}
	if attempt < len(backoffs) {
		return backoffs[attempt]
	}
	return 8 * time.Hour
}

// FormatSignatureHeader returns the signature header value: v1=<hex>
func FormatSignatureHeader(signature string) string {
	return fmt.Sprintf("v1=%s", signature)
}
