package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type BeginResetTotpReq struct {
	g.Meta       `path:"/user/totp/reset/begin" tags:"User" sm:"重設驗證器步驟 1：重新驗證並產生新的 TOTP" dc:"需重新驗證（密碼 +（目前 TOTP 或一組復原碼）），totp 與 recovery_code 必須恰好給一個；使用的復原碼只比對、不會標記為已使用。回傳新的 TOTP QR code，需在 15 分鐘內呼叫 /user/totp/reset/finish 完成重設；重複呼叫會覆蓋先前的流程" method:"post"`
	Password     string `json:"password" v:"required" dc:"目前密碼"`
	Totp         string `json:"totp" v:"length:6,6" dc:"目前驗證器的 TOTP（與 recovery_code 二擇一）"`
	RecoveryCode string `json:"recovery_code" v:"max-length:32" dc:"復原碼，格式 xxxx-xxxx，不分大小寫、可省略 -（與 totp 二擇一）"`
}

type BeginResetTotpRes struct {
	g.Meta     `status:"200" resEg:"api/example/user/v1/user_totp_reset_begin.json"`
	TotpQr     string `json:"totp_qr" dc:"新的 TOTP QR code（data:image/png;base64,...）"`
	TotpSecret string `json:"totp_secret" dc:"新的 TOTP secret，供無法掃描 QR code 時手動輸入"`
}

func (r BeginResetTotpRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
					Message: "請輸入 TOTP 或復原碼其中一項",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "密碼或 TOTP 錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "密碼或復原碼錯誤",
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
			},
		},
	}
}
