package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type FinishRegisterReq struct {
	g.Meta    `path:"/user/register/finish" tags:"User" sm:"註冊步驟 2：設定 TOTP" dc:"驗證驗證器 App 顯示的 TOTP 後建立帳號並直接登入（設定 aToken / rToken cookie）；回傳的復原碼只會出現這一次；成功後寄出歡迎信" method:"post"`
	SessionId string `json:"session_id" v:"required" dc:"/user/register/begin 回傳的 session_id"`
	Totp      string `json:"totp" v:"required|length:6,6" dc:"TOTP"`
}

type FinishRegisterRes struct {
	g.Meta        `status:"200" resEg:"api/example/user/v1/user_register_finish.json"`
	RecoveryCodes []string `json:"recovery_codes" dc:"復原碼（10 組，每組只能使用一次），只會回傳這一次"`
}

func (r FinishRegisterRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusConflict: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "Email 已經被註冊",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "使用者名稱已被使用",
					Data:    nil,
				},
			},
		},
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "註冊資料已過期，請重新註冊",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "TOTP 錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "TOTP 錯誤次數過多，請重新註冊",
					Data:    nil,
				},
			},
		},
	}
}
