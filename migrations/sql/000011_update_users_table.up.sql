-- 1. Menambahkan kolom baru pada tabel users
ALTER TABLE public.users
ADD COLUMN employee_id varchar(100) NULL;
CREATE INDEX users_employee_id_idx ON users USING btree ("employee_id");
