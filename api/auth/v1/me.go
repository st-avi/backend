package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type AuthMeReq struct {
	g.Meta `path:"/auth/me" tags:"Auth" sm:"取得登入者的基本資料" dc:"用於前端 middleware 取得登入者的基本資料" method:"get"`
	AToken string `json:"aToken" in:"cookie" v:"required" dc:"存取用 Token"`
}

type AuthMeRes struct {
	g.Meta                 `status:"200" resEg:"api/example/auth/v1/me.json"`
	Username               string `json:"username"`
	Email                  string `json:"email"`
	Role                   string `json:"role"`
	Avatar                 string `json:"avatar"`
	RecoveryCodesRemaining int    `json:"recovery_codes_remaining" dc:"剩餘未使用的復原碼數量"`
}

func (r AuthMeRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
	}
}
