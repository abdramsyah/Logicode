CREATE TABLE sales (
    id BIGSERIAL,
    code VARCHAR(25) NOT NULL DEFAULT '',
    name VARCHAR(200) NULL DEFAULT '--',
    nik VARCHAR(16),
    npwp VARCHAR(16),
    alamat VARCHAR(200),
    telp VARCHAR(50),
    divisi int8,
    no_rekening VARCHAR(50),
    created_at timestamp DEFAULT now() NULL,
	created_by int8 NULL,
	updated_at timestamp NULL,
	updated_by int8 NULL,
	deleted_at timestamp NULL,
	deleted_by int8 NULL,
   	CONSTRAINT sales_pkey PRIMARY KEY (id),
   	UNIQUE (code)
);