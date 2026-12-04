CREATE TABLE webauthn_credentials
(
    id               serial PRIMARY KEY,
    user_id          integer     NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    credential_id    bytea       NOT NULL UNIQUE,
    public_key       bytea       NOT NULL,
    attestation_type varchar(32) NOT NULL DEFAULT '',
    aaguid           bytea       NOT NULL,
    sign_count       bigint      NOT NULL DEFAULT 0,
    transports       text[]      NOT NULL DEFAULT '{}',
    flags            smallint    NOT NULL DEFAULT 0,
    name             varchar(64) NOT NULL DEFAULT '',
    last_used_at     timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_webauthn_credentials_user_id ON webauthn_credentials (user_id);

COMMENT ON COLUMN webauthn_credentials.credential_id IS '登入時用來查詢的 credential ID';
COMMENT ON COLUMN webauthn_credentials.public_key IS 'COSE 格式公鑰';
COMMENT ON COLUMN webauthn_credentials.aaguid IS '驗證器型號識別';
COMMENT ON COLUMN webauthn_credentials.sign_count IS '簽章計數，同步型 passkey 常為 0';
COMMENT ON COLUMN webauthn_credentials.transports IS 'usb / nfc / ble / internal / hybrid';
COMMENT ON COLUMN webauthn_credentials.flags IS '驗證器 flags（UP/UV/BE/BS）原始值';
COMMENT ON COLUMN webauthn_credentials.name IS '使用者自訂名稱';
