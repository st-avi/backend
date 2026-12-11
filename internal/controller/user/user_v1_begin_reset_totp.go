package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) BeginResetTotp(ctx context.Context, req *v1.BeginResetTotpReq) (res *v1.BeginResetTotpRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	totpQR, totpSecret, err := user.BeginResetTotp(ctx, r.GetCtxVar("userId").Int(), req.Password, req.Totp, req.RecoveryCode)
	if err != nil {
		return nil, respondError(r, err)
	}

	return &v1.BeginResetTotpRes{
		TotpQr:     totpQR,
		TotpSecret: totpSecret,
	}, nil
}
