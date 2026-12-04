// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserRecoveryCodes is the golang structure of table user_recovery_codes for DAO operations like Where/Data.
type UserRecoveryCodes struct {
	g.Meta    `orm:"table:user_recovery_codes, do:true"`
	Id        any         //
	UserId    any         //
	CodeHash  any         // 復原碼 argon2id 雜湊（正規化後：小寫、去除 - 與空白）
	UsedAt    *gtime.Time // 使用時間，NULL 表示尚未使用
	CreatedAt *gtime.Time //
}
