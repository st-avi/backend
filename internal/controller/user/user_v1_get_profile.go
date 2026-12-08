package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) GetProfile(ctx context.Context, req *v1.GetProfileReq) (res *v1.GetProfileRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	u, err := user.GetUser(ctx, r.GetCtxVar("userId").Int())
	if err != nil {
		return nil, respondError(r, err)
	}

	return &v1.GetProfileRes{UserProfile: toUserProfile(u)}, nil
}
