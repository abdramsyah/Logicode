CREATE TABLE IF NOT EXISTS branch (
  id bigserial NOT NULL,
  kode VARCHAR(15),
  nama VARCHAR(50),
  alamat VARCHAR(47),
  max_piutang DECIMAL(15, 2) DEFAULT 0.00,
  saldo_piutang DECIMAL(15, 2) DEFAULT 0.00,
  nonpwp VARCHAR(50),
  pelanggan_kena_pajak VARCHAR(5) DEFAULT 'True',
  link VARCHAR(100),
  created_at timestamp DEFAULT now() NULL,
	created_by int8 NULL,
	updated_at timestamp NULL,
	updated_by int8 NULL,
	deleted_at timestamp NULL,
	deleted_by int8 NULL,
  CONSTRAINT branch_pkey PRIMARY KEY (id)
);
