package user

import (
	"backend/internal/consts"
	"backend/utility"
	"context"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/guid"
)

const passkeyLoginFailedMsg = "Passkey 驗證失敗"

// BeginPasskeyLogin 開始 passkey 登入（Discoverable Login，不需先輸入帳號）
func BeginPasskeyLogin(ctx context.Context) (sessionId string, assertion *protocol.CredentialAssertion, err error) {
	assertion, session, err := utility.WebAuthn.BeginDiscoverableLogin()
	if err != nil {
		return "", nil, gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 登入初始化失敗")
	}

	sessionId = guid.S()
	if err = saveWebAuthnSession(ctx, consts.CacheWebauthnLogin+sessionId, session); err != nil {
		return "", nil, err
	}
	return sessionId, assertion, nil
}

func FinishPasskeyLogin(ctx context.Context, sessionId string, body []byte) (userId int, err error) {
	session, err := takeWebAuthnSession(ctx, consts.CacheWebauthnLogin+sessionId)
	if err != nil {
		return 0, err
	}

	parsed, err := protocol.ParseCredentialRequestResponseBytes(body)
	if err != nil {
		return 0, gerror.NewCode(gcode.CodeNotAuthorized, passkeyLoginFailedMsg)
	}

	handler := func(rawID, userHandle []byte) (webauthn.User, error) {
		return NewWebAuthnUserByHandle(ctx, userHandle)
	}
	waUser, credential, err := utility.WebAuthn.ValidatePasskeyLogin(handler, *session, parsed)
	if err != nil {
		return 0, gerror.NewCode(gcode.CodeNotAuthorized, passkeyLoginFailedMsg)
	}
	user, ok := waUser.(*WebAuthnUser)
	if !ok {
		return 0, gerror.NewCode(gcode.CodeInternalError)
	}

	// 簽章計數倒退代表驗證器可能被複製，拒絕登入
	if credential.Authenticator.CloneWarning {
		return 0, gerror.NewCode(gcode.CodeNotAuthorized, passkeyLoginFailedMsg)
	}

	if err = updatePasskeyAfterLogin(ctx, credential); err != nil {
		return 0, err
	}
	return user.UserId(), nil
}
