-- Izinkan password_hash NULL untuk user yang login via Google OAuth.
-- User Google tidak punya password tradisional.
BEGIN;

ALTER TABLE public.users ALTER COLUMN password_hash DROP NOT NULL;

COMMIT;
