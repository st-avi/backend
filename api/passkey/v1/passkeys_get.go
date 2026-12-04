package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
	"github.com/gogf/gf/v2/os/gtime"
)

type GetPasskeysReq struct {
	g.Meta `path:"/passkey" tags:"Passkey" sm:"取得我的 Passkey 列表" method:"get"`
	AToken string `json:"aToken" in:"cookie" v:"required" dc:"存取用 Token"`
}

type PasskeyItem struct {
	Id         int         `json:"id" dc:"Passkey ID"`
	Name       string      `json:"name" dc:"Passkey 名稱"`
	Synced     bool        `json:"synced" dc:"是否為可同步的 Passkey（例如 iCloud 鑰匙圈、Google 密碼管理員）"`
	Transports []string    `json:"transports" dc:"驗證器傳輸方式：usb / nfc / ble / internal / hybrid"`
	CreatedAt  *gtime.Time `json:"created_at" dc:"建立時間"`
	LastUsedAt *gtime.Time `json:"last_used_at" dc:"最後使用時間"`
}

type GetPasskeysRes struct {
	g.Meta   `status:"200" resEg:"api/example/passkey/v1/passkeys_get.json"`
	Passkeys []PasskeyItem `json:"passkeys"`
}

func (r GetPasskeysRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
