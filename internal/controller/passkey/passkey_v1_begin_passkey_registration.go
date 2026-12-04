package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) BeginPasskeyRegistration(ctx context.Context, req *v1.BeginPasskeyRegistrationReq) (res *v1.BeginPasskeyRegistrationRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	creation, err := user.BeginPasskeyRegistration(ctx, r.GetCtxVar("userId").Int(), req.Password, req.Totp)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	return &v1.BeginPasskeyRegistrationRes{PublicKey: creation.Response}, nil
}
