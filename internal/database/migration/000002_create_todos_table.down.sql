-- Drop foreign key constraint explicitly (optional, as it will be dropped with the table)
ALTER TABLE IF EXISTS todos DROP CONSTRAINT IF EXISTS fk_todos_user_id;

-- Drop the index
DROP INDEX IF EXISTS idx_todos_user_id;

-- Drop the table
DROP TABLE IF EXISTS todos;