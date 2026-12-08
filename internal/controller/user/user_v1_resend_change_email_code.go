package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) ResendChangeEmailCode(ctx context.Context, req *v1.ResendChangeEmailCodeReq) (res *v1.ResendChangeEmailCodeRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	if err = user.ResendChangeEmailCode(ctx, r.GetCtxVar("userId").Int()); err != nil {
		return nil, respondError(r, err)
	}

	return &v1.ResendChangeEmailCodeRes{}, nil
}
