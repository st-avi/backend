package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/consts"
	"backend/internal/logic/user"
	"backend/utility"
	"context"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) FinishPasskeyLogin(ctx context.Context, req *v1.FinishPasskeyLoginReq) (res *v1.FinishPasskeyLoginRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	userId, err := user.FinishPasskeyLogin(ctx, req.PasskeySession, r.GetBody())
	r.Cookie.RemoveCookie(consts.PasskeySessionCookie, utility.JwtDomain, "/")
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	aToken, rToken, err := user.GenAuthToken(userId)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, err
	}
	err = user.SetCacheAuthRTokenJTI(ctx, rToken)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}
	user.SetAuthCookies(r, aToken, rToken)

	return &v1.FinishPasskeyLoginRes{}, nil
}
