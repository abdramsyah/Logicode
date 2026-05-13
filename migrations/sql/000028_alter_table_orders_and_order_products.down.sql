alter table orders drop column transaction_type;
alter table orders drop column reference_order_id;
DROP TYPE orders_transaction_types;

alter table order_products drop column is_refund;
alter table order_products drop column refund_qty;