package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type FinishPasskeyRegistrationReq struct {
	g.Meta `path:"/passkey/register/finish" tags:"Passkey" sm:"完成註冊 Passkey" dc:"Request body 為瀏覽器 navigator.credentials.create() 回傳之 credential.toJSON() 的原始 JSON，不可再包一層；成功後寄出安全通知信" method:"post"`
	AToken string `json:"aToken" in:"cookie" v:"required" dc:"存取用 Token"`
	Name   string `json:"name" in:"query" v:"max-length:64" dc:"Passkey 名稱，未填寫時為預設名稱"`
}

type FinishPasskeyRegistrationRes struct {
	g.Meta `status:"200" resEg:"api/example/passkey/v1/passkey_registration_finish.json"`
}

func (r FinishPasskeyRegistrationRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Passkey 註冊已過期，請重新操作",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Passkey 註冊驗證失敗",
					Data:    nil,
				},
			},
		},
	}
}
