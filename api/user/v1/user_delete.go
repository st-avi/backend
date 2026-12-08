package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type DeleteUserReq struct {
	g.Meta   `path:"/user" tags:"User" sm:"刪除帳號" dc:"需重新驗證（密碼 + TOTP）並輸入目前的使用者名稱確認；刪除後所有裝置登出、清除 aToken / rToken cookie，並寄出安全通知信。帳號為軟刪除，Email 與使用者名稱在徹底刪除前無法再被註冊" method:"delete"`
	Password string `json:"password" v:"required" dc:"目前密碼"`
	Totp     string `json:"totp" v:"required|length:6,6" dc:"TOTP"`
	Confirm  string `json:"confirm" v:"required" dc:"確認文字，需等於目前的使用者名稱"`
}

type DeleteUserRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_delete.json"`
}

func (r DeleteUserRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
					Message: "確認文字與使用者名稱不符",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "密碼或 TOTP 錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "無法刪除最後一位管理員",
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
