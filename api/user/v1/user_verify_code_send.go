package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type SendRegisterVerifyCodeReq struct {
	g.Meta `path:"/user/verify-code" tags:"User" sm:"寄送註冊驗證碼" dc:"寄送 6 位數驗證碼到信箱，10 分鐘內有效；同一信箱 60 秒內只能寄一次、每小時最多 5 次" method:"post"`
	Email  string `json:"email" v:"required|email" dc:"電子郵件地址"`
}

type SendRegisterVerifyCodeRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_verify_code_send.json"`
}

func (r SendRegisterVerifyCodeRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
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
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "不允許使用一次性信箱",
					Data:    nil,
				},
			},
		},
		http.StatusTooManyRequests: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeSecurityReason.Code(),
					Message: "驗證碼寄送過於頻繁，請稍後再試",
					Data:    nil,
				},
			},
		},
	}
}
