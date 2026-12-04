package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) UpdatePasskey(ctx context.Context, req *v1.UpdatePasskeyReq) (res *v1.UpdatePasskeyRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	err = user.RenamePasskey(ctx, r.GetCtxVar("userId").Int(), req.Id, req.Name)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	return &v1.UpdatePasskeyRes{Id: req.Id, Name: strings.TrimSpace(req.Name)}, nil
}
