package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type ResendChangeEmailCodeReq struct {
	g.Meta `path:"/user/email/change/resend" tags:"User" sm:"變更信箱：重寄驗證碼" dc:"重新寄送驗證碼到 /user/email/change/begin 指定的新信箱，不需再次重新驗證；同一信箱 60 秒內只能寄一次、每小時最多 5 次" method:"post"`
}

type ResendChangeEmailCodeRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_email_change_resend.json"`
}

func (r ResendChangeEmailCodeRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
					Message: "變更信箱流程已過期，請重新開始",
					Data:    nil,
				},
			},
		},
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
