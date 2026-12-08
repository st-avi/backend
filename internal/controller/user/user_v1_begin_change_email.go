package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) BeginChangeEmail(ctx context.Context, req *v1.BeginChangeEmailReq) (res *v1.BeginChangeEmailRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	err = user.BeginChangeEmail(ctx, r.GetCtxVar("userId").Int(), req.Password, req.Totp, req.NewEmail)
	if err != nil {
		return nil, respondError(r, err)
	}

	return &v1.BeginChangeEmailRes{}, nil
}
