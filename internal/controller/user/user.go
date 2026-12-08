package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"backend/internal/model/entity"
	"backend/utility"
	"errors"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// respondError 依 logic 回傳的錯誤設定 HTTP 狀態碼；內部錯誤只記 log，不回傳細節
func respondError(r *ghttp.Request, err error) error {
	switch {
	case errors.Is(err, user.ErrEmailRegistered), errors.Is(err, user.ErrUsernameTaken):
		r.Response.Status = http.StatusConflict
		return err
	}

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

// toUserProfile 組 GET / PATCH /user/profile 的回應資料
func toUserProfile(u *entity.Users) v1.UserProfile {
	return v1.UserProfile{
		Username:     u.Username,
		Email:        u.Email,
		PhoneCountry: u.PhoneCountry,
		PhoneNumber:  u.PhoneNumber,
		Avatar:       utility.S3FileUrl(u.Avatar),
		CreatedAt:    u.CreatedAt,
	}
}
