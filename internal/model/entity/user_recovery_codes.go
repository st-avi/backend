// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserRecoveryCodes is the golang structure for table user_recovery_codes.
type UserRecoveryCodes struct {
	Id        int         `json:"id"        orm:"id"         description:""`                                  //
	UserId    int         `json:"userId"    orm:"user_id"    description:""`                                  //
	CodeHash  string      `json:"codeHash"  orm:"code_hash"  description:"復原碼 argon2id 雜湊（正規化後：小寫、去除 - 與空白）"` // 復原碼 argon2id 雜湊（正規化後：小寫、去除 - 與空白）
	UsedAt    *gtime.Time `json:"usedAt"    orm:"used_at"    description:"使用時間，NULL 表示尚未使用"`                  // 使用時間，NULL 表示尚未使用
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""`                                  //
}
