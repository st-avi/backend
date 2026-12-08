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
	ErrReauthLocked = gerror.NewCode(gcode.CodeSecurityReason, "嘗試次數過多，請 15 分鐘後再試")
	ErrReauthWrong  = gerror.NewCode(gcode.CodeValidationFailed, "密碼或 TOTP 錯誤")
)

func reauthAttemptsKey(userId int) string {
	return consts.CacheReauthAttempts + strconv.Itoa(userId)
}

// VerifyReauth 已登入狀態下的重新驗證（密碼 + TOTP），15 分鐘內錯 5 次即暫時鎖定
//   - 已鎖定：ErrReauthLocked（CodeSecurityReason → 429），不會驗證密碼
//   - 密碼或 TOTP 錯誤：ErrReauthWrong（CodeValidationFailed → 422），失敗次數 +1
//   - 成功：nil，並清除失敗次數
func VerifyReauth(ctx context.Context, userId int, password, totp string) error {
	key := reauthAttemptsKey(userId)

	attempts, err := g.Redis().Get(ctx, key)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "重新驗證次數讀取失敗")
	}
	if attempts.Int() >= reauthMaxAttempts {
		return ErrReauthLocked
	}

	var user entity.Users
	err = dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return ErrReauthWrong
	}

	pwdCorrect, err := utility.VerifySecret(password, user.Password)
	if err != nil || !pwdCorrect {
		recordReauthFailure(ctx, key)
		return ErrReauthWrong
	}

	// 密碼正確後才驗證 TOTP，避免不知道密碼的人把正確的 TOTP 碼標記為已使用
	totpCorrect, err := VerifyUserTotp(ctx, user.Id, user.TotpSecret, totp)
	if err != nil {
		return err
	}
	if !totpCorrect {
		recordReauthFailure(ctx, key)
		return ErrReauthWrong
	}

	if _, err = g.Redis().Del(ctx, key); err != nil {
		g.Log().Error(ctx, "重新驗證次數清除失敗: ", err)
	}
	return nil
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
