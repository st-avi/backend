package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) FinishPasskeyRegistration(ctx context.Context, req *v1.FinishPasskeyRegistrationReq) (res *v1.FinishPasskeyRegistrationRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	err = user.FinishPasskeyRegistration(ctx, r.GetCtxVar("userId").Int(), r.GetBody(), req.Name)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	return &v1.FinishPasskeyRegistrationRes{}, nil
}
