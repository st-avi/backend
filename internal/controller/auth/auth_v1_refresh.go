package auth

import (
	v1 "backend/api/auth/v1"
	"backend/internal/consts"
	"backend/internal/logic/user"
	"backend/utility"
	"context"
	"net/http"
	"strconv"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (res *v1.RefreshRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	claims, err := utility.ParseToken(r.Cookie.Get("rToken").String())
	if err != nil || claims.Purpose != utility.JwtPurposeRefresh {
		r.Cookie.RemoveCookie("rToken", utility.JwtDomain, "/")
		r.Response.Status = http.StatusUnauthorized
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "無效的 token")
	}

	// 檢查白名單
	exists, err := g.Redis().Exists(ctx, consts.CacheAuthRTokenJTI+claims.ID)
	if err != nil || exists == 0 {
		r.Cookie.RemoveCookie("rToken", utility.JwtDomain, "/")
		r.Response.Status = http.StatusUnauthorized
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "無效的 token")
	}

	userId, err := strconv.Atoi(claims.Subject)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	// 已刪除（軟刪除）的使用者不可再換發 token
	if _, err = user.GetUser(ctx, userId); err != nil {
		if gerror.Code(err) != gcode.CodeNotAuthorized {
			g.Log().Error(ctx, err)
			r.Response.Status = http.StatusInternalServerError
			return nil, gerror.NewCode(gcode.CodeInternalError)
		}
		if delErr := user.DelCacheAuthRTokenJTI(ctx, claims); delErr != nil {
			g.Log().Error(ctx, "刪除 rToken 白名單失敗: ", delErr)
		}
		r.Cookie.RemoveCookie("rToken", utility.JwtDomain, "/")
		r.Response.Status = http.StatusUnauthorized
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "無效的 token")
	}

	aToken, rToken, err := user.GenAuthToken(userId)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, err
	}

	// 刪除舊的白名單
	err = user.DelCacheAuthRTokenJTI(ctx, claims)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	// 新增新的白名單
	err = user.SetCacheAuthRTokenJTI(ctx, rToken)
	if err != nil {
		r.Response.Status = http.StatusInternalServerError
		return nil, gerror.NewCode(gcode.CodeInternalError)
	}

	user.SetAuthCookies(r, aToken, rToken)

	return &v1.RefreshRes{}, nil
}
