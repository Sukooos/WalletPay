# WalletPay (Crypto Virtual Account Gateway)

Xendit-style payment API, but the payment channel is crypto.

**WalletPay** lets merchants accept **USDT/BTC/ETH** without building Web3 infrastructure. Merchants create an invoice (`charge`), WalletPay returns a **unique deposit address** (like a Virtual Account), then WalletPay monitors the chain and sends **webhooks** when the payment is detected/confirmed.

> **Default mode: Non-custodial.** Funds go directly to **merchant-owned addresses** (address pool). WalletPay only provides invoicing, monitoring, reconciliation, and webhooks.

---

## Why this exists

Accepting crypto payments is annoying because you need:
- address management per invoice
- chain monitoring & confirmations
- reconciliation (tx → invoice)
- webhooks + retries + signatures
- audit logs and reporting

WalletPay gives you a clean API that feels like a payment gateway, not a blockchain science project.

---

## Key Concepts

- **Charge / Invoice**: A bill created by a merchant.
- **Crypto VA (CVA)**: A unique **deposit address** assigned to a charge, similar to a bank Virtual Account.
- **Non-custodial**: WalletPay does **not** hold funds. Customers pay to merchant addresses.
- **Address Pool**: Merchant pre-registers a pool of addresses (per network). WalletPay reserves one per charge.
- **Chain Watcher**: Worker that detects transactions to those addresses and updates charge status.
- **Webhooks**: WalletPay notifies merchant systems on status changes (with signature + retries).

---

## Business Wallet vs Crypto VA (How the Dashboard Stays Simple)

From the **merchant's perspective**, each network has a single **business wallet** displayed in the dashboard — one address for USDT-TRON, one for ETH, etc. This is how the merchant thinks about their money.

Under the hood, WalletPay manages an **address pool** per merchant per network. When a customer creates a charge, WalletPay assigns a **unique deposit address** (Crypto VA) from that pool so every invoice has its own address for clean reconciliation.

| Layer | What the merchant sees | What WalletPay does |
|-------|----------------------|--------------------|
| Dashboard | "My USDT-TRON wallet" | Manages a pool of N addresses for that network |
| Per invoice | Payment link / QR | Reserves one unique address from the pool |
| Reconciliation | "Invoice #123 — Paid" | Matches incoming tx → address → charge |

> **V2 enhancement:** Replace static address pools with **xpub/HD derivation** so addresses are generated on-the-fly — no manual pool management needed.

---

## Integration (Xendit-style API)

WalletPay follows the same pattern as conventional payment gateways (Xendit, Stripe, Midtrans), but the settlement rail is on-chain crypto instead of bank transfers.

**Typical e-commerce flow:**

```
┌──────────┐    POST /v1/charges     ┌───────────┐
│ Merchant │ ──────────────────────► │ WalletPay │
│  Server  │ ◄────────────────────── │    API    │
└──────────┘   { address, amount }   └─────┬─────┘
      │                                    │
      ▼                                    │ reserve address
┌──────────┐                               │ from pool
│ Customer │   sends crypto to address     │
│ (wallet) │ ─────────────────────────────► │
└──────────┘                               │
                                     ┌─────▼─────┐
                                     │  Watcher   │ polls / detects tx
                                     │  Worker    │
                                     └─────┬─────┘
                                           │
                                     outbox event
                                           │
                                     ┌─────▼─────┐
                                     │  Webhook   │ POST → merchant
                                     │ Dispatcher │ (signed, with retries)
                                     └───────────┘
```

**Step by step:**

1. Merchant server calls `POST /v1/charges` with amount, currency, and network.
2. WalletPay reserves a unique deposit address and returns it with an expiry time.
3. Merchant shows the address (or QR code) to the customer on the checkout page.
4. Customer sends crypto from their wallet to that address.
5. **Watcher Worker** detects the incoming transaction on-chain (or via mock provider).
6. WalletPay updates charge status (`DETECTED` → `CONFIRMED` → `PAID`) and writes to the **transactional outbox**.
7. **Webhook Dispatcher** sends a signed `charge.paid` event to the merchant's callback URL.
8. Merchant verifies the HMAC signature and marks the order as paid.

> Idempotency, tx deduplication, and outbox guarantee that **no payment is missed and no webhook is sent twice**, even if workers restart.

---

## Features (MVP)

### Payments
- Create charges (invoices) with expiry time
- Reserve **unique deposit address per charge** from merchant’s address pool
- Detect incoming on-chain transactions (mock provider by default)
- Confirmation policy per network (configurable)
- Handles underpayment / overpayment / late payment (configurable)

### Reliability
- **Idempotency** for charge creation (`Idempotency-Key` header)
- **Transactional Outbox** for webhook events
- Webhook delivery with retries (exponential backoff)
- Transaction deduplication (unique `(network, tx_hash)`)

### Security
- API keys per merchant
- Webhook signature (`HMAC-SHA256`) with timestamp tolerance
- Rate limiting (optional)
- Audit logs (optional)

### Ops
- Docker Compose dev environment
- Database migrations
- CI pipeline (lint/test/build)

---

## Architecture

### High-level flow

1. Merchant creates a charge: `POST /v1/charges`
2. WalletPay reserves an **address** from merchant’s pool for the charge
3. Customer transfers crypto to that address
4. Chain Watcher detects transaction and updates charge status
5. WalletPay emits an event (`outbox_events`)
6. Webhook Dispatcher sends webhook to merchant, with retries

### Components

- **API Service**: REST API for merchants (charges, status, reports)
- **Watcher Worker**: monitors networks (mock/testnet/mainnet provider)
- **Webhook Dispatcher**: sends signed webhooks, handles retries
- **PostgreSQL**: source of truth (charges, addresses, txs, outbox, deliveries)
- **Redis**: queues + locks + retry scheduling

---

## Status Model

Common statuses:
- `PENDING` – charge created, waiting for payment
- `DETECTED` – tx detected, waiting confirmations
- `CONFIRMED` – confirmations threshold reached
- `PAID` – final paid state (alias of confirmed, configurable)
- `EXPIRED` – charge expired with no valid payment
- `UNDERPAID` – received amount < expected
- `OVERPAID` – received amount > expected
- `LATE_PAYMENT` – payment received after expiry (configurable)

---

## API Overview

### Authentication
Merchants call the API using an API key:
- `Authorization: Bearer <API_KEY>`

### Create a Charge
`POST /v1/charges`

Headers:
- `Idempotency-Key: <uuid-or-random-string>`

Body:
```json
{
  "external_id": "INV-2026-0001",
  "amount": "50.00",
  "fiat_currency": "USD",
  "crypto_currency": "USDT",
  "network": "TRON",
  "expires_in": 900,
  "customer": { "email": "customer@example.com" },
  "metadata": { "order_id": "123" }
}
```
Response:
```json
{
  "id": "ch_01HVWALLET...",
  "status": "PENDING",
  "payment": {
    "address": "TQ9....",
    "amount": "50.00",
    "crypto_currency": "USDT",
    "network": "TRON",
    "expires_at": "2026-02-22T12:34:56Z"
  }
}
```
### Get Charge
`GET /v1/charges/{id}`

### List Charges
`GET /v1/charges?status=PENDING&from=...&to=...`

### Reports
`GET /v1/reports/summary?from=...&to=...`

Returns totals by currency/network/status

### Webhooks

#### Events

- `charge.detected`
- `charge.confirmed`
- `charge.paid`
- `charge.expired`
- `charge.underpaid`
- `charge.overpaid`
- `charge.late_payment`

#### Delivery

WalletPay sends POST requests to the merchant’s webhook URL.

**Headers:**
- `X-WalletPay-Event-Id: <event_id>`
- `X-WalletPay-Timestamp: <unix_seconds>`
- `X-WalletPay-Signature: v1=<hex_hmac_sha256>`

**Signature:**
```
HMAC_SHA256(secret, timestamp + "." + raw_body)
```

**Webhook payload (example):**
```json
{
  "id": "evt_01HV...",
  "type": "charge.paid",
  "created_at": "2026-02-22T12:40:00Z",
  "data": {
    "charge_id": "ch_01HV...",
    "external_id": "INV-2026-0001",
    "network": "TRON",
    "crypto_currency": "USDT",
    "expected_amount": "50.00",
    "received_amount": "50.00",
    "tx_hash": "0xabc..."
  }
}
```

**Retry Policy:**
- Exponential backoff (e.g. 30s, 2m, 10m, 1h) up to max attempts
- Delivery recorded in `webhook_deliveries`

## Data Model (MVP tables)

- `merchants`
- `api_keys`
- `merchant_webhooks`
- `charges`
- `deposit_addresses` (address pool, reservation state)
- `chain_transactions`
- `charge_transactions` (mapping charge → tx)
- `outbox_events`
- `webhook_deliveries`

**Key Constraints:**
- `unique (merchant_id, external_id)`
- `unique (network, tx_hash)`
- `unique (merchant_id, network, address)` in address pool

## Quickstart (Docker)

### 1) Requirements

Docker + Docker Compose

### 2) Configure env

Copy example env:
```bash
cp .env.example .env
```

Edit `.env`:
```bash
DATABASE_URL=postgresql://walletpay:walletpay@db:5432/walletpay
REDIS_URL=redis://redis:6379/0
WEBHOOK_SIGNING_SECRET=change-me
CHAIN_PROVIDER=mock
```

### 3) Run
```bash
docker compose up --build
```

**Services:**
- API: http://localhost:8080
- Mock Chain Provider: http://localhost:8090 (dev)
- DB: localhost:5432
- Redis: localhost:6379

### 4) Run migrations

(Example, adjust to your tooling)
```bash
docker compose exec api ./migrate up
```

## Demo (Mock Chain)

This repo ships with a Mock Chain Provider to make demos reproducible without real blockchain access.

### Step A: Create a merchant + address pool (dev seed)

Run the seed script:
```bash
docker compose exec api ./scripts/seed_dev.sh
```

This creates:
- a test merchant
- API key
- webhook secret
- address pool for USDT-TRON

### Step B: Create a charge

```bash
curl -X POST http://localhost:8080/v1/charges \
  -H "Authorization: Bearer <API_KEY>" \
  -H "Idempotency-Key: demo-001" \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "INV-DEMO-001",
    "amount": "10.00",
    "fiat_currency": "USD",
    "crypto_currency": "USDT",
    "network": "TRON",
    "expires_in": 900
  }'
```

Copy the returned `payment.address`.

### Step C: Simulate an incoming transaction

```bash
curl -X POST http://localhost:8090/dev/simulate_tx \
  -H "Content-Type: application/json" \
  -d '{
    "network": "TRON",
    "to_address": "<payment.address>",
    "amount": "10.00",
    "tx_hash": "0xDEMO123",
    "confirmations": 3
  }'
```

Watcher will detect it and WalletPay will emit a webhook:
- `charge.detected` → `charge.confirmed` / `charge.paid`

---

## Configuration Notes

### Confirmation Policy

Example config:
- TRON: 1–3 confirmations
- ETH: 6–12 confirmations
- BTC: 1–3 confirmations

You can configure thresholds via env or DB table.

### Address Reservation Policy

Address lifecycle:
- `AVAILABLE` → `RESERVED` → `RETIRED`

Options:
- Expired charges can release addresses (optional)
- Late payments can be routed to `MANUAL_REVIEW` or accepted with `LATE_PAYMENT`

---

## Security Notes

- This MVP is designed to be non-custodial by default.
- WalletPay must **not** store private keys in the API service.
- Webhooks are signed; merchants must verify signatures.
- Use TLS in production.
- Apply rate limits and IP allowlists for webhook endpoints (recommended).
- Store secrets in a vault/secret manager for production deployments.

---

## Tech Stack

**Decision: Go** — chosen for its strong signal in Web3/backend roles, single-binary deploys, first-class concurrency, and clean readable code that works well in a portfolio.

| Layer | Choice | Why |
|-------|--------|-----|
| **API framework** | [`chi`](https://github.com/go-chi/chi) | Lightweight, idiomatic, stdlib-compatible router |
| **Database** | PostgreSQL 16 + [`pgx`](https://github.com/jackc/pgx) | Native Go driver, high performance, no ORM overhead |
| **Migrations** | [`golang-migrate`](https://github.com/golang-migrate/migrate) | SQL-file based, Docker-friendly, well-maintained |
| **Task queue / workers** | [`asynq`](https://github.com/hibiken/asynq) (Redis-backed) | Reliable queue with retries, cron, and dashboard — handles watcher polling + webhook dispatch |
| **Cache / locks** | Redis 7 | Idempotency locks, distributed locks for address reservation, retry scheduling |
| **Config** | [`envconfig`](https://github.com/kelseyhightower/envconfig) | 12-factor env-based config, zero magic |
| **Containerization** | Docker + Docker Compose | Entire stack runs with `docker compose up` — no external dependencies |
| **CI/CD** | GitHub Actions | Lint (`golangci-lint`) → Test → Build → Docker image |

**Why Go over Python/Node for this project:**
- Go is the dominant language in blockchain infrastructure (most chain nodes, indexers, and payment backends are Go).
- Single binary = trivial Docker image (`FROM scratch` or `distroless`).
- Goroutines make the watcher + dispatcher workers clean without async/await complexity.
- Strong type system catches payment-amount bugs at compile time (`decimal` via `shopspring/decimal`).
- Recruiter/client recognition for "Go + Postgres + Redis" in Web3 backend roles is very high.

## Repo Structure

```
walletpay/
├── cmd/
│   ├── api/              # API server entrypoint
│   │   └── main.go
│   └── worker/           # Watcher + webhook dispatcher entrypoint
│       └── main.go
├── internal/
│   ├── config/           # Env-based configuration
│   ├── domain/           # Core types: Charge, Address, Transaction, Event
│   ├── handler/          # HTTP handlers (chi routes)
│   ├── middleware/       # Auth, idempotency, rate-limit, logging
│   ├── repository/       # Postgres queries (pgx)
│   ├── service/          # Business logic (charge creation, address reservation)
│   ├── watcher/          # Chain watcher (mock provider + interface for real chains)
│   ├── webhook/          # Outbox reader, dispatcher, HMAC signer, retry logic
│   └── mock/             # Mock chain provider (HTTP server for /dev/simulate_tx)
├── migrations/           # SQL migration files (golang-migrate)
├── scripts/
│   └── seed_dev.sh       # Dev seed: merchant + API key + address pool
├── docker-compose.yml
├── Dockerfile
├── .env.example
├── .github/
│   └── workflows/
│       └── ci.yml        # Lint → Test → Build
├── go.mod
├── go.sum
├── Makefile              # Common commands: migrate, seed, test, lint
└── README.md
```

---

## Roadmap

### V1 (MVP)
- [ ] Charges + unique deposit address (address pool)
- [ ] Mock chain watcher + tx detection
- [ ] Webhook outbox + retry + signature
- [ ] Reports summary endpoint
- [ ] Basic rate limiting

### V2
- [ ] Testnet integration (TRON / ETH / BTC)
- [ ] xpub / HD derivation for automatic address generation
- [ ] Price feed for fiat quotes (USD/IDR)
- [ ] Multi-network USDT (TRC20 + ERC20)
- [ ] Admin dashboard UI

### V3 (Optional: Settlement/Off-ramp Module)
- [ ] Internal ledger + merchant balances
- [ ] Withdrawals (integrated to partner offramp)
- [ ] Payout status webhooks

> **Note:** Off-ramp/custody is intentionally out of MVP scope for safety and complexity reasons. The MVP focuses on invoicing + monitoring + reconciliation.

## License

MIT

## Contact

If you want to use this as a template for a production-grade crypto payment system — or need help building one with idempotency, transactional outbox, webhook retries, and chain monitoring — open an issue or reach out.