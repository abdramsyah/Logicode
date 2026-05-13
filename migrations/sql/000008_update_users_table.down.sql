-- 1. Menghapus kolom baru pada tabel users
ALTER TABLE public.users
DROP COLUMN IF EXISTS username,
DROP COLUMN IF EXISTS phone_number,

-- 2. Menghapus kolom baru pada tabel roles
ALTER TABLE public.roles
DROP COLUMN IF EXISTS jobdesc,
DROP COLUMN IF EXISTS role_superior_id,
DROP COLUMN IF EXISTS status;

-- 3. Menghapus kolom baru pada tabel stores
ALTER TABLE public.stores
DROP COLUMN IF EXISTS city,
DROP COLUMN IF EXISTS province,
DROP COLUMN IF EXISTS zip_code,
DROP COLUMN IF EXISTS status;

-- Menghapus tipe data ENUM yang telah dibuat
DROP TYPE IF EXISTS role_statuses;
DROP TYPE IF EXISTS store_statuses;
