ALTER TABLE refresh_tokens ADD COLUMN session_id UUID NOT NULL DEFAULT gen_random_uuid();
CREATE INDEX idx_rt_session_id ON refresh_tokens(session_id);
