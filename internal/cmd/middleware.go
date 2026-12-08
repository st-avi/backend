package cmd

import (
	"backend/internal/logic/user"
	"backend/utility"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func MiddlewareCORS(r *ghttp.Request) {
	corsOptions := r.Response.DefaultCORSOptions()
	corsOptions.AllowDomain = utility.CORSAllowDomain
	if !r.Response.CORSAllowedOrigin(corsOptions) {
		r.Response.Status = http.StatusForbidden
		r.Response.WriteJsonExit(ghttp.DefaultHandlerResponse{
			Code:    gcode.CodeNotAuthorized.Code(),
			Message: "CORS origin not allowed",
		})
	}
	r.Response.CORS(corsOptions)
	r.Middleware.Next()
}

func MiddlewareAuth(r *ghttp.Request) {
	aToken := r.Cookie.Get("aToken").String()
	claims, err := utility.ParseToken(aToken)
	if err != nil || claims.Purpose != utility.JwtPurposeAccess {
		r.Cookie.RemoveCookie("aToken", utility.JwtDomain, "/")
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJsonExit(ghttp.DefaultHandlerResponse{
			Code:    gcode.CodeNotAuthorized.Code(),
			Message: "無效的 token",
		})
	}
	// 檢查是否已被 RevokeUserSessions 撤銷（改密碼 / 刪帳號後舊 aToken 立即失效）。
	// Redis 錯誤時 fail-closed：拒絕請求（503），但「不」清除 cookie，
	// 避免 Redis 短暫異常時把撤銷檢查略過，也避免因此把所有使用者登出。
	revoked, err := user.IsATokenRevoked(r.Context(), claims)
	if err != nil {
		g.Log().Error(r.Context(), "檢查 aToken 撤銷狀態失敗: ", err)
		r.Response.Status = http.StatusServiceUnavailable
		r.Response.WriteJsonExit(ghttp.DefaultHandlerResponse{
			Code:    gcode.CodeInternalError.Code(),
			Message: "服務暫時無法使用",
		})
	}
	if revoked {
		r.Cookie.RemoveCookie("aToken", utility.JwtDomain, "/")
		r.Response.Status = http.StatusUnauthorized
		r.Response.WriteJsonExit(ghttp.DefaultHandlerResponse{
			Code:    gcode.CodeNotAuthorized.Code(),
			Message: "無效的 token",
		})
	}
	r.SetCtxVar("userId", claims.Subject)
	r.Middleware.Next()
}

func MiddlewareAdmin(r *ghttp.Request) {
	userId := r.GetCtxVar("userId").Int()
	isAdmin, err := user.IsAdmin(r.Context(), userId)
	if err != nil || !isAdmin {
		r.Response.Status = http.StatusForbidden
		r.Response.WriteJsonExit(ghttp.DefaultHandlerResponse{
			Code:    gcode.CodeNotAuthorized.Code(),
			Message: "需要管理員權限",
		})
	}
	r.Middleware.Next()
}
