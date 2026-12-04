COMMENT ON COLUMN users.totp_secret IS NULL;

ALTER TABLE users
    ALTER COLUMN totp_secret TYPE varchar(64);
