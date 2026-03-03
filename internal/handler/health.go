package handler

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Health returns a handler that checks database and Redis connectivity.
func Health(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		status := map[string]string{
			"status": "ok",
			"db":     "ok",
			"redis":  "ok",
		}
		code := http.StatusOK

		if err := pool.Ping(ctx); err != nil {
			status["db"] = "error"
			status["status"] = "degraded"
			code = http.StatusServiceUnavailable
		}

		if err := rdb.Ping(context.Background()).Err(); err != nil {
			status["redis"] = "error"
			status["status"] = "degraded"
			code = http.StatusServiceUnavailable
		}

		writeJSON(w, code, status)
	}
}
