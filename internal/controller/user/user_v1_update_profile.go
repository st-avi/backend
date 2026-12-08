package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (res *v1.UpdateProfileRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	u, err := user.UpdateProfile(ctx, r.GetCtxVar("userId").Int(), req)
	if err != nil {
		return nil, respondError(r, err)
	}

	return &v1.UpdateProfileRes{UserProfile: toUserProfile(u)}, nil
}
