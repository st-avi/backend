// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package passkey

import (
	"context"

	"backend/api/passkey/v1"
)

type IPasskeyV1 interface {
	DeletePasskey(ctx context.Context, req *v1.DeletePasskeyReq) (res *v1.DeletePasskeyRes, err error)
	BeginPasskeyLogin(ctx context.Context, req *v1.BeginPasskeyLoginReq) (res *v1.BeginPasskeyLoginRes, err error)
	FinishPasskeyLogin(ctx context.Context, req *v1.FinishPasskeyLoginReq) (res *v1.FinishPasskeyLoginRes, err error)
	BeginPasskeyRegistration(ctx context.Context, req *v1.BeginPasskeyRegistrationReq) (res *v1.BeginPasskeyRegistrationRes, err error)
	FinishPasskeyRegistration(ctx context.Context, req *v1.FinishPasskeyRegistrationReq) (res *v1.FinishPasskeyRegistrationRes, err error)
	UpdatePasskey(ctx context.Context, req *v1.UpdatePasskeyReq) (res *v1.UpdatePasskeyRes, err error)
	GetPasskeys(ctx context.Context, req *v1.GetPasskeysReq) (res *v1.GetPasskeysRes, err error)
}
