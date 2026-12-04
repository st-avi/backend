// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// WebauthnCredentialsDao is the data access object for the table webauthn_credentials.
type WebauthnCredentialsDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  WebauthnCredentialsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// WebauthnCredentialsColumns defines and stores column names for the table webauthn_credentials.
type WebauthnCredentialsColumns struct {
	Id              string //
	UserId          string //
	CredentialId    string // 登入時用來查詢的 credential ID
	PublicKey       string // COSE 格式公鑰
	AttestationType string //
	Aaguid          string // 驗證器型號識別
	SignCount       string // 簽章計數，同步型 passkey 常為 0
	Transports      string // usb / nfc / ble / internal / hybrid
	Flags           string // 驗證器 flags（UP/UV/BE/BS）原始值
	Name            string // 使用者自訂名稱
	LastUsedAt      string //
	CreatedAt       string //
}

// webauthnCredentialsColumns holds the columns for the table webauthn_credentials.
var webauthnCredentialsColumns = WebauthnCredentialsColumns{
	Id:              "id",
	UserId:          "user_id",
	CredentialId:    "credential_id",
	PublicKey:       "public_key",
	AttestationType: "attestation_type",
	Aaguid:          "aaguid",
	SignCount:       "sign_count",
	Transports:      "transports",
	Flags:           "flags",
	Name:            "name",
	LastUsedAt:      "last_used_at",
	CreatedAt:       "created_at",
}

// NewWebauthnCredentialsDao creates and returns a new DAO object for table data access.
func NewWebauthnCredentialsDao(handlers ...gdb.ModelHandler) *WebauthnCredentialsDao {
	return &WebauthnCredentialsDao{
		group:    "default",
		table:    "webauthn_credentials",
		columns:  webauthnCredentialsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *WebauthnCredentialsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *WebauthnCredentialsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *WebauthnCredentialsDao) Columns() WebauthnCredentialsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *WebauthnCredentialsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *WebauthnCredentialsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *WebauthnCredentialsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
