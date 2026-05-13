ALTER TABLE provider_merchants ADD COLUMN payment_method_id int8;
ALTER TABLE provider_merchants ADD COLUMN qris_type varchar(10) NULL;
ALTER TABLE provider_merchants DROP COLUMN provider_type;
DROP TYPE provider_merchants_provider_types;