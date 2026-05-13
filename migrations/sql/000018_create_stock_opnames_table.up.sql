CREATE TYPE stock_opname_statuses AS ENUM ('first_calculation','second_calculation','done');
CREATE TABLE stock_opnames (
    id bigserial NOT NULL,
    store_id int8 NOT NULL,
    stock_opname_date date NOT NULL,
    status stock_opname_statuses NOT NULL DEFAULT 'first_calculation'::stock_opname_statuses,
    created_at timestamp NULL DEFAULT now(),
    created_by int8 NULL,
    updated_at timestamp NULL,
    updated_by int8 NULL,
    deleted_at timestamp NULL,
    deleted_by int8 NULL,
    CONSTRAINT stock_opnames_pkey PRIMARY KEY (id)
);