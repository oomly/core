DROP TABLE sessions;

ALTER TABLE users
    DROP CONSTRAINT users_credentials_pair,
    DROP COLUMN password_hash,
    DROP COLUMN email;
