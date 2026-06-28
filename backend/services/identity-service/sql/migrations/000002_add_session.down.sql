DROP INDEX IF EXISTS idx_rt_session_id;
ALTER TABLE refresh_tokens DROP COLUMN IF EXISTS session_id;
