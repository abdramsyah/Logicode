CREATE TYPE provider_merchants_statuses AS ENUM ('active','inactive');
CREATE TYPE provider_merchants_provider_types AS ENUM ('bank','non-bank');
CREATE TABLE provider_merchants (
    id bigserial NOT NULL,
    name varchar(50) NOT NULL,
    code varchar(10) NOT NULL,
    nns varchar(20) NULL,
    globally_unique_identifier varchar(50) NULL,
    merchant_criteria varchar(20) NULL,
    mid varchar(20) NULL,
    globally_unique_identifier_gpn varchar(50) NULL,
    nmid_gpn varchar(30) NULL,
    merchant_criteria_gpn varchar(20) NULL,
    merchant_category_code varchar(20) NULL,
    merchant_name varchar(50) NULL,
    merchant_city varchar(50) NULL,
    postal_code varchar(20) NULL,
    is_default bool NULL,
    status provider_merchants_statuses NOT NULL DEFAULT 'active'::provider_merchants_statuses,
    qrissupport bool NULL,
    provider_type provider_merchants_provider_types NOT NULL DEFAULT 'bank'::provider_merchants_provider_types,
    created_at timestamp NULL DEFAULT now(),
    created_by int8 NULL,
    updated_at timestamp NULL,
    updated_by int8 NULL,
    deleted_at timestamp NULL,
    deleted_by int8 NULL,
    CONSTRAINT provider_merchants_pkey PRIMARY KEY (id)
);