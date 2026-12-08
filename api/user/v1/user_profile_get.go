package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
	"github.com/gogf/gf/v2/os/gtime"
)

type UserProfile struct {
	Username     string      `json:"username" dc:"使用者名稱"`
	Email        string      `json:"email" dc:"登入信箱"`
	PhoneCountry string      `json:"phone_country" dc:"電話國碼"`
	PhoneNumber  string      `json:"phone_number" dc:"電話號碼"`
	Avatar       string      `json:"avatar" dc:"頭像網址"`
	CreatedAt    *gtime.Time `json:"created_at" dc:"註冊時間"`
}

type GetProfileReq struct {
	g.Meta `path:"/user/profile" tags:"User" sm:"取得個人資料" dc:"取得登入者的個人資料（設定頁使用）" method:"get"`
}

type GetProfileRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/user_profile_get.json"`
	UserProfile
}

func (r GetProfileRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
