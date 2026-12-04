package v1

import (
	"backend/api"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/goai"
)

type BeginRegisterReq struct {
	g.Meta          `path:"/user/register/begin" tags:"User" sm:"註冊步驟 1：基本資料" dc:"驗證基本資料與 Email 驗證碼，回傳 TOTP QR code；此時尚未建立帳號，需在 15 分鐘內呼叫 /user/register/finish 完成註冊" method:"post"`
	Username        string `json:"username" v:"required|length:3,40" dc:"使用者名稱：長度 3~40"`
	Email           string `json:"email" v:"required|email|max-length:255" dc:"電子郵件地址"`
	VerifyEmailCode string `json:"verify_email_code" v:"required|length:6,6" dc:"電子信箱驗證碼"`
	Password        string `json:"password" v:"required|min-length:12|password3" dc:"使用者密碼：長度 12~18、必須包含大小寫字母、數字和特殊符號"`
	PhoneCountry    string `json:"phone_country" v:"length:2,5" dc:"電話國碼"`
	PhoneNumber     string `json:"phone_number" v:"length:1,20" dc:"電話號碼"`
}

type BeginRegisterRes struct {
	g.Meta     `status:"200" resEg:"api/example/user/v1/user_register_begin.json"`
	SessionId  string `json:"session_id" dc:"註冊 session，呼叫 /user/register/finish 時帶入"`
	TotpQr     string `json:"totp_qr" dc:"TOTP QR code（data:image/png;base64,...）"`
	TotpSecret string `json:"totp_secret" dc:"TOTP secret，供無法掃描 QR code 時手動輸入"`
}

func (r BeginRegisterRes) EnhanceResponseStatus() (resList map[int]goai.EnhancedStatusType) {
	return map[int]goai.EnhancedStatusType{
		http.StatusConflict: {
			Response: struct{}{},
			Examples: []any{
				api.CommonRes{
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "Email 已經被註冊",
					Data:    nil,
				},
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
					Code:    gcode.CodeBusinessValidationFailed.Code(),
					Message: "不允許使用一次性信箱",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Email 驗證碼已過期或不存在",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Email 驗證碼錯誤",
					Data:    nil,
				},
				api.CommonRes{
					Code:    gcode.CodeValidationFailed.Code(),
					Message: "Email 驗證碼錯誤次數過多，請重新取得驗證碼",
					Data:    nil,
				},
			},
		},
	}
}
