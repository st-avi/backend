package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) BeginRegister(ctx context.Context, req *v1.BeginRegisterReq) (res *v1.BeginRegisterRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	sessionId, totpQR, totpSecret, err := user.BeginRegister(ctx, req)
	if err != nil {
		return nil, respondError(r, err)
	}

	return &v1.BeginRegisterRes{
		SessionId:  sessionId,
		TotpQr:     totpQR,
		TotpSecret: totpSecret,
	}, nil
}
