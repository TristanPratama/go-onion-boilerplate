BEGIN;
ALTER TABLE todos DROP CONSTRAINT todos_required;
DROP INDEX users_active_email;
ALTER TABLE users DROP CONSTRAINT users_email_valid, DROP CONSTRAINT users_password_required,
 ALTER COLUMN created_at DROP NOT NULL, ALTER COLUMN updated_at DROP NOT NULL;
COMMIT;
