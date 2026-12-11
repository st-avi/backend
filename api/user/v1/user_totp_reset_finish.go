package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type FinishResetTotpReq struct {
	g.Meta `path:"/user/totp/reset/finish" tags:"User" sm:"重設驗證器步驟 2：驗證新的 TOTP" dc:"驗證新驗證器顯示的 TOTP 後替換驗證器，舊復原碼全部作廢並換發 10 組新復原碼（只會回傳這一次）；TOTP 最多可錯 5 次。成功後其他裝置全部登出，目前裝置重新簽發 aToken / rToken，並寄出安全通知信" method:"post"`
	Totp   string `json:"totp" v:"required|length:6,6" dc:"新驗證器顯示的 TOTP"`
}

type FinishResetTotpRes struct {
	g.Meta        `status:"200" resEg:"api/example/user/v1/user_totp_reset_finish.json"`
	RecoveryCodes []string `json:"recovery_codes" dc:"新的復原碼（10 組，每組只能使用一次），只會回傳這一次"`
}

func (r FinishResetTotpRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "TOTP 錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "重設驗證器流程已過期，請重新開始",
					Data:    nil,
				},
			},
		},
	}
}
