// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// WebauthnCredentials is the golang structure of table webauthn_credentials for DAO operations like Where/Data.
type WebauthnCredentials struct {
	g.Meta          `orm:"table:webauthn_credentials, do:true"`
	Id              any         //
	UserId          any         //
	CredentialId    []byte      // 登入時用來查詢的 credential ID
	PublicKey       []byte      // COSE 格式公鑰
	AttestationType any         //
	Aaguid          []byte      // 驗證器型號識別
	SignCount       any         // 簽章計數，同步型 passkey 常為 0
	Transports      []string    // usb / nfc / ble / internal / hybrid
	Flags           any         // 驗證器 flags（UP/UV/BE/BS）原始值
	Name            any         // 使用者自訂名稱
	LastUsedAt      *gtime.Time //
	CreatedAt       *gtime.Time //
}
