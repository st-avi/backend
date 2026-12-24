package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
	"github.com/gogf/gf/v2/os/gtime"
)

type GetUsersData struct {
	Id           int         `json:"id"`
	Username     string      `json:"username"`
	Email        string      `json:"email"`
	PhoneCountry string      `json:"phone_country"`
	PhoneNumber  string      `json:"phone_number"`
	Role         string      `json:"role"`
	Avatar       string      `json:"avatar" dc:"頭像網址"`
	CreatedAt    *gtime.Time `json:"created_at" dc:"註冊時間"`
}

type GetUsersReq struct {
	g.Meta  `path:"/users" tags:"Admin" summary:"取得使用者列表" method:"get" dc:"依註冊順序新到舊，不含已刪除的帳號"`
	Keyword string `json:"keyword" in:"query" v:"max-length:255" dc:"搜尋使用者名稱或 Email（部分符合，不分大小寫）"`
	Page    int    `json:"page" in:"query" d:"1" v:"min:1" dc:"頁碼"`
	Size    int    `json:"size" in:"query" d:"20" v:"between:1,100" dc:"每頁筆數（1-100）"`
}

type GetUsersRes struct {
	g.Meta `status:"200" resEg:"api/example/user/v1/users_get.json"`
	List   []GetUsersData `json:"list"`
	Total  int            `json:"total"`
}

func (r GetUsersRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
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
		http.StatusForbidden: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeNotAuthorized.Code(),
					Message: "需要管理員權限",
					Data:    nil,
				},
			},
		},
	}
}
