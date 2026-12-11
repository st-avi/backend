package auth

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// respondError 依 logic 回傳的錯誤設定 HTTP 狀態碼；內部錯誤只記 log，不回傳細節
func respondError(r *ghttp.Request, err error) error {
	switch gerror.Code(err) {
	case gcode.CodeNotAuthorized:
		r.Response.Status = http.StatusUnauthorized
	case gcode.CodeSecurityReason:
		r.Response.Status = http.StatusTooManyRequests
	case gcode.CodeValidationFailed, gcode.CodeBusinessValidationFailed:
		r.Response.Status = http.StatusUnprocessableEntity
	default:
		g.Log().Error(r.Context(), err)
		r.Response.Status = http.StatusInternalServerError
		return gerror.NewCode(gcode.CodeInternalError)
	}
	return err
}
