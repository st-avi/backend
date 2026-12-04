package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/consts"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) SendRegisterVerifyCode(ctx context.Context, req *v1.SendRegisterVerifyCodeReq) (res *v1.SendRegisterVerifyCodeRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	if err = user.CheckRegisterEmail(ctx, req.Email); err != nil {
		return nil, respondError(r, err)
	}

	if err = user.SendVerifyCode(ctx, consts.VerifyPurposeRegister, req.Email); err != nil {
		return nil, respondError(r, err)
	}

	return &v1.SendRegisterVerifyCodeRes{}, nil
}
