// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Users is the golang structure of table users for DAO operations like Where/Data.
type Users struct {
	g.Meta             `orm:"table:users, do:true"`
	Id                 any         //
	Username           any         //
	Email              any         //
	Password           any         //
	PhoneCountry       any         //
	PhoneNumber        any         //
	RoleId             any         //
	Avatar             any         //
	CreatedAt          *gtime.Time //
	UpdatedAt          *gtime.Time //
	DeletedAt          *gtime.Time //
	TotpSecret         any         // TOTP secret，AES-256-GCM 加密後存放（v1:base64(nonce + ciphertext)）
	WebauthnUserHandle []byte      //
}
