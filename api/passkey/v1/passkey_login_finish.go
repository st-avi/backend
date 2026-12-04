package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type FinishPasskeyLoginReq struct {
	g.Meta         `path:"/passkey/login/finish" tags:"Passkey" sm:"完成 Passkey 登入" dc:"Request body 為瀏覽器 navigator.credentials.get() 回傳之 credential.toJSON() 的原始 JSON，不可再包一層；成功後以 Cookie 發放 aToken、rToken" method:"post"`
	PasskeySession string `json:"passkeySession" in:"cookie" v:"required" dc:"登入流程暫存用 Session（由 login/begin 設定）"`
}

type FinishPasskeyLoginRes struct {
	g.Meta `status:"200" resEg:"api/example/passkey/v1/passkey_login_finish.json"`
}

func (r FinishPasskeyLoginRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusUnauthorized: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeNotAuthorized.Code(),
					Message: "Passkey 驗證失敗",
					Data:    nil,
				},
			},
		},
	}
}
