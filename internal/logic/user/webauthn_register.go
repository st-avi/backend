package user

import (
	"backend/internal/consts"
	"backend/utility"
	"context"
	"strconv"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func passkeyRegisterKey(userId int) string {
	return consts.CacheWebauthnRegister + strconv.Itoa(userId)
}

// BeginPasskeyRegistration 開始註冊 passkey：重新驗證密碼 + TOTP，並回傳給瀏覽器的 options
func BeginPasskeyRegistration(ctx context.Context, userId int, password, totp string) (*protocol.CredentialCreation, error) {
	if !VerifyReauth(ctx, userId, password, totp) {
		// 已登入的端點不回 401（401 代表 token 無效，前端會據此導向登入），改用 422
		return nil, gerror.NewCode(gcode.CodeValidationFailed, "密碼或 TOTP 錯誤")
	}

	waUser, err := NewWebAuthnUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	if len(waUser.credentials) >= consts.PasskeyMaxPerUser {
		return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "Passkey 數量已達上限")
	}

	// 排除已註冊的 credential，避免同一把驗證器重複註冊
	creation, session, err := utility.WebAuthn.BeginRegistration(
		waUser,
		webauthn.WithExclusions(webauthn.Credentials(waUser.credentials).CredentialDescriptors()),
	)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 註冊初始化失敗")
	}

	if err = saveWebAuthnSession(ctx, passkeyRegisterKey(userId), session); err != nil {
		return nil, err
	}
	return creation, nil
}

// FinishPasskeyRegistration 完成註冊：驗證瀏覽器回傳的資料並儲存 credential
func FinishPasskeyRegistration(ctx context.Context, userId int, body []byte, name string) error {
	session, err := takeWebAuthnSession(ctx, passkeyRegisterKey(userId))
	if err != nil {
		if gerror.Code(err) == gcode.CodeNotAuthorized {
			return gerror.NewCode(gcode.CodeValidationFailed, "Passkey 註冊已過期，請重新操作")
		}
		return err
	}

	waUser, err := NewWebAuthnUser(ctx, userId)
	if err != nil {
		return err
	}
	if len(waUser.credentials) >= consts.PasskeyMaxPerUser {
		return gerror.NewCode(gcode.CodeBusinessValidationFailed, "Passkey 數量已達上限")
	}

	parsed, err := protocol.ParseCredentialCreationResponseBytes(body)
	if err != nil {
		return gerror.NewCode(gcode.CodeValidationFailed, "Passkey 註冊資料格式錯誤")
	}

	credential, err := utility.WebAuthn.CreateCredential(waUser, *session, parsed)
	if err != nil {
		return gerror.NewCode(gcode.CodeValidationFailed, "Passkey 註冊驗證失敗")
	}

	if err = savePasskey(ctx, userId, credential, name); err != nil {
		return err
	}
	return nil
}
