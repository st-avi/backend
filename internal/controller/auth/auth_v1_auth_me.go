package auth

import (
	v1 "backend/api/auth/v1"
	"backend/internal/consts"
	userLogic "backend/internal/logic/user"
	"backend/utility"
	"context"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) AuthMe(ctx context.Context, req *v1.AuthMeReq) (res *v1.AuthMeRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	user, err := userLogic.GetUser(ctx, r.GetCtxVar("userId").Int())
	if err != nil {
		if gerror.Code(err) == gcode.CodeNotAuthorized {
			r.Cookie.RemoveCookie("aToken", utility.JwtDomain, "/")
			r.Cookie.RemoveCookie("rToken", utility.JwtDomain, "/")
			r.Response.Status = http.StatusUnauthorized
			return nil, gerror.NewCode(gcode.CodeNotAuthorized, "無效的 token")
		}
		g.Log().Error(ctx, err)
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	remaining, err := userLogic.CountRemainingRecoveryCodes(ctx, user.Id)
	if err != nil {
		g.Log().Error(ctx, err)
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	return &v1.AuthMeRes{
		Username:               user.Username,
		Email:                  user.Email,
		Role:                   consts.Role(user.RoleId).String(),
		Avatar:                 utility.S3FileUrl(user.Avatar),
		RecoveryCodesRemaining: remaining,
	}, nil
}
