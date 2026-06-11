CREATE UNIQUE INDEX IF NOT EXISTS idx_todos_title_unique ON todos (title) WHERE deleted_at IS NULL;
