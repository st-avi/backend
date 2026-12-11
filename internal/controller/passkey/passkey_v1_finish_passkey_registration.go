package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) FinishPasskeyRegistration(ctx context.Context, req *v1.FinishPasskeyRegistrationReq) (res *v1.FinishPasskeyRegistrationRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	userId := r.GetCtxVar("userId").Int()

	name, err := user.FinishPasskeyRegistration(ctx, userId, r.GetBody(), req.Name)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	if u, getErr := user.GetUser(ctx, userId); getErr == nil {
		user.SendSecurityNotice(ctx, u.Email, "已新增 Passkey",
			"你的 Stavi 帳號已新增一組 Passkey「"+name+"」，之後可以使用這組 Passkey 登入。",
			user.SecurityNoticeWarnPasskeyAdded, r.GetClientIp())
	} else {
		g.Log().Error(ctx, "新增 Passkey 通知信寄送失敗（讀取使用者）: ", getErr)
	}

	return &v1.FinishPasskeyRegistrationRes{}, nil
}
