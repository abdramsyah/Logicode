CREATE TYPE orders_transaction_types AS ENUM ('sales','refund');
alter table orders add column transaction_type public."orders_transaction_types" NOT NULL DEFAULT 'sales'::orders_transaction_types;
alter table orders add column reference_order_id int8;
alter table orders add column has_refund bool default false;

alter table order_products add column is_refund bool default false;
alter table order_products add column refund_qty numeric(6,3);