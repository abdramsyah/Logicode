CREATE TYPE public."store_statuses" AS ENUM (
	'active',
	'inactive');
CREATE TABLE stores (
      id bigserial NOT NULL,
      name varchar(100) NOT NULL,
      store_code varchar(3) NULL,
      address varchar(255) NULL,
      created_at timestamp NULL DEFAULT now(),
      created_by int8 NULL,
      updated_at timestamp NULL,
      updated_by int8 NULL,
      deleted_at timestamp NULL,
      deleted_by int8 NULL,
      city varchar(100) NULL,
      province varchar(100) NULL,
      zip_code varchar(10) NULL,
      phone_number varchar(20) NULL,
      wa_number varchar(20) NULL,
      status public."store_statuses" NOT NULL DEFAULT 'active'::store_statuses,
      CONSTRAINT stores_pkey PRIMARY KEY (id)
);