package user

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/do"
	"backend/utility"
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	TotpResetTTL             = 15 * time.Minute // 重設驗證器 begin → finish 之間的有效時間
	totpResetTotpMaxAttempts = 5                // finish 最多可嘗試輸入 TOTP 的次數
)

var (
	ErrTotpResetExpired   = gerror.NewCode(gcode.CodeValidationFailed, "重設驗證器流程已過期，請重新開始")
	ErrTotpResetTotpWrong = gerror.NewCode(gcode.CodeValidationFailed, "TOTP 錯誤")
)

func totpResetKey(userId int) string {
	return consts.CacheTotpReset + strconv.Itoa(userId)
}

func totpResetAttemptsKey(userId int) string {
	return consts.CacheTotpResetAttempts + strconv.Itoa(userId)
}

// BeginResetTotp 重新驗證（密碼 +（TOTP 或復原碼））後產生新的 TOTP secret，加密後暫存 15 分鐘
// 重複呼叫會覆蓋先前暫存的 secret 並重置嘗試次數
func BeginResetTotp(ctx context.Context, userId int, password, totp, recoveryCode string) (totpQR, totpSecret string, err error) {
	user, err := VerifyReauthTotpOrRecoveryCode(ctx, userId, password, totp, recoveryCode)
	if err != nil {
		return "", "", err
	}

	totpSecret, totpQR, err = utility.GenTotp(user.Email)
	if err != nil {
		return "", "", gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 產生失敗")
	}
	encryptedSecret, err := utility.EncryptTotpSecret(totpSecret)
	if err != nil {
		return "", "", gerror.WrapCode(gcode.CodeInternalError, err, "TOTP secret 加密失敗")
	}

	if _, err = g.Redis().Del(ctx, totpResetAttemptsKey(userId)); err != nil {
		return "", "", gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 嘗試次數重置失敗")
	}
	if err = g.Redis().SetEX(ctx, totpResetKey(userId), encryptedSecret, int64(TotpResetTTL.Seconds())); err != nil {
		return "", "", gerror.WrapCode(gcode.CodeInternalError, err, "重設驗證器資料儲存失敗")
	}
	return totpQR, totpSecret, nil
}

// FinishResetTotp 驗證新驗證器的 TOTP 後替換 totp_secret，並作廢所有舊復原碼、換發新的 10 組
// 回傳復原碼原文（只會出現這一次）；撤銷 session、重新簽發 token 與寄通知信由呼叫端處理
func FinishResetTotp(ctx context.Context, userId int, totpCode string) (recoveryCodes []string, err error) {
	sessionKey := totpResetKey(userId)
	attemptsKey := totpResetAttemptsKey(userId)

	value, err := g.Redis().Get(ctx, sessionKey)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "重設驗證器資料讀取失敗")
	}
	if value.IsNil() || value.IsEmpty() {
		return nil, ErrTotpResetExpired
	}
	encryptedSecret := value.String()

	// TOTP 嘗試次數上限，超過即作廢流程，需重新驗證
	attempts, err := g.Redis().Incr(ctx, attemptsKey)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 嘗試次數更新失敗")
	}
	if attempts == 1 {
		if _, err = g.Redis().Expire(ctx, attemptsKey, int64(TotpResetTTL.Seconds())); err != nil {
			return nil, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 嘗試次數設定失敗")
		}
	}
	if attempts > totpResetTotpMaxAttempts {
		clearTotpReset(ctx, userId)
		return nil, ErrTotpResetExpired
	}

	// 驗證成功會標記這組碼已使用：防重放，也避免並行的 finish 重複換發復原碼
	ok, err := VerifyUserTotp(ctx, userId, encryptedSecret, totpCode)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTotpResetTotpWrong
	}

	recoveryCodes, recoveryHashes, err := utility.GenRecoveryCodes()
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "復原碼產生失敗")
	}

	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.Users.Columns()
		result, err := dao.Users.Ctx(ctx).TX(tx).Where(cols.Id, userId).Data(g.Map{cols.TotpSecret: encryptedSecret}).Update()
		if err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "TOTP secret 更新失敗")
		}
		if n, _ := result.RowsAffected(); n == 0 {
			return ErrUserNotFound
		}

		rcCols := dao.UserRecoveryCodes.Columns()
		if _, err = dao.UserRecoveryCodes.Ctx(ctx).TX(tx).Where(rcCols.UserId, userId).Delete(); err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "舊復原碼刪除失敗")
		}

		rows := make([]do.UserRecoveryCodes, 0, len(recoveryHashes))
		for _, hash := range recoveryHashes {
			rows = append(rows, do.UserRecoveryCodes{UserId: userId, CodeHash: hash})
		}
		if _, err = dao.UserRecoveryCodes.Ctx(ctx).TX(tx).Data(rows).Insert(); err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "復原碼寫入失敗")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	clearTotpReset(ctx, userId)
	return recoveryCodes, nil
}

// clearTotpReset 清除暫存的新 TOTP secret 與嘗試次數
func clearTotpReset(ctx context.Context, userId int) {
	if _, err := g.Redis().Del(ctx, totpResetKey(userId), totpResetAttemptsKey(userId)); err != nil {
		g.Log().Error(ctx, "清理重設驗證器資料失敗: ", err)
	}
}
