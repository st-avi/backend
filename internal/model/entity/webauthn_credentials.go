// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// WebauthnCredentials is the golang structure for table webauthn_credentials.
type WebauthnCredentials struct {
	Id              int         `json:"id"              orm:"id"               description:""`                                    //
	UserId          int         `json:"userId"          orm:"user_id"          description:""`                                    //
	CredentialId    []byte      `json:"credentialId"    orm:"credential_id"    description:"登入時用來查詢的 credential ID"`              // 登入時用來查詢的 credential ID
	PublicKey       []byte      `json:"publicKey"       orm:"public_key"       description:"COSE 格式公鑰"`                           // COSE 格式公鑰
	AttestationType string      `json:"attestationType" orm:"attestation_type" description:""`                                    //
	Aaguid          []byte      `json:"aaguid"          orm:"aaguid"           description:"驗證器型號識別"`                             // 驗證器型號識別
	SignCount       int64       `json:"signCount"       orm:"sign_count"       description:"簽章計數，同步型 passkey 常為 0"`               // 簽章計數，同步型 passkey 常為 0
	Transports      []string    `json:"transports"      orm:"transports"       description:"usb / nfc / ble / internal / hybrid"` // usb / nfc / ble / internal / hybrid
	Flags           int         `json:"flags"           orm:"flags"            description:"驗證器 flags（UP/UV/BE/BS）原始值"`           // 驗證器 flags（UP/UV/BE/BS）原始值
	Name            string      `json:"name"            orm:"name"             description:"使用者自訂名稱"`                             // 使用者自訂名稱
	LastUsedAt      *gtime.Time `json:"lastUsedAt"      orm:"last_used_at"     description:""`                                    //
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       description:""`                                    //
}
