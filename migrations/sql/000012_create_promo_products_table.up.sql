CREATE TABLE promo_products (
    id bigserial NOT NULL,
    product_id int8 NOT NULL,
    discount_type varchar(50) NULL,
    discount_price numeric(12,2) NOT NULL DEFAULT 0,
    minimum_transaction numeric(12,2) NOT NULL DEFAULT 0,
    created_at timestamp NULL DEFAULT now(),
    created_by int8 NULL,
    updated_at timestamp NULL,
    updated_by int8 NULL,
    deleted_at timestamp NULL,
    deleted_by int8 NULL,
    CONSTRAINT promo_products_pkey PRIMARY KEY (id)
);