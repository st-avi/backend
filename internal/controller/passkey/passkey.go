package passkey

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// respondError 依錯誤代碼設定 HTTP 狀態碼
func respondError(ctx context.Context, r *ghttp.Request, err error) error {
	switch gerror.Code(err) {
	case gcode.CodeSecurityReason:
		r.Response.Status = http.StatusTooManyRequests
	case gcode.CodeNotAuthorized:
		r.Response.Status = http.StatusUnauthorized
	case gcode.CodeNotFound:
		r.Response.Status = http.StatusNotFound
	case gcode.CodeValidationFailed, gcode.CodeBusinessValidationFailed:
		r.Response.Status = http.StatusUnprocessableEntity
	default:
		r.Response.Status = http.StatusInternalServerError
		return gerror.NewCode(gcode.CodeInternalError)
	}
	return err
}
