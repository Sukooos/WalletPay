package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	idempotencyTTL    = 24 * time.Hour
	idempotencyPrefix = "idem:"
)

// IdempotencyRepository stores idempotency records in Redis.
type IdempotencyRepository struct {
	rdb *redis.Client
}

func NewIdempotencyRepository(rdb *redis.Client) *IdempotencyRepository {
	return &IdempotencyRepository{rdb: rdb}
}

type idempotencyRecord struct {
	RequestHash string          `json:"request_hash"`
	Response    json.RawMessage `json:"response"`
}

// Get returns the cached response for an idempotency key.
func (r *IdempotencyRepository) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := r.rdb.Get(ctx, idempotencyPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rec idempotencyRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("idempotency: unmarshal: %w", err)
	}
	return rec.Response, nil
}

// GetRequestHash returns the stored request hash for comparison.
func (r *IdempotencyRepository) GetRequestHash(ctx context.Context, key string) (string, error) {
	data, err := r.rdb.Get(ctx, idempotencyPrefix+key).Bytes()
	if err != nil {
		return "", err
	}
	var rec idempotencyRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return "", err
	}
	return rec.RequestHash, nil
}

// Set stores an idempotency key with request hash and response.
func (r *IdempotencyRepository) Set(ctx context.Context, key, requestHash string, response []byte) error {
	rec := idempotencyRecord{
		RequestHash: requestHash,
		Response:    response,
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return r.rdb.Set(ctx, idempotencyPrefix+key, data, idempotencyTTL).Err()
}
