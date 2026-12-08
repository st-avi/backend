package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type BeginPasskeyRegistrationReq struct {
	g.Meta   `path:"/passkey/register/begin" tags:"Passkey" sm:"開始註冊 Passkey" dc:"需先以密碼 + TOTP 重新驗證；回傳的 publicKey 傳入瀏覽器 PublicKeyCredential.parseCreationOptionsFromJSON()" method:"post"`
	AToken   string `json:"aToken" in:"cookie" v:"required" dc:"存取用 Token"`
	Password string `json:"password" v:"required" dc:"密碼（重新驗證）"`
	Totp     string `json:"totp" v:"required|length:6,6" dc:"TOTP（重新驗證）"`
}

type BeginPasskeyRegistrationRes struct {
	g.Meta    `status:"200" resEg:"api/example/passkey/v1/passkey_registration_begin.json"`
	PublicKey any `json:"publicKey"`
}

func (r BeginPasskeyRegistrationRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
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
					Message: "Passkey 數量已達上限",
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
