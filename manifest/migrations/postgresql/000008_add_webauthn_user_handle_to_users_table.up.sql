ALTER TABLE users
    ADD COLUMN webauthn_user_handle bytea UNIQUE;
