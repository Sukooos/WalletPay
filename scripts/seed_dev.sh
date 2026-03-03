#!/usr/bin/env bash
# scripts/seed_dev.sh — Seeds a test merchant, API key, and deposit addresses.
# Usage: make seed  (or bash scripts/seed_dev.sh)
set -euo pipefail

DB_URL="${DATABASE_URL:-postgres://walletpay:walletpay@localhost:5432/walletpay?sslmode=disable}"

echo "🌱 Seeding dev data into: ${DB_URL}"

psql "${DB_URL}" <<'SQL'
BEGIN;

-- ── Test Merchant ─────────────────────────────────────────────
INSERT INTO merchants (id, name, webhook_url)
VALUES ('m_01TESTMERCHANT000000000001', 'Acme Corp', 'http://localhost:9999/webhooks')
ON CONFLICT (id) DO NOTHING;

-- ── API Key (raw: sk_test_acme_secret_key_123) ────────────────
-- SHA-256 digest of the raw key above:
INSERT INTO api_keys (id, merchant_id, key_digest, label)
VALUES (
    'ak_01TESTAPIKEY00000000000001',
    'm_01TESTMERCHANT000000000001',
    encode(sha256('sk_test_acme_secret_key_123'::bytea), 'hex'),
    'dev-key'
)
ON CONFLICT (id) DO NOTHING;

-- ── Webhook Config ────────────────────────────────────────────
INSERT INTO merchant_webhooks (id, merchant_id, url, signing_secret)
VALUES (
    'wh_01TESTWEBHOOK00000000001',
    'm_01TESTMERCHANT000000000001',
    'http://localhost:9999/webhooks',
    'whsec_dev_test_secret'
)
ON CONFLICT (id) DO NOTHING;

-- ── TRON Deposit Addresses (10) ──────────────────────────────
INSERT INTO deposit_addresses (id, merchant_id, network, address, status) VALUES
    ('da_tron_001', 'm_01TESTMERCHANT000000000001', 'TRON', 'TXqH4j1iLNoEm1rent1JfEFz5GUqHqPTcB', 'AVAILABLE'),
    ('da_tron_002', 'm_01TESTMERCHANT000000000001', 'TRON', 'TRvz1r3URQq5y1nxgSmGU7HDKV3BSDMMDS', 'AVAILABLE'),
    ('da_tron_003', 'm_01TESTMERCHANT000000000001', 'TRON', 'TPjN7bvYFKQnxUVfRqTrFtrAqv2yXdU6QR', 'AVAILABLE'),
    ('da_tron_004', 'm_01TESTMERCHANT000000000001', 'TRON', 'TUYhUiH2dQJQFnMqrwWnZdWgPkNGM2VZ34', 'AVAILABLE'),
    ('da_tron_005', 'm_01TESTMERCHANT000000000001', 'TRON', 'TJrKezrPUnQ9c3BqBhcM5TNBaQ7vCY8yD5', 'AVAILABLE'),
    ('da_tron_006', 'm_01TESTMERCHANT000000000001', 'TRON', 'TV7xwKwMFwFbPe2gGLuFNxiTfC6sbhuifm', 'AVAILABLE'),
    ('da_tron_007', 'm_01TESTMERCHANT000000000001', 'TRON', 'TKT7JDXiGKmnCjPFqPMnKaH7ZMEgS3sUL4', 'AVAILABLE'),
    ('da_tron_008', 'm_01TESTMERCHANT000000000001', 'TRON', 'TNpsBMNcXxfzTnEoGq6pQFn26JjFQpAs7h', 'AVAILABLE'),
    ('da_tron_009', 'm_01TESTMERCHANT000000000001', 'TRON', 'TFxoQfj3qLVtJbMKQWXUmBSpchNe7T11bA', 'AVAILABLE'),
    ('da_tron_010', 'm_01TESTMERCHANT000000000001', 'TRON', 'TLtrDb1udekjDgjPJ3W6548WdQSNBUFRvM', 'AVAILABLE')
ON CONFLICT (network, address) DO NOTHING;

-- ── Ethereum Deposit Addresses (5) ───────────────────────────
INSERT INTO deposit_addresses (id, merchant_id, network, address, status) VALUES
    ('da_eth_001', 'm_01TESTMERCHANT000000000001', 'ETHEREUM', '0x742d35Cc6634C0532925a3b844Bc9e7595f2bD18', 'AVAILABLE'),
    ('da_eth_002', 'm_01TESTMERCHANT000000000001', 'ETHEREUM', '0x53d284357ec70cE289D6D64134DfAc8E511c8a3D', 'AVAILABLE'),
    ('da_eth_003', 'm_01TESTMERCHANT000000000001', 'ETHEREUM', '0xFe89cc7aBB2C4183683ab71653C4cdc9B02D44b7', 'AVAILABLE'),
    ('da_eth_004', 'm_01TESTMERCHANT000000000001', 'ETHEREUM', '0xBE0eB53F46cd790Cd13851d5EFf43D12404d33E8', 'AVAILABLE'),
    ('da_eth_005', 'm_01TESTMERCHANT000000000001', 'ETHEREUM', '0x8315177aB297BA92A06054cE80a67Ed4DBd7ed3a', 'AVAILABLE')
ON CONFLICT (network, address) DO NOTHING;

COMMIT;

SELECT 'merchants:          ' || count(*) FROM merchants;
SELECT 'api_keys:           ' || count(*) FROM api_keys;
SELECT 'merchant_webhooks:  ' || count(*) FROM merchant_webhooks;
SELECT 'deposit_addresses:  ' || count(*) FROM deposit_addresses;
SQL

echo "✅ Seed complete."
