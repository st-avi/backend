// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"backend/api/user/v1"
)

type IUserV1 interface {
	BeginRegister(ctx context.Context, req *v1.BeginRegisterReq) (res *v1.BeginRegisterRes, err error)
	FinishRegister(ctx context.Context, req *v1.FinishRegisterReq) (res *v1.FinishRegisterRes, err error)
	SendRegisterVerifyCode(ctx context.Context, req *v1.SendRegisterVerifyCodeReq) (res *v1.SendRegisterVerifyCodeRes, err error)
	GetUsers(ctx context.Context, req *v1.GetUsersReq) (res *v1.GetUsersRes, err error)
}
