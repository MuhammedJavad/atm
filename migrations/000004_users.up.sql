CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT UNIQUE,
    password_hash TEXT,
    CHECK ((email IS NULL) = (password_hash IS NULL))
);
-- Preserve existing ownership with accounts that cannot log in.
INSERT INTO users (id) SELECT user_id FROM goals UNION SELECT user_id FROM tasks;
ALTER TABLE tasks ADD CONSTRAINT tasks_owner_fk FOREIGN KEY (user_id) REFERENCES users ON DELETE CASCADE;
ALTER TABLE goals ADD CONSTRAINT goals_owner_fk FOREIGN KEY (user_id) REFERENCES users ON DELETE CASCADE;
CREATE TABLE user_sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX ix_user_sessions_owner ON user_sessions (user_id);
