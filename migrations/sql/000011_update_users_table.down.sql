-- 1. Menghapus kolom baru pada tabel users
ALTER TABLE public.users
DROP COLUMN IF EXISTS employee_id;
