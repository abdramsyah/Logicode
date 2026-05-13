CREATE TYPE stock_opname_product_calculations_sessions AS ENUM ('first','second');
CREATE TYPE stock_opname_product_calculations_location AS ENUM ('display', 'storage', 'online');
CREATE TABLE stock_opname_product_calculations (
    id bigserial NOT NULL,
    stock_opname_product_id int8 NOT NULL,
    location stock_opname_product_calculations_location NOT NULL DEFAULT 'display'::stock_opname_product_calculations_location,
    area varchar(150) NOT NULL,
    qty numeric(7, 3) NOT NULL,
    session stock_opname_product_calculations_sessions NOT NULL DEFAULT 'first'::stock_opname_product_calculations_sessions,
    created_at timestamp NULL DEFAULT now(),
    created_by int8 NULL,
    updated_at timestamp NULL,
    updated_by int8 NULL,
    CONSTRAINT stock_opname_product_calculations_pkey PRIMARY KEY (id)
);