CREATE TABLE public.refund_histories (
    id bigserial NOT NULL,
    order_id int8 NOT NULL,
    reference_order_id int8 NOT NULL,
    customer_name varchar(150),
    customer_phone_number varchar(20),
    customer_address varchar(255),
    note text,
    refund_amount numeric(12,2) NOT NULL,
    balance_paid numeric(12,2),
    created_at timestamp DEFAULT now() NULL,
    created_by int8 NULL,
    CONSTRAINT refund_histories_pkey PRIMARY KEY (id),
    CONSTRAINT refund_histories_fk FOREIGN KEY (order_id) REFERENCES public.orders(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT refund_histories_fk1 FOREIGN KEY (reference_order_id) REFERENCES public.orders(id) ON DELETE RESTRICT ON UPDATE RESTRICT
);