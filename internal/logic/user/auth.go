package user

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

var (
	ErrLoginWrong            = gerror.NewCode(gcode.CodeNotAuthorized, "信箱/密碼/TOTP錯誤")
	ErrLoginSecondFactorType = gerror.NewCode(gcode.CodeValidationFailed, "請輸入 TOTP 或復原碼其中一項")
)

// LoginResult 登入成功的結果
type LoginResult struct {
	AToken                 string
	RToken                 string
	Email                  string // 使用者信箱（寄安全通知信用）
	UsedRecoveryCode       bool   // 是否使用復原碼登入
	RecoveryCodesRemaining int    // 登入後剩餘未使用的復原碼數量
}

// Login 帳密 +（TOTP 或復原碼）登入
func Login(ctx context.Context, email, password, totp, recoveryCode, ip string) (*LoginResult, error) {
	useRecoveryCode := recoveryCode != ""
	if useRecoveryCode == (totp != "") {
		return nil, ErrLoginSecondFactorType
	}

	email = utility.NormalizeEmail(email)
	if err := checkLoginLocked(ctx, email, ip); err != nil {
		return nil, err
	}

	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Email, email).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		recordLoginFailure(ctx, email, ip)
		return nil, ErrLoginWrong
	}

	pwdCorrect, err := utility.VerifySecret(password, user.Password)
	if err != nil || !pwdCorrect {
		recordLoginFailure(ctx, email, ip)
		return nil, ErrLoginWrong
	}

	// 密碼正確後才驗證 TOTP / 復原碼
	var secondFactorOk bool
	if useRecoveryCode {
		secondFactorOk, err = VerifyAndUseRecoveryCode(ctx, user.Id, recoveryCode)
	} else {
		secondFactorOk, err = VerifyUserTotp(ctx, user.Id, user.TotpSecret, totp)
	}
	if err != nil {
		return nil, err
	}
	if !secondFactorOk {
		recordLoginFailure(ctx, email, ip)
		return nil, ErrLoginWrong
	}

	clearLoginFailures(ctx, email)

	remaining, err := CountRemainingRecoveryCodes(ctx, user.Id)
	if err != nil {
		return nil, err
	}

	aToken, rToken, err := GenAuthToken(user.Id)
	if err != nil {
		return nil, err
	}
	return &LoginResult{
		AToken:                 aToken,
		RToken:                 rToken,
		Email:                  user.Email,
		UsedRecoveryCode:       useRecoveryCode,
		RecoveryCodesRemaining: remaining,
	}, nil
}

func GenAuthToken(userId int) (aToken, rToken string, err error) {
	aToken, aErr := utility.GenToken(userId, utility.JwtPurposeAccess, time.Hour*2)
	rToken, rErr := utility.GenToken(userId, utility.JwtPurposeRefresh, time.Hour*24*7)
	if aErr != nil || rErr != nil {
		return "", "", gerror.NewCode(gcode.CodeInternalError, "Token 生成失敗")
	}
	return aToken, rToken, nil
}

// IsAdmin 檢查使用者是否為管理員；已軟刪除的使用者一律不是管理員
func IsAdmin(ctx context.Context, userId int) (isAdmin bool, err error) {
	cols := dao.Users.Columns()
	roleId, err := dao.Users.Ctx(ctx).Fields(cols.RoleId).Where(cols.Id, userId).Value()
	if err != nil {
		return false, err
	}
	return int(consts.RoleAdmin) == roleId.Int(), nil
}

func SetAuthCookies(r *ghttp.Request, aToken, rToken string) {
	r.Cookie.SetCookie("aToken", aToken, utility.JwtDomain, "/", 1*time.Hour, ghttp.CookieOptions{
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
		HttpOnly: true,
	})
	r.Cookie.SetCookie("rToken", rToken, utility.JwtDomain, "/", 7*24*time.Hour, ghttp.CookieOptions{
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
		HttpOnly: true,
	})
}
