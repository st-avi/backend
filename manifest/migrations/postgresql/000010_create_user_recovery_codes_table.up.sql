CREATE TABLE user_recovery_codes
(
    id         serial PRIMARY KEY,
    user_id    integer      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code_hash  varchar(128) NOT NULL,
    used_at    timestamptz,
    created_at timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX idx_user_recovery_codes_user_id ON user_recovery_codes (user_id);

COMMENT ON COLUMN user_recovery_codes.code_hash IS '復原碼 argon2id 雜湊（正規化後：小寫、去除 - 與空白）';
COMMENT ON COLUMN user_recovery_codes.used_at IS '使用時間，NULL 表示尚未使用';
