package user

import (
	"backend/utility"
	"context"
	"encoding/json"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// saveWebAuthnSession 將 begin 階段產生的 challenge 暫存
func saveWebAuthnSession(ctx context.Context, key string, session *webauthn.SessionData) error {
	data, err := json.Marshal(session)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "WebAuthn session 序列化失敗")
	}
	err = g.Redis().SetEX(ctx, key, data, int64(utility.WebAuthnSessionTTL.Seconds()))
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "WebAuthn session 儲存失敗")
	}
	return nil
}

// takeWebAuthnSession 取出並刪除 challenge（一次性使用，防止重放）
func takeWebAuthnSession(ctx context.Context, key string) (*webauthn.SessionData, error) {
	value, err := g.Redis().GetDel(ctx, key)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "WebAuthn session 讀取失敗")
	}
	if value.IsNil() || value.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "Passkey 驗證已過期，請重新操作")
	}

	var session webauthn.SessionData
	if err = json.Unmarshal(value.Bytes(), &session); err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "WebAuthn session 解析失敗")
	}
	return &session, nil
}
