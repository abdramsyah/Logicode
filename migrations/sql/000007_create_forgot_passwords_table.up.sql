CREATE TABLE public.forgot_passwords (
    email varchar(255) NOT NULL,
    "token" varchar(255) NOT NULL,
    created_at timestamp NULL DEFAULT now(),
    counter int2 NULL DEFAULT 1
);