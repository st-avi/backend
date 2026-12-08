package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type FinishChangeEmailReq struct {
	g.Meta          `path:"/user/email/change/finish" tags:"User" sm:"變更信箱步驟 2：輸入驗證碼" dc:"驗證新信箱收到的驗證碼後更新登入信箱，並寄送安全通知信到舊信箱；其他裝置的登入狀態不受影響" method:"post"`
	VerifyEmailCode string `json:"verify_email_code" v:"required|length:6,6" dc:"新信箱收到的驗證碼"`
}

type FinishChangeEmailRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_email_change_finish.json"`
	Email  string `json:"email" dc:"新的登入信箱"`
}

func (r FinishChangeEmailRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
					Message: "變更信箱流程已過期，請重新開始",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Email 驗證碼已過期或不存在",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Email 驗證碼錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Email 驗證碼錯誤次數過多，請重新取得驗證碼",
					Data:    nil,
				},
			},
		},
	}
}
