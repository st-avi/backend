package auth

import (
	v1 "backend/api/auth/v1"
	"backend/internal/logic/user"
	"context"
	"fmt"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	// 登入、生成 Token
	result, err := user.Login(ctx, req.Email, req.Password, req.Totp, req.RecoveryCode, r.GetClientIp())
	if err != nil {
		switch gerror.Code(err) {
		case gcode.CodeNotAuthorized:
			r.Response.Status = http.StatusUnauthorized
		case gcode.CodeValidationFailed:
			r.Response.Status = http.StatusUnprocessableEntity
		case gcode.CodeSecurityReason:
			r.Response.Status = http.StatusTooManyRequests
		default:
			g.Log().Error(ctx, err)
			r.Response.Status = http.StatusInternalServerError
			return nil, gerror.NewCode(gcode.CodeInternalError)
		}
		return nil, err
	}

	// 新增白名單
	err = user.SetCacheAuthRTokenJTI(ctx, result.RToken)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	user.SetAuthCookies(r, result.AToken, result.RToken)

	if result.UsedRecoveryCode {
		user.SendSecurityNotice(ctx, result.Email, "已使用復原碼登入",
			fmt.Sprintf("你的 Stavi 帳號剛剛使用一組復原碼登入，該組復原碼已失效，目前剩餘 %d 組未使用的復原碼。若驗證器已遺失，請登入後到帳號安全設定重新設定驗證器，即可換發新的復原碼。", result.RecoveryCodesRemaining),
			user.SecurityNoticeWarnRecoveryCode, r.GetClientIp())
	}

	return &v1.LoginRes{
		UsedRecoveryCode:       result.UsedRecoveryCode,
		RecoveryCodesRemaining: result.RecoveryCodesRemaining,
	}, nil
}
