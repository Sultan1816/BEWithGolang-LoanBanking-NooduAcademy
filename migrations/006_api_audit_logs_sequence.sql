-- Menambahkan sequence auto-increment untuk tabel api_audit_logs pada kolom id
BEGIN;

CREATE SEQUENCE IF NOT EXISTS api_audit_logs_id_seq;
ALTER TABLE public.api_audit_logs ALTER COLUMN id SET DEFAULT nextval('api_audit_logs_id_seq');
ALTER SEQUENCE api_audit_logs_id_seq OWNED BY public.api_audit_logs.id;

COMMIT;
