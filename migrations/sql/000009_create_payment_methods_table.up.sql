CREATE TYPE payment_method_statuses AS ENUM ('active','inactive');
CREATE TABLE payment_methods (
    id bigserial NOT NULL,
    code varchar(50) NOT NULL,
    name varchar(100) NOT NULL,
    description varchar(255) NULL,
    status payment_method_statuses NOT NULL DEFAULT 'active'::payment_method_statuses,
    created_at timestamp NULL DEFAULT now(),
    created_by int8 NULL,
    updated_at timestamp NULL,
    updated_by int8 NULL,
    deleted_at timestamp NULL,
    deleted_by int8 NULL,
    CONSTRAINT payment_methods_pkey PRIMARY KEY (id)
);