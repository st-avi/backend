package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type ResetPasswordReq struct {
	g.Meta          `path:"/password/forgot/reset" tags:"Auth" sm:"重設密碼" dc:"以 Email 驗證碼重設密碼（不需 TOTP）；成功後所有裝置登出、清除登入鎖定並寄出安全通知信。不會簽發 token，需重新以密碼 + 2FA 登入" method:"post"`
	Email           string `json:"email" v:"required|email" dc:"電子郵件地址"`
	VerifyEmailCode string `json:"verify_email_code" v:"required|length:6,6" dc:"信箱收到的 6 位數驗證碼"`
	NewPassword     string `json:"new_password" v:"required|min-length:12|password3" dc:"新密碼：長度 12~18、必須包含大小寫字母、數字和特殊符號"`
}

type ResetPasswordRes struct {
	g.Meta `status:"200" resEg:"api/example/auth/v1/password_forgot_reset.json"`
}

func (r ResetPasswordRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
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
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "新密碼不可與目前密碼相同",
					Data:    nil,
				},
			},
		},
	}
}
