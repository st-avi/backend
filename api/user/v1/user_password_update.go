package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type UpdatePasswordReq struct {
	g.Meta      `path:"/user/password" tags:"User" sm:"修改密碼" dc:"需重新驗證（目前密碼 + TOTP）；成功後其他裝置全部登出，目前裝置重新簽發 aToken / rToken，並寄出安全通知信" method:"put"`
	Password    string `json:"password" v:"required" dc:"目前密碼"`
	Totp        string `json:"totp" v:"required|length:6,6" dc:"TOTP"`
	NewPassword string `json:"new_password" v:"required|min-length:12|password3" dc:"新密碼：長度 12~18、必須包含大小寫字母、數字和特殊符號"`
}

type UpdatePasswordRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_password_update.json"`
}

func (r UpdatePasswordRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
					Message: "密碼或 TOTP 錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "新密碼不可與目前密碼相同",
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
