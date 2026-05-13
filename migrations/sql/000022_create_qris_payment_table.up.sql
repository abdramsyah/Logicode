CREATE TABLE IF NOT EXISTS qris_payments (
	id varchar(128) NOT NULL,
	qris_type varchar(16) NULL,
	qris_provider varchar(20) NULL,
	channel_code varchar(16) NULL,
	business_id varchar(128) NULL,
	external_id varchar(128) NULL,
	reference_id varchar(128) NULL,
	amount numeric(16, 2) NULL,
	qr_string text NULL,
	qris_status varchar(16) NULL,
	metadata text NULL,
	expires_at varchar(30) NULL,
	provider_created varchar(30) NULL,
	provider_updated varchar(30) NULL,
	created_at timestamp NULL DEFAULT now(),
	callback_qris_status varchar(16) NULL,
	callback_qr_string text NULL,
	receipt_id varchar(30) NULL,
	payment_source varchar(30) NULL,
	mid varchar(30) NULL,
	nmid varchar(30) NULL,
	merchant_name varchar(60) NULL,
	local_expires_at timestamptz NULL,
	CONSTRAINT qris_payments_pkey PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS id_idx ON qris_payments USING btree (id);
CREATE UNIQUE INDEX IF NOT EXISTS external_id_idx ON qris_payments USING btree (external_id);
CREATE UNIQUE INDEX IF NOT EXISTS reference_id_idx ON qris_payments USING btree (reference_id);