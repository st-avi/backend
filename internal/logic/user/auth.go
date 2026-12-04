package user

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"
	"net/http"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func Login(ctx context.Context, email, password, totp string) (aToken, rToken string, err error) {
	var user entity.Users
	err = dao.Users.Ctx(ctx).Where("email", email).Scan(&user)
	if err != nil {
		return "", "", gerror.NewCode(gcode.CodeNotAuthorized, "信箱/密碼/TOTP錯誤")
	}

	pwdCorrect, err := utility.VerifySecret(password, user.Password)
	if err != nil || !pwdCorrect {
		return "", "", gerror.NewCode(gcode.CodeNotAuthorized, "信箱/密碼/TOTP錯誤")
	}

	// 密碼正確後才驗證 TOTP，避免不知道密碼的人把正確的 TOTP 碼標記為已使用
	totpCorrect, err := VerifyUserTotp(ctx, user.Id, user.TotpSecret, totp)
	if err != nil {
		return "", "", err
	}
	if !totpCorrect {
		return "", "", gerror.NewCode(gcode.CodeNotAuthorized, "信箱/密碼/TOTP錯誤")
	}

	return GenAuthToken(user.Id)
}

func GenAuthToken(userId int) (aToken, rToken string, err error) {
	aToken, aErr := utility.GenToken(userId, utility.JwtPurposeAccess, time.Hour*2)
	rToken, rErr := utility.GenToken(userId, utility.JwtPurposeRefresh, time.Hour*24*7)
	if aErr != nil || rErr != nil {
		return "", "", gerror.NewCode(gcode.CodeInternalError, "Token 生成失敗")
	}
	return aToken, rToken, nil
}

func IsAdmin(userId int) (isAdmin bool, err error) {
	roleId, err := g.Model("users").Fields("role_id").Where("id", userId).Value()
	if err != nil {
		return false, err
	}
	return int(consts.RoleAdmin) == roleId.Int(), nil
}

func SetCacheAuthRTokenJTI(ctx context.Context, rToken string) error {
	rClaims, err := utility.ParseToken(rToken)
	if err != nil {
		return err
	}
	err = g.Redis().SetEX(ctx, consts.CacheAuthRTokenJTI+rClaims.ID,
		g.Map{
			"uid": rClaims.Subject,
		},
		int64(7*24*time.Hour.Seconds()),
	)
	return err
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

func VerifyReauth(ctx context.Context, userId int, password, totp string) bool {
	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Id, userId).Scan(&user)
	if err != nil || user.Id == 0 {
		return false
	}
	pwdCorrect, err := utility.VerifySecret(password, user.Password)
	if err != nil || !pwdCorrect {
		return false
	}
	totpCorrect, err := VerifyUserTotp(ctx, user.Id, user.TotpSecret, totp)
	if err != nil {
		g.Log().Error(ctx, "重新驗證 TOTP 失敗: ", err)
		return false
	}
	return totpCorrect
}
