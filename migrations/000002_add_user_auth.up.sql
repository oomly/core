ALTER TABLE users
    ADD COLUMN email text CONSTRAINT users_email_key UNIQUE,
    ADD COLUMN password_hash text,
    ADD CONSTRAINT users_credentials_pair CHECK ((email IS NULL) = (password_hash IS NULL));

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
