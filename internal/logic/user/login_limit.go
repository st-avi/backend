package user

import (
	"backend/internal/consts"
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	loginAttemptsWindow   = 15 * time.Minute // 失敗次數的計算區間（自第一次失敗起算，同時也是鎖定時間上限）
	loginMaxAttemptsEmail = 10               // 同一個 email 在區間內最多可失敗次數
	loginMaxAttemptsIp    = 50               // 同一個 IP 在區間內最多可失敗次數
)

var ErrLoginLocked = gerror.NewCode(gcode.CodeSecurityReason, "登入失敗次數過多，請稍後再試")

func loginAttemptsEmailKey(email string) string {
	return consts.CacheLoginAttemptsEmail + email
}

func loginAttemptsIpKey(ip string) string {
	return consts.CacheLoginAttemptsIp + ip
}

// checkLoginLocked 檢查 email 或 IP 是否已達失敗上限；已鎖定時回 ErrLoginLocked（→ 429）
// 必須在驗證密碼之前呼叫，避免鎖定後仍在執行 argon2 運算
func checkLoginLocked(ctx context.Context, email, ip string) error {
	emailAttempts, err := g.Redis().Get(ctx, loginAttemptsEmailKey(email))
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "登入失敗次數讀取失敗")
	}
	if emailAttempts.Int() >= loginMaxAttemptsEmail {
		return ErrLoginLocked
	}
	if ip == "" {
		return nil
	}
	ipAttempts, err := g.Redis().Get(ctx, loginAttemptsIpKey(ip))
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "登入失敗次數讀取失敗")
	}
	if ipAttempts.Int() >= loginMaxAttemptsIp {
		return ErrLoginLocked
	}
	return nil
}

// recordLoginFailure email 與 IP 的失敗次數各 +1
func recordLoginFailure(ctx context.Context, email, ip string) {
	incrWithTTL(ctx, loginAttemptsEmailKey(email))
	if ip != "" {
		incrWithTTL(ctx, loginAttemptsIpKey(ip))
	}
}

// clearLoginFailures 登入成功後清除該 email 的失敗次數（IP 計數保留，避免同一 IP 輪流猜多個帳號時被重置）
func clearLoginFailures(ctx context.Context, email string) {
	if _, err := g.Redis().Del(ctx, loginAttemptsEmailKey(email)); err != nil {
		g.Log().Error(ctx, "登入失敗次數清除失敗: ", err)
	}
}

// incrWithTTL 計數 +1，第一次時設定 TTL
func incrWithTTL(ctx context.Context, key string) {
	n, err := g.Redis().Incr(ctx, key)
	if err != nil {
		g.Log().Error(ctx, "登入失敗次數更新失敗: ", err)
		return
	}
	if n == 1 {
		if _, err = g.Redis().Expire(ctx, key, int64(loginAttemptsWindow.Seconds())); err != nil {
			g.Log().Error(ctx, "登入失敗次數設定 TTL 失敗: ", err)
		}
	}
}
