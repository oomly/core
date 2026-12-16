ALTER TABLE users
    ADD CONSTRAINT users_username_length CHECK (char_length(username) BETWEEN 1 AND 64) NOT VALID,
    ADD CONSTRAINT users_display_name_length CHECK (char_length(display_name) BETWEEN 1 AND 100) NOT VALID;
