package user

import (
	"backend/internal/dao"
	"backend/internal/model/do"
	"backend/internal/model/entity"
	"context"
	"crypto/rand"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

const webauthnUserHandleLen = 32

// WebAuthnUser 實作 webauthn.User，包裝使用者與其所有 passkey
type WebAuthnUser struct {
	user        entity.Users
	credentials []webauthn.Credential
}

var _ webauthn.User = (*WebAuthnUser)(nil)

func (u *WebAuthnUser) WebAuthnID() []byte {
	return u.user.WebauthnUserHandle
}

// WebAuthnName 為登入識別（瀏覽器 passkey 選單上的帳號名稱）
func (u *WebAuthnUser) WebAuthnName() string {
	return u.user.Email
}

func (u *WebAuthnUser) WebAuthnDisplayName() string {
	return u.user.Username
}

func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}

// UserId 回傳使用者 ID
func (u *WebAuthnUser) UserId() int {
	return u.user.Id
}

// NewWebAuthnUser 依使用者 ID 載入使用者與其 passkeys；若尚無 user handle 會自動產生並寫入
func NewWebAuthnUser(ctx context.Context, userId int) (*WebAuthnUser, error) {
	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Scan(&user)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "使用者不存在")
	}

	if err = ensureWebAuthnUserHandle(ctx, &user); err != nil {
		return nil, err
	}
	return buildWebAuthnUser(ctx, user)
}

// NewWebAuthnUserByHandle 依 user handle 載入使用者與其 passkeys（Discoverable Login 使用）
func NewWebAuthnUserByHandle(ctx context.Context, handle []byte) (*WebAuthnUser, error) {
	if len(handle) == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "使用者不存在")
	}

	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().WebauthnUserHandle, handle).Scan(&user)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return nil, gerror.NewCode(gcode.CodeNotFound, "使用者不存在")
	}
	return buildWebAuthnUser(ctx, user)
}

// buildWebAuthnUser 載入使用者的所有 passkeys 並組成 WebAuthnUser
func buildWebAuthnUser(ctx context.Context, user entity.Users) (*WebAuthnUser, error) {
	rows, err := listPasskeyRows(ctx, user.Id)
	if err != nil {
		return nil, err
	}

	credentials := make([]webauthn.Credential, 0, len(rows))
	for _, row := range rows {
		credentials = append(credentials, CredentialFromEntity(row))
	}

	return &WebAuthnUser{user: user, credentials: credentials}, nil
}

// ensureWebAuthnUserHandle 確保使用者有 user handle（32 bytes 隨機值，不含個資、不可變）
// 以 IS NULL 為條件更新，避免同時請求時互相覆蓋；更新後重新讀取，確保取得的是資料庫中的值
func ensureWebAuthnUserHandle(ctx context.Context, user *entity.Users) error {
	if len(user.WebauthnUserHandle) > 0 {
		return nil
	}

	handle := make([]byte, webauthnUserHandleLen)
	if _, err := rand.Read(handle); err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "User handle 產生失敗")
	}

	cols := dao.Users.Columns()
	_, err := dao.Users.Ctx(ctx).
		Where(cols.Id, user.Id).
		WhereNull(cols.WebauthnUserHandle).
		Data(g.Map{cols.WebauthnUserHandle: handle}).
		Update()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "User handle 寫入失敗")
	}

	value, err := dao.Users.Ctx(ctx).Where(cols.Id, user.Id).Fields(cols.WebauthnUserHandle).Value()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "User handle 讀取失敗")
	}
	user.WebauthnUserHandle = value.Bytes()
	if len(user.WebauthnUserHandle) == 0 {
		return gerror.NewCode(gcode.CodeInternalError, "User handle 不存在")
	}
	return nil
}

// CredentialFromEntity 將資料庫紀錄轉成套件使用的 Credential
func CredentialFromEntity(row entity.WebauthnCredentials) webauthn.Credential {
	transports := make([]protocol.AuthenticatorTransport, 0, len(row.Transports))
	for _, t := range row.Transports {
		transports = append(transports, protocol.AuthenticatorTransport(t))
	}

	return webauthn.Credential{
		ID:              row.CredentialId,
		PublicKey:       row.PublicKey,
		AttestationType: row.AttestationType,
		Transport:       transports,
		Flags:           webauthn.NewCredentialFlags(protocol.AuthenticatorFlags(byte(row.Flags))),
		Authenticator: webauthn.Authenticator{
			AAGUID:    row.Aaguid,
			SignCount: uint32(row.SignCount), //nolint:gosec // 資料庫值來自 uint32，不會溢位
		},
	}
}

// CredentialToDo 將套件的 Credential 轉成可寫入資料庫的資料；name 為使用者自訂名稱
func CredentialToDo(userId int, credential *webauthn.Credential, name string) do.WebauthnCredentials {
	transports := make([]string, 0, len(credential.Transport))
	for _, t := range credential.Transport {
		transports = append(transports, string(t))
	}

	return do.WebauthnCredentials{
		UserId:          userId,
		CredentialId:    credential.ID,
		PublicKey:       credential.PublicKey,
		AttestationType: credential.AttestationType,
		Aaguid:          credential.Authenticator.AAGUID,
		SignCount:       credential.Authenticator.SignCount,
		Transports:      transports,
		Flags:           int(credential.Flags.ProtocolValue()),
		Name:            name,
		CreatedAt:       gtime.Now(),
	}
}
