package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) DeletePasskey(ctx context.Context, req *v1.DeletePasskeyReq) (res *v1.DeletePasskeyRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	err = user.DeletePasskey(ctx, r.GetCtxVar("userId").Int(), req.Id)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	return &v1.DeletePasskeyRes{Id: req.Id}, nil
}
