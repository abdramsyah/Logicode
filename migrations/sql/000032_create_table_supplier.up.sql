CREATE TABLE supplier (
    id BIGSERIAL NOT NULL,
    kode VARCHAR(25) NOT NULL DEFAULT '' UNIQUE,
    nama VARCHAR(50),
    alamat VARCHAR(200),
    saldo_piutang NUMERIC(15, 2) DEFAULT 0.00,
    tgl_saldo DATE,
    nomor VARCHAR(50),
    telp VARCHAR(25),
    fax VARCHAR(25),
    email VARCHAR(50),
    no_npwp VARCHAR(50),
    tampil BOOLEAN DEFAULT FALSE,
    kota VARCHAR(50),
    alamat2 VARCHAR(200),
    contact VARCHAR(50),
    saldo_deposit NUMERIC(15, 2) DEFAULT 0.00,
    created_at TIMESTAMP DEFAULT NOW(),
    created_by INT8,
    updated_at TIMESTAMP,
    updated_by INT8,
    deleted_at TIMESTAMP,
    deleted_by INT8,    
    CONSTRAINT supplier_pkey PRIMARY KEY (id)
);

-- CREATE INDEX idx_kdgrouphrg ON supplier (kdgrouphrg);
