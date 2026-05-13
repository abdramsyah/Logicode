CREATE TYPE pending_transactions_callback_statuses AS ENUM ('pending','success','failed');
CREATE TYPE pending_transactions_statuses AS ENUM ('pending','success','canceled');
CREATE TABLE public.pending_transactions (
    id bigserial NOT NULL,
    total numeric(12, 2) NOT NULL,
    total_discount numeric(12, 2) DEFAULT 0 NULL,
    net_value numeric(12, 2) NOT NULL,
    total_received numeric(12, 2) NOT NULL,
    balance_paid numeric(12, 2) DEFAULT 0 NULL,
    payment_method_id int8 NOT NULL,
    store_id int8 NOT NULL,
    provider_merchant_id int8 NULL,
    bank_refno varchar(50) NULL,
    qris_raw text NULL,
    bank_card_no varchar(50) NULL,
    qr_id varchar(128) NULL,
    customer_phone_number varchar(20) NULL,
    callback_status public."pending_transactions_callback_statuses" NOT NULL DEFAULT 'pending'::pending_transactions_callback_statuses,
    status public."pending_transactions_statuses" NOT NULL DEFAULT 'pending'::pending_transactions_statuses,
    created_at timestamp DEFAULT now() NULL,
    created_by int8 NULL,
    updated_at timestamp NULL,
    updated_by int8 NULL,
    CONSTRAINT pending_transactions_pkey PRIMARY KEY (id),
    CONSTRAINT pending_transactions_fk FOREIGN KEY (store_id) REFERENCES public.stores(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT pending_transactions_fk1 FOREIGN KEY (provider_merchant_id) REFERENCES public.provider_merchants(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT pending_transactions_fk2 FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT ON UPDATE RESTRICT
);