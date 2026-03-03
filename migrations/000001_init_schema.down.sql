-- 000001_init_schema.down.sql
-- Drops all MVP tables in reverse dependency order.

BEGIN;

DROP TRIGGER IF EXISTS set_updated_at_chain_transactions ON chain_transactions;
DROP TRIGGER IF EXISTS set_updated_at_charges            ON charges;
DROP TRIGGER IF EXISTS set_updated_at_deposit_addresses   ON deposit_addresses;
DROP TRIGGER IF EXISTS set_updated_at_merchants           ON merchants;
DROP FUNCTION IF EXISTS trigger_set_updated_at();

DROP TABLE IF EXISTS webhook_deliveries;
DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS charge_transactions;
DROP TABLE IF EXISTS chain_transactions;
DROP TABLE IF EXISTS charges;
DROP TABLE IF EXISTS deposit_addresses;
DROP TABLE IF EXISTS merchant_webhooks;
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS merchants;

DROP TYPE IF EXISTS address_status;

COMMIT;
