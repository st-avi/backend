package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type UpdateProfileReq struct {
	g.Meta       `path:"/user/profile" tags:"User" sm:"修改個人資料" dc:"只更新有帶的欄位；phone_number 傳空字串代表清空電話（國碼一併清空）" method:"patch"`
	Username     *string `json:"username" v:"length:3,40" dc:"使用者名稱：長度 3~40（省略代表不修改）"`
	PhoneCountry *string `json:"phone_country" v:"length:2,5" dc:"電話國碼（省略代表不修改）"`
	PhoneNumber  *string `json:"phone_number" v:"length:1,20" dc:"電話號碼（省略代表不修改，空字串代表清空）"`
}

type UpdateProfileRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_profile_update.json"`
	UserProfile
}

func (r UpdateProfileRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
		http.StatusConflict: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "使用者名稱已被使用",
					Data:    nil,
				},
			},
		},
		http.StatusUnprocessableEntity: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "使用者名稱長度需為 3~40",
					Data:    nil,
				},
			},
		},
	}
}
