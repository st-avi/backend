package auth

import (
	v1 "backend/api/auth/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) SendPasswordResetCode(ctx context.Context, req *v1.SendPasswordResetCodeReq) (res *v1.SendPasswordResetCodeRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	if err = user.SendPasswordResetCode(ctx, req.Email, r.GetClientIp()); err != nil {
		return nil, respondError(r, err)
	}

	return &v1.SendPasswordResetCodeRes{}, nil
}
