package user

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	reauthAttemptsWindow = 15 * time.Minute // 失敗次數的計算區間（同時也是鎖定時間）
	reauthMaxAttempts    = 5                // 區間內最多可嘗試次數
)

var (
	ErrReauthLocked            = gerror.NewCode(gcode.CodeSecurityReason, "嘗試次數過多，請 15 分鐘後再試")
	ErrReauthWrong             = gerror.NewCode(gcode.CodeValidationFailed, "密碼或 TOTP 錯誤")
	ErrReauthRecoveryCodeWrong = gerror.NewCode(gcode.CodeValidationFailed, "密碼或復原碼錯誤")
	ErrReauthSecondFactorType  = gerror.NewCode(gcode.CodeValidationFailed, "請輸入 TOTP 或復原碼其中一項")
)

func reauthAttemptsKey(userId int) string {
	return consts.CacheReauthAttempts + strconv.Itoa(userId)
}

// VerifyReauth 已登入狀態下的重新驗證（密碼 + TOTP），15 分鐘內錯 5 次即暫時鎖定
func VerifyReauth(ctx context.Context, userId int, password, totp string) error {
	_, err := verifyReauth(ctx, userId, password, ErrReauthWrong, func(user *entity.Users) (bool, error) {
		return VerifyUserTotp(ctx, user.Id, user.TotpSecret, totp)
	})
	return err
}

// VerifyReauthTotpOrRecoveryCode 重新驗證（密碼 +（TOTP 或復原碼）），只給重設驗證器使用
// 與 VerifyReauth 共用失敗次數鎖定；復原碼只比對、不標記為已使用（流程中斷時這組碼仍有效）
func VerifyReauthTotpOrRecoveryCode(ctx context.Context, userId int, password, totp, recoveryCode string) (*entity.Users, error) {
	useRecoveryCode := recoveryCode != ""
	if useRecoveryCode == (totp != "") {
		return nil, ErrReauthSecondFactorType
	}
	if useRecoveryCode {
		return verifyReauth(ctx, userId, password, ErrReauthRecoveryCodeWrong, func(user *entity.Users) (bool, error) {
			return VerifyRecoveryCode(ctx, user.Id, recoveryCode)
		})
	}
	return verifyReauth(ctx, userId, password, ErrReauthWrong, func(user *entity.Users) (bool, error) {
		return VerifyUserTotp(ctx, user.Id, user.TotpSecret, totp)
	})
}

// verifyReauth 重新驗證共用流程：檢查鎖定 → 驗證密碼 → 密碼正確後才驗證第二因素（verifySecondFactor）
// 失敗時回傳 wrongErr 並將失敗次數 +1；成功時清除失敗次數並回傳使用者資料
func verifyReauth(ctx context.Context, userId int, password string, wrongErr error, verifySecondFactor func(user *entity.Users) (bool, error)) (*entity.Users, error) {
	key := reauthAttemptsKey(userId)

	attempts, err := g.Redis().Get(ctx, key)
	if err != nil {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "重新驗證次數讀取失敗")
	}
	if attempts.Int() >= reauthMaxAttempts {
		return nil, ErrReauthLocked
	}

	var user entity.Users
	err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return nil, wrongErr
	}

	pwdCorrect, err := utility.VerifySecret(password, user.Password)
	if err != nil || !pwdCorrect {
		recordReauthFailure(ctx, key)
		return nil, wrongErr
	}

	// 密碼正確後才驗證 TOTP / 復原碼
	ok, err := verifySecondFactor(&user)
	if err != nil {
		return nil, err
	}
	if !ok {
		recordReauthFailure(ctx, key)
		return nil, wrongErr
	}

	if _, err = g.Redis().Del(ctx, key); err != nil {
		g.Log().Error(ctx, "重新驗證次數清除失敗: ", err)
	}
	return &user, nil
}

// recordReauthFailure 失敗次數 +1，第一次失敗時設定 15 分鐘 TTL
func recordReauthFailure(ctx context.Context, key string) {
	n, err := g.Redis().Incr(ctx, key)
	if err != nil {
		g.Log().Error(ctx, "重新驗證次數更新失敗: ", err)
		return
	}
	if n == 1 {
		if _, err = g.Redis().Expire(ctx, key, int64(reauthAttemptsWindow.Seconds())); err != nil {
			g.Log().Error(ctx, "重新驗證次數設定 TTL 失敗: ", err)
		}
	}
}
