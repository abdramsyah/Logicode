ALTER TABLE provider_merchants DROP COLUMN payment_method_id;
ALTER TABLE provider_merchants DROP COLUMN qris_type;
CREATE TYPE provider_merchants_provider_types AS ENUM ('bank','non-bank');
ALTER TABLE provider_merchants ADD COLUMN provider_type provider_merchants_provider_types NOT NULL DEFAULT 'bank'::provider_merchants_provider_types;
