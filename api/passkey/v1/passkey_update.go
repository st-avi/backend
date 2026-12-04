package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type UpdatePasskeyReq struct {
	g.Meta `path:"/passkey/{id}" tags:"Passkey" sm:"重新命名 Passkey" method:"patch"`
	AToken string `json:"aToken" in:"cookie" v:"required" dc:"存取用 Token"`
	Id     int    `json:"id" in:"path" v:"required|min:1" dc:"Passkey ID"`
	Name   string `json:"name" v:"required|max-length:64" dc:"Passkey 名稱"`
}

type UpdatePasskeyRes struct {
	g.Meta `status:"200" resEg:"api/example/passkey/v1/passkey_update.json"`
	Id     int    `json:"id"`
	Name   string `json:"name"`
}

func (r UpdatePasskeyRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
		http.StatusNotFound: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeNotFound.Code(),
					Message: "找不到 Passkey",
					Data:    nil,
				},
			},
		},
	}
}
