package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type LoginReq struct {
	g.Meta       `path:"/login" tags:"Auth" sm:"登入" dc:"使用帳密 +（TOTP 或復原碼）登入；totp 與 recovery_code 必須恰好給一個。同一 email 15 分鐘內失敗 10 次、同一 IP 15 分鐘內失敗 50 次即暫時鎖定" method:"post"`
	Email        string `json:"email" v:"required|email" dc:"電子郵件地址"`
	Password     string `json:"password" v:"required" dc:"密碼"`
	Totp         string `json:"totp" v:"length:6,6" dc:"TOTP（與 recovery_code 二擇一）"`
	RecoveryCode string `json:"recovery_code" v:"max-length:32" dc:"復原碼，格式 xxxx-xxxx，不分大小寫、可省略 -（與 totp 二擇一）；使用後即失效"`
}

type LoginRes struct {
	g.Meta                 `status:"200" resEg:"api/example/auth/v1/login.json"`
	UsedRecoveryCode       bool `json:"used_recovery_code" dc:"是否使用復原碼登入"`
	RecoveryCodesRemaining int  `json:"recovery_codes_remaining" dc:"剩餘未使用的復原碼數量"`
}

func (r LoginRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusUnauthorized: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeNotAuthorized.Code(),
					Message: "信箱/密碼/TOTP錯誤",
					Data:    nil,
				},
			},
		},
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "請輸入 TOTP 或復原碼其中一項",
					Data:    nil,
				},
			},
		},
		http.StatusTooManyRequests: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeSecurityReason.Code(),
					Message: "登入失敗次數過多，請稍後再試",
					Data:    nil,
				},
			},
		},
	}
}
