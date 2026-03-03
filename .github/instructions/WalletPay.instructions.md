---
description: WalletPay project context + coding rules for all agents (API-first Crypto VA Gateway).
applyTo: "**/*.md, **/*.go, **/*.yml, **/*.yaml"
---
# WalletPay Instructions (Project Context + Rules)

WalletPay adalah **API-first Crypto Virtual Account (VA) gateway** bergaya "Xendit-like":
merchant bikin charge → WalletPay reserve deposit address dari address pool → monitor chain → konfirmasi → kirim webhook → merchant update status.

Mode default: **non-custodial**. Funds langsung ke merchant-owned addresses. WalletPay cuma handle invoicing, monitoring, reconciliation, dan webhooks.

Target utama: **reliability, idempotency, auditability**, dan UX integrasi yang simpel buat merchant.

---

## 1) Core Principles (Non-Negotiable)
1. **Idempotent by default**
   Semua endpoint create/update + webhook delivery harus aman kalau dipanggil berkali-kali.
2. **Exactly-once effect (at-least-once delivery)**
   Event chain boleh datang multiple times, tapi efek ke DB/merchant harus satu kali.
3. **Audit trail wajib**
   Semua perubahan state charge/deposit dicatat (who/what/when/why).
4. **No silent failure**
   Error harus ada log + metric + reason yang jelas.
5. **Security-first**
   Signature webhook, rate limit, input validation, secret handling, least privilege.
6. **Non-custodial**
   Jangan pernah store private keys di API service. Tidak ada withdrawal feature di MVP.
7. **Simplicity**
   API harus simpel dan intuitive, dengan dokumentasi yang jelas. Jangan over-engineer fitur yang belum perlu.
8. **Testable**
   Semua logic harus mudah di-test, dengan unit tests untuk service layer dan integration tests untuk API + worker.
9. **clean code & maintainability**
   Struktur kode harus jelas, dengan separation of concerns yang baik (handler vs service vs repository). Hindari duplikasi dan kompleksitas yang tidak perlu. dan tidak boleh hardcode apapun

---

## 2) Product Scope (MVP)

### Merchant API
- `POST /v1/charges` — Create charge (amount, crypto_currency, network, metadata, expires_in)
- `GET /v1/charges/{id}` — Get charge by ID
- `GET /v1/charges` — List charges (pagination + filter by status/date)
- `GET /v1/reports/summary` — Totals by currency/network/status

### Address Pool
- Merchant pre-registers addresses per network
- WalletPay reserves one unique address per charge from pool
- Address lifecycle: `AVAILABLE` → `RESERVED` → `RETIRED`
- Expired charges can optionally release address back to pool

### Chain Monitor
- **Mock Chain Provider** untuk MVP (endpoint: `POST /dev/simulate_tx`)
- Track incoming transfer ke reserved address
- Confirmation policy per network (configurable)
- Dedup by `(network, tx_hash)`

### Webhook Events
- `charge.detected` — tx terdeteksi, waiting confirmations
- `charge.confirmed` — confirmations threshold reached
- `charge.paid` — final paid state
- `charge.expired` — charge expired tanpa payment
- `charge.underpaid` — received < expected
- `charge.overpaid` — received > expected
- `charge.late_payment` — payment received after expiry

### Charge Status Model
`PENDING` → `DETECTED` → `CONFIRMED` → `PAID`
Branch: `EXPIRED`, `UNDERPAID`, `OVERPAID`, `LATE_PAYMENT`

Forward-only transitions. No invalid back transitions.

### Admin/Ops
- Health endpoints
- Re-deliver webhook
- View event log (outbox, chain events)

---

## 3) Tech Stack (Fixed)
- Language: **Go**
- Router: **chi** (stdlib-compatible)
- DB: **PostgreSQL 16** + **pgx** (native driver, no ORM)
- Migration: **golang-migrate** (SQL files)
- Queue/workers: **asynq** (Redis-backed)
- Cache/locks: **Redis 7**
- Config: **envconfig** (12-factor)
- Amounts: **shopspring/decimal** (string decimal, bukan integer cents — crypto butuh precision)
- Containerization: **Docker + Docker Compose**
- CI: **GitHub Actions** (golangci-lint → test → build)

**Rule:** jangan introduce framework/stack baru tanpa alasan kuat.

---

## 4) Repo & Code Layout

```
walletpay/
├── cmd/
│   ├── api/main.go            # API server entrypoint
│   └── worker/main.go         # Watcher + webhook dispatcher entrypoint
├── internal/
│   ├── config/                # Env-based configuration
│   ├── domain/                # Core types: Charge, Address, Transaction, Event, enums, errors
│   ├── handler/               # HTTP handlers (chi routes)
│   ├── middleware/             # Auth, idempotency, rate-limit, logging
│   ├── repository/            # Postgres queries (pgx, raw SQL)
│   ├── service/               # Business logic (charge creation, address reservation)
│   ├── watcher/               # Chain watcher (mock provider + interface for real chains)
│   ├── webhook/               # Outbox reader, dispatcher, HMAC signer, retry logic
│   └── mock/                  # Mock chain provider (HTTP server for /dev/simulate_tx)
├── migrations/                # SQL migration files (golang-migrate)
├── scripts/
│   └── seed_dev.sh            # Dev seed: merchant + API key + address pool
├── docker-compose.yml
├── Dockerfile
├── .env.example
├── .github/workflows/ci.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

**Rules:**
- `internal/` untuk semua app code (tidak di-export)
- Business logic di `service/`, handler cuma parsing + response
- `pkg/` hanya kalau ada util yang beneran reusable lintas project (belum perlu di MVP)

---

## 5) Database Rules
- Semua writes harus transactional kalau update lebih dari 1 table.
- Simpan amounts sebagai **string decimal** (gunakan `shopspring/decimal` di Go, `NUMERIC` di Postgres) — crypto butuh arbitrary precision, bukan integer cents.
- MVP tables wajib:
  - `merchants`
  - `api_keys`
  - `merchant_webhooks`
  - `charges`
  - `deposit_addresses` (address pool + reservation state)
  - `chain_transactions`
  - `charge_transactions` (mapping charge → tx)
  - `outbox_events`
  - `webhook_deliveries` (attempt log)
- Uniqueness constraints:
  - `unique (network, tx_hash)` untuk chain transaction
  - `unique (merchant_id, external_id)` untuk charge
  - `unique (merchant_id, network, address)` di address pool dan gunakan UUID terbaru untuk ID apapun, bukan auto-increment integer.

---

## 6) Reliability Patterns (Wajib)

### Outbox Pattern
- Saat charge state berubah (misal → PAID), tulis ke:
  1. charge update
  2. insert `outbox_events`
  Dalam **satu transaksi** yang sama.
- Worker ambil `outbox_events` → deliver webhook → mark delivered.

### Webhook Delivery Rules
- Sign request: `HMAC-SHA256(secret, timestamp + "." + body)`
- Header wajib:
  - `X-WalletPay-Timestamp`
  - `X-WalletPay-Signature`
  - `X-WalletPay-Event-Id`
- Retry policy:
  - exponential backoff + jitter (30s, 2m, 10m, 1h)
  - max attempts (misal 12)
  - status 2xx = success, selain itu retry (kecuali 4xx tertentu bisa stop)
- Setiap delivery attempt dicatat di `webhook_deliveries`

### Idempotency Key (Merchant API)
- `POST /v1/charges` menerima header `Idempotency-Key`
- Store request hash + response snapshot
- Kalau key sama, return response yang sama tanpa side effects.

### TX Dedup
- Unique constraint: `(network, tx_hash)`
- Kalau chain event datang duplikat, skip — jangan update charge lagi.

---

## 7) Security Rules
- Jangan pernah log secret, private key, atau full webhook signature raw.
- Jangan store private keys di API service (non-custodial).
- Semua input divalidasi (length, enum, format).
- Rate limit:
  - per merchant
  - per IP
- Auth:
  - `Authorization: Bearer <API_KEY>` per merchant (MVP)
  - scope/permission minimal.
- Secrets via env / secret manager (jangan hardcode).

---

## 8) Coding Standards
- Business logic di `service/`, handler cuma parsing + response.
- Error harus typed (domain errors) biar mapping ke HTTP code jelas.
- Logging wajib include `request_id`, `merchant_id`, `charge_id` kalau ada.
- Semua list endpoint harus punya:
  - pagination konsisten (`limit`, `cursor` atau `page`)
  - consistent JSON response envelope.
- Gunakan explicit domain types: `ChargeStatus`, `Network`, `CryptoCurrency`.

---

## 9) Testing Expectations
Minimum tests:
- service unit tests: charge lifecycle + idempotency + status transitions
- webhook signature generation/verification tests
- worker tests: retry/backoff logic (minimal)
- repo tests: SQL constraints/unique behavior (optional kalau berat)
- integration tests: happy path + edge cases (optional tapi bagus)
- unit tests harus cover happy path + edge cases (expired charge, underpayment, overpayment, late payment).

---

## 10) Output Expectations untuk AI Agents
Kalau generate code:
- Harus PR-ready: compile, lint, dan jelas file placement-nya.
- Sertakan SQL migration kalau nambah schema.
- Sertakan contoh curl request + sample webhook payload.
- Jelaskan keputusan yang "bikin beda" (idempotency/outbox/retry), singkat.
- Update README kalau behavior berubah.
