-- CREATE TABLE orders (
--     id bigserial NOT NULL,
--     order_no varchar(13) NOT NULL,
--     total numeric(12,2) NOT NULL,
--     total_discount numeric(12,2) NULL DEFAULT 0,
--     net_value numeric(12,2) NOT NULL,
--     total_received numeric(12,2) NOT NULL,
--     balance_paid numeric(12,2) NULL DEFAULT 0,
--     inclusive_bill_amount numeric(12,2) NULL DEFAULT 0,
--     inclusive_total_tax numeric(12,2) NULL DEFAULT 0,
--     non_taxable_bill_amount numeric(12,2) NULL DEFAULT 0,
--     payment_method_id int8 NOT NULL,
--     store_id int8 NOT NULL,
--     provider_merchants_id int8 NULL,
--     bank_refno varchar(50) NULL,
--     qris_raw text NULL,
--     bank_card_no varchar(50) NULL,
--     created_at timestamp NULL DEFAULT now(),
--     created_by int8 NULL,
--     CONSTRAINT orders_pkey PRIMARY KEY (id),
--     CONSTRAINT orders_fk FOREIGN KEY (store_id) REFERENCES public.stores(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
--     CONSTRAINT orders_fk1 FOREIGN KEY (provider_merchant_id) REFERENCES public.provider_merchants(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
--     CONSTRAINT orders_fk2 FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT ON UPDATE RESTRICT
-- );

-- CREATE TABLE order_products (
--     id bigserial NOT NULL,
--     order_id int8 NOT NULL,
--     item_code varchar(50) NOT NULL,
--     barcode varchar(50) NOT NULL,
--     item_short_name varchar(150) NOT NULL,
--     item_long_name varchar(255) NOT NULL,
--     sales_unit varchar(50) NOT NULL,
--     tax_category varchar(50) NOT NULL,
--     tax_value int8 NOT NULL,
--     selling_price numeric(12,2) NOT NULL DEFAULT 0,
--     discount_type varchar(50) NULL,
--     discount_price numeric(12,2) NOT NULL DEFAULT 0,
--     qty numeric(6, 3) NOT NULL,
--     total_price numeric(12,2) NOT NULL DEFAULT 0,
--     total_discount numeric(12,2) NULL DEFAULT 0,
--     total_tax numeric(12,2) NULL DEFAULT 0,
--     CONSTRAINT order_products_pkey PRIMARY KEY (id),
--     CONSTRAINT order_products_fk FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT ON UPDATE RESTRICT
-- );


CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    order_code VARCHAR(25) NOT NULL UNIQUE, -- Kode unik untuk setiap order
    customer_id BIGINT NOT NULL,           -- Referensi ke ID pelanggan
    order_date TIMESTAMP NOT NULL DEFAULT now(), -- Tanggal order dibuat
    status VARCHAR(20) NOT NULL DEFAULT 'pending', -- Status order (pending, paid, shipped, canceled, etc.)
    payment_method VARCHAR(20) NOT NULL,   -- Metode pembayaran (cash, card, transfer, e-wallet, etc.)
    total_amount DECIMAL(15, 2) NOT NULL, -- Total nominal pesanan
    discount DECIMAL(15, 2) DEFAULT 0.00, -- Diskon pada pesanan
    tax DECIMAL(15, 2) DEFAULT 0.00,      -- Pajak pada pesanan
    shipping_fee DECIMAL(15, 2) DEFAULT 0.00, -- Biaya pengiriman
    grand_total DECIMAL(15, 2) NOT NULL,  -- Total akhir setelah diskon, pajak, dan ongkir
    shipping_address TEXT NOT NULL,       -- Alamat pengiriman
    notes TEXT,                           -- Catatan tambahan untuk pesanan
    created_at TIMESTAMP DEFAULT now(),   -- Timestamp saat order dibuat
    created_by BIGINT,                    -- ID pengguna yang membuat order
    updated_at TIMESTAMP,                 -- Timestamp terakhir kali diperbarui
    updated_by BIGINT,                    -- ID pengguna yang memperbarui order
    deleted_at TIMESTAMP,                 -- Timestamp jika order dihapus
    deleted_by BIGINT                     -- ID pengguna yang menghapus order
);