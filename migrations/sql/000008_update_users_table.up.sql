-- 1. Menambahkan kolom baru pada tabel users
ALTER TABLE public.users
ADD COLUMN username varchar(100) NULL,
ADD COLUMN phone_number varchar(15) NULL,

-- 2. Menambahkan kolom baru pada tabel roles
CREATE TYPE role_statuses AS ENUM ('active','inactive');
ALTER TABLE public.roles
ADD COLUMN jobdesc varchar(255) NULL,
ADD COLUMN role_superior_id int NULL,
ADD COLUMN status role_statuses NOT NULL DEFAULT 'active'::role_statuses;

-- 3. Menambahkan kolom baru pada tabel stores
CREATE TYPE store_statuses AS ENUM ('active','inactive');
ALTER TABLE public.stores
ADD COLUMN city varchar(100) NULL,
ADD COLUMN province varchar(100) NULL,
ADD COLUMN zip_code varchar(10) NULL,
ADD COLUMN status store_statuses NOT NULL DEFAULT 'active'::store_statuses;
