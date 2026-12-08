package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type BeginChangeEmailReq struct {
	g.Meta   `path:"/user/email/change/begin" tags:"User" sm:"變更信箱步驟 1：重新驗證並寄送驗證碼" dc:"需重新驗證（密碼 + TOTP）；寄送 6 位數驗證碼到新信箱，需在 15 分鐘內呼叫 /user/email/change/finish 完成變更" method:"post"`
	Password string `json:"password" v:"required" dc:"目前密碼"`
	Totp     string `json:"totp" v:"required|length:6,6" dc:"TOTP"`
	NewEmail string `json:"new_email" v:"required|email|max-length:255" dc:"新的電子郵件地址"`
}

type BeginChangeEmailRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_email_change_begin.json"`
}

func (r BeginChangeEmailRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusUnauthorized: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeNotAuthorized.Code(),
					Message: "無效的 token",
					Data:    nil,
				},
			},
		},
		http.StatusConflict: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "Email 已經被註冊",
					Data:    nil,
				},
			},
		},
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "密碼或 TOTP 錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "不允許使用一次性信箱",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "新信箱不可與目前信箱相同",
					Data:    nil,
				},
			},
		},
		http.StatusTooManyRequests: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeSecurityReason.Code(),
					Message: "嘗試次數過多，請 15 分鐘後再試",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeSecurityReason.Code(),
					Message: "驗證碼寄送過於頻繁，請稍後再試",
					Data:    nil,
				},
			},
		},
	}
}
