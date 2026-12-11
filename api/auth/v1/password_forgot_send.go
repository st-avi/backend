package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type SendPasswordResetCodeReq struct {
	g.Meta `path:"/password/forgot/send-code" tags:"Auth" sm:"寄送忘記密碼驗證碼" dc:"若信箱已註冊，寄送 6 位數重設密碼驗證碼，10 分鐘內有效。為避免洩漏帳號是否存在，不論信箱是否註冊一律回 200。同一信箱 60 秒內只能寄一次、每小時最多 5 次；同一 IP 每小時最多 20 次" method:"post"`
	Email  string `json:"email" v:"required|email" dc:"電子郵件地址"`
}

type SendPasswordResetCodeRes struct {
	g.Meta `status:"200" resEg:"api/example/auth/v1/password_forgot_send.json"`
}

func (r SendPasswordResetCodeRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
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
