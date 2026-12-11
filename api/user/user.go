// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"backend/api/user/v1"
)

type IUserV1 interface {
	DeleteUser(ctx context.Context, req *v1.DeleteUserReq) (res *v1.DeleteUserRes, err error)
	BeginChangeEmail(ctx context.Context, req *v1.BeginChangeEmailReq) (res *v1.BeginChangeEmailRes, err error)
	FinishChangeEmail(ctx context.Context, req *v1.FinishChangeEmailReq) (res *v1.FinishChangeEmailRes, err error)
	ResendChangeEmailCode(ctx context.Context, req *v1.ResendChangeEmailCodeReq) (res *v1.ResendChangeEmailCodeRes, err error)
	UpdatePassword(ctx context.Context, req *v1.UpdatePasswordReq) (res *v1.UpdatePasswordRes, err error)
	GetProfile(ctx context.Context, req *v1.GetProfileReq) (res *v1.GetProfileRes, err error)
	UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (res *v1.UpdateProfileRes, err error)
	BeginRegister(ctx context.Context, req *v1.BeginRegisterReq) (res *v1.BeginRegisterRes, err error)
	FinishRegister(ctx context.Context, req *v1.FinishRegisterReq) (res *v1.FinishRegisterRes, err error)
	BeginResetTotp(ctx context.Context, req *v1.BeginResetTotpReq) (res *v1.BeginResetTotpRes, err error)
	FinishResetTotp(ctx context.Context, req *v1.FinishResetTotpReq) (res *v1.FinishResetTotpRes, err error)
	SendRegisterVerifyCode(ctx context.Context, req *v1.SendRegisterVerifyCodeReq) (res *v1.SendRegisterVerifyCodeRes, err error)
	GetUsers(ctx context.Context, req *v1.GetUsersReq) (res *v1.GetUsersRes, err error)
}
