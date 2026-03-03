-- 000001_init_schema.up.sql
-- Creates all MVP tables for WalletPay.

BEGIN;

-- ============================================================================
-- Extensions
-- ============================================================================
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================================
-- merchants
-- ============================================================================
CREATE TABLE merchants (
    id          TEXT        PRIMARY KEY,
    name        TEXT        NOT NULL,
    webhook_url TEXT,
    is_active   BOOLEAN     NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ============================================================================
-- api_keys
-- ============================================================================
CREATE TABLE api_keys (
    id           TEXT        PRIMARY KEY,
    merchant_id  TEXT        NOT NULL REFERENCES merchants(id),
    key_digest   TEXT        NOT NULL UNIQUE,  -- SHA-256 digest of the raw key
    label        TEXT,
    is_active    BOOLEAN     NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at   TIMESTAMPTZ
);

CREATE INDEX idx_api_keys_merchant ON api_keys(merchant_id);
CREATE INDEX idx_api_keys_digest   ON api_keys(key_digest) WHERE is_active = true;

-- ============================================================================
-- merchant_webhooks — signing secrets per merchant
-- ============================================================================
CREATE TABLE merchant_webhooks (
    id              TEXT        PRIMARY KEY,
    merchant_id     TEXT        NOT NULL REFERENCES merchants(id),
    url             TEXT        NOT NULL,
    signing_secret  TEXT        NOT NULL,
    is_active       BOOLEAN     NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_merchant_webhooks_merchant ON merchant_webhooks(merchant_id);

-- ============================================================================
-- deposit_addresses — address pool per merchant per network
-- ============================================================================
CREATE TYPE address_status AS ENUM ('AVAILABLE', 'RESERVED', 'RETIRED');

CREATE TABLE deposit_addresses (
    id          TEXT            PRIMARY KEY,
    merchant_id TEXT            NOT NULL REFERENCES merchants(id),
    network     TEXT            NOT NULL,
    address     TEXT            NOT NULL,
    status      address_status  NOT NULL DEFAULT 'AVAILABLE',
    charge_id   TEXT,                              -- set when RESERVED
    created_at  TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ     NOT NULL DEFAULT now(),

    UNIQUE (network, address)
);

CREATE INDEX idx_deposit_addresses_merchant_network ON deposit_addresses(merchant_id, network);
CREATE INDEX idx_deposit_addresses_available
    ON deposit_addresses(merchant_id, network)
    WHERE status = 'AVAILABLE';

-- ============================================================================
-- charges
-- ============================================================================
CREATE TABLE charges (
    id              TEXT            PRIMARY KEY,                -- ch_<ULID>
    merchant_id     TEXT            NOT NULL REFERENCES merchants(id),
    idempotency_key TEXT,
    network         TEXT            NOT NULL,
    currency        TEXT            NOT NULL,
    expected_amount NUMERIC(36,18)  NOT NULL,                  -- shopspring/decimal
    received_amount NUMERIC(36,18)  NOT NULL DEFAULT 0,
    status          TEXT            NOT NULL DEFAULT 'PENDING',
    deposit_address TEXT,
    description     TEXT,
    metadata        JSONB,
    expires_at      TIMESTAMPTZ     NOT NULL,
    confirmed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),

    UNIQUE (merchant_id, idempotency_key)
);

CREATE INDEX idx_charges_merchant   ON charges(merchant_id);
CREATE INDEX idx_charges_status     ON charges(status);
CREATE INDEX idx_charges_address    ON charges(deposit_address);

-- ============================================================================
-- chain_transactions — raw transactions from chain provider
-- ============================================================================
CREATE TABLE chain_transactions (
    id              TEXT            PRIMARY KEY,
    network         TEXT            NOT NULL,
    tx_hash         TEXT            NOT NULL,
    from_address    TEXT,
    to_address      TEXT            NOT NULL,
    amount          NUMERIC(36,18)  NOT NULL,
    confirmations   INT             NOT NULL DEFAULT 0,
    block_number    BIGINT,
    block_time      TIMESTAMPTZ,
    raw_data        JSONB,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),

    UNIQUE (network, tx_hash)                                  -- TX dedup
);

CREATE INDEX idx_chain_transactions_to_address ON chain_transactions(to_address);

-- ============================================================================
-- charge_transactions — link charges ↔ chain_transactions (M:N)
-- ============================================================================
CREATE TABLE charge_transactions (
    id              TEXT        PRIMARY KEY,
    charge_id       TEXT        NOT NULL REFERENCES charges(id),
    transaction_id  TEXT        NOT NULL REFERENCES chain_transactions(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE (charge_id, transaction_id)
);

-- ============================================================================
-- outbox_events — transactional outbox for reliable event emission
-- ============================================================================
CREATE TABLE outbox_events (
    id            TEXT        PRIMARY KEY,
    event_type    TEXT        NOT NULL,
    charge_id     TEXT        NOT NULL REFERENCES charges(id),
    merchant_id   TEXT        NOT NULL REFERENCES merchants(id),
    payload       JSONB       NOT NULL,
    published     BOOLEAN     NOT NULL DEFAULT false,
    published_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_outbox_events_unpublished
    ON outbox_events(created_at)
    WHERE published = false;

-- ============================================================================
-- webhook_deliveries — delivery attempt log per outbox event
-- ============================================================================
CREATE TABLE webhook_deliveries (
    id               TEXT        PRIMARY KEY,
    outbox_event_id  TEXT        NOT NULL REFERENCES outbox_events(id),
    merchant_id      TEXT        NOT NULL REFERENCES merchants(id),
    url              TEXT        NOT NULL,
    request_body     TEXT        NOT NULL,
    response_status  INT,
    response_body    TEXT,
    attempt          INT         NOT NULL DEFAULT 1,
    success          BOOLEAN     NOT NULL DEFAULT false,
    next_retry_at    TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_webhook_deliveries_event ON webhook_deliveries(outbox_event_id);
CREATE INDEX idx_webhook_deliveries_retry
    ON webhook_deliveries(next_retry_at)
    WHERE success = false AND next_retry_at IS NOT NULL;

-- ============================================================================
-- updated_at trigger function
-- ============================================================================
CREATE OR REPLACE FUNCTION trigger_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at_merchants
    BEFORE UPDATE ON merchants
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE TRIGGER set_updated_at_deposit_addresses
    BEFORE UPDATE ON deposit_addresses
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE TRIGGER set_updated_at_charges
    BEFORE UPDATE ON charges
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

CREATE TRIGGER set_updated_at_chain_transactions
    BEFORE UPDATE ON chain_transactions
    FOR EACH ROW EXECUTE FUNCTION trigger_set_updated_at();

COMMIT;
