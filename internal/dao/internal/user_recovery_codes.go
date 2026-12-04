// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserRecoveryCodesDao is the data access object for the table user_recovery_codes.
type UserRecoveryCodesDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  UserRecoveryCodesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// UserRecoveryCodesColumns defines and stores column names for the table user_recovery_codes.
type UserRecoveryCodesColumns struct {
	Id        string //
	UserId    string //
	CodeHash  string // 復原碼 argon2id 雜湊（正規化後：小寫、去除 - 與空白）
	UsedAt    string // 使用時間，NULL 表示尚未使用
	CreatedAt string //
}

// userRecoveryCodesColumns holds the columns for the table user_recovery_codes.
var userRecoveryCodesColumns = UserRecoveryCodesColumns{
	Id:        "id",
	UserId:    "user_id",
	CodeHash:  "code_hash",
	UsedAt:    "used_at",
	CreatedAt: "created_at",
}

// NewUserRecoveryCodesDao creates and returns a new DAO object for table data access.
func NewUserRecoveryCodesDao(handlers ...gdb.ModelHandler) *UserRecoveryCodesDao {
	return &UserRecoveryCodesDao{
		group:    "default",
		table:    "user_recovery_codes",
		columns:  userRecoveryCodesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserRecoveryCodesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserRecoveryCodesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserRecoveryCodesDao) Columns() UserRecoveryCodesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserRecoveryCodesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserRecoveryCodesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserRecoveryCodesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
