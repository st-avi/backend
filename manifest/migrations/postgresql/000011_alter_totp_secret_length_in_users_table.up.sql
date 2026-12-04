ALTER TABLE users
    ALTER COLUMN totp_secret TYPE varchar(255);

COMMENT ON COLUMN users.totp_secret IS 'TOTP secret，AES-256-GCM 加密後存放（v1:base64(nonce + ciphertext)）';
