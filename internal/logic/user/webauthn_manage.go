package user

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"context"
	"strings"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// listPasskeyRows 取得使用者的所有 passkey 紀錄
func listPasskeyRows(ctx context.Context, userId int) ([]entity.WebauthnCredentials, error) {
	var rows []entity.WebauthnCredentials
	cols := dao.WebauthnCredentials.Columns()
	err := dao.WebauthnCredentials.Ctx(ctx).
		Where(cols.UserId, userId).
		OrderAsc(cols.Id).
		Scan(&rows)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 讀取失敗")
	}
	return rows, nil
}

// ListPasskeys 列出使用者的 passkeys
func ListPasskeys(ctx context.Context, userId int) ([]entity.WebauthnCredentials, error) {
	return listPasskeyRows(ctx, userId)
}

// normalizePasskeyName 整理使用者輸入的名稱，空白時使用預設名稱
func normalizePasskeyName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return consts.PasskeyDefaultName
	}
	return name
}

// savePasskey 新增 passkey 紀錄，回傳實際儲存的名稱
func savePasskey(ctx context.Context, userId int, credential *webauthn.Credential, name string) (string, error) {
	name = normalizePasskeyName(name)
	_, err := dao.WebauthnCredentials.Ctx(ctx).Data(CredentialToDo(userId, credential, name)).Insert()
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 儲存失敗")
	}
	return name, nil
}

// updatePasskeyAfterLogin 登入成功後更新簽章計數、旗標與最後使用時間
func updatePasskeyAfterLogin(ctx context.Context, credential *webauthn.Credential) error {
	cols := dao.WebauthnCredentials.Columns()
	_, err := dao.WebauthnCredentials.Ctx(ctx).
		Where(cols.CredentialId, credential.ID).
		Data(g.Map{
			cols.SignCount:  credential.Authenticator.SignCount,
			cols.Flags:      int(credential.Flags.ProtocolValue()),
			cols.LastUsedAt: gtime.Now(),
		}).
		Update()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 更新失敗")
	}
	return nil
}

// RenamePasskey 重新命名 passkey，僅能修改自己的
func RenamePasskey(ctx context.Context, userId, id int, name string) error {
	cols := dao.WebauthnCredentials.Columns()
	result, err := dao.WebauthnCredentials.Ctx(ctx).
		Where(cols.Id, id).
		Where(cols.UserId, userId).
		Data(g.Map{cols.Name: normalizePasskeyName(name)}).
		Update()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 更新失敗")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 更新失敗")
	}
	if affected == 0 {
		return gerror.NewCode(gcode.CodeNotFound, "找不到 Passkey")
	}
	return nil
}

// DeletePasskey 刪除 passkey，僅能刪除自己的，回傳被刪除的 passkey 名稱
func DeletePasskey(ctx context.Context, userId, id int) (string, error) {
	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Scan(&user)
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return "", gerror.NewCode(gcode.CodeNotFound, "使用者不存在")
	}
	if user.Password == "" || user.TotpSecret == "" {
		return "", gerror.NewCode(gcode.CodeBusinessValidationFailed, "帳號尚未設定密碼與 TOTP，無法刪除 Passkey")
	}

	cols := dao.WebauthnCredentials.Columns()
	// 先讀出名稱供通知信使用
	var row entity.WebauthnCredentials
	err = dao.WebauthnCredentials.Ctx(ctx).
		Where(cols.Id, id).
		Where(cols.UserId, userId).
		Scan(&row)
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 讀取失敗")
	}
	if row.Id == 0 {
		return "", gerror.NewCode(gcode.CodeNotFound, "找不到 Passkey")
	}

	result, err := dao.WebauthnCredentials.Ctx(ctx).
		Where(cols.Id, id).
		Where(cols.UserId, userId).
		Delete()
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 刪除失敗")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "Passkey 刪除失敗")
	}
	if affected == 0 {
		return "", gerror.NewCode(gcode.CodeNotFound, "找不到 Passkey")
	}
	return row.Name, nil
}
