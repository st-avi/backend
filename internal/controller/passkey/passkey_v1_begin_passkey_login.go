package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/consts"
	"backend/internal/logic/user"
	"backend/utility"
	"context"
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) BeginPasskeyLogin(ctx context.Context, req *v1.BeginPasskeyLoginReq) (res *v1.BeginPasskeyLoginRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	sessionId, assertion, err := user.BeginPasskeyLogin(ctx)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	// 登入時尚不知道是誰，以短效 HttpOnly Cookie 暫存 sessionId，finish 時用來取回 challenge
	r.Cookie.SetCookie(consts.PasskeySessionCookie, sessionId, utility.JwtDomain, "/", utility.WebAuthnSessionTTL, ghttp.CookieOptions{
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
		HttpOnly: true,
	})

	return &v1.BeginPasskeyLoginRes{PublicKey: assertion.Response}, nil
}
