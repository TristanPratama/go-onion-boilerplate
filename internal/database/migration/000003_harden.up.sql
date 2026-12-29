BEGIN;
-- Existing invalid or duplicate records abort this transaction without data loss.
ALTER TABLE users ALTER COLUMN created_at SET NOT NULL, ALTER COLUMN updated_at SET NOT NULL,
 ADD CONSTRAINT users_email_valid CHECK (char_length(email) BETWEEN 3 AND 254 AND email=btrim(email) AND position('@' IN email)>1),
 ADD CONSTRAINT users_password_required CHECK (btrim(password)<>'');
CREATE UNIQUE INDEX users_active_email ON users(email) WHERE deleted_at IS NULL;
ALTER TABLE todos ADD CONSTRAINT todos_required CHECK (btrim(title)<>'' AND btrim(description)<>'');
COMMIT;
