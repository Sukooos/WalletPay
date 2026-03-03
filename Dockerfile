# ── Stage 1: Build ──────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build API binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/api   ./cmd/api
# Build Worker binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/worker ./cmd/worker

# ── Stage 2: Runtime ───────────────────────────────────────────
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata curl

COPY --from=builder /bin/api    /usr/local/bin/api
COPY --from=builder /bin/worker /usr/local/bin/worker
COPY migrations /migrations

EXPOSE 8080

# Default entrypoint is the API; override with `command: worker` in compose.
ENTRYPOINT ["api"]
