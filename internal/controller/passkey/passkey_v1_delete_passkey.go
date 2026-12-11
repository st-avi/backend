package passkey

import (
	v1 "backend/api/passkey/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) DeletePasskey(ctx context.Context, req *v1.DeletePasskeyReq) (res *v1.DeletePasskeyRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	userId := r.GetCtxVar("userId").Int()

	name, err := user.DeletePasskey(ctx, userId, req.Id)
	if err != nil {
		return nil, respondError(ctx, r, err)
	}

	if u, getErr := user.GetUser(ctx, userId); getErr == nil {
		user.SendSecurityNotice(ctx, u.Email, "已刪除 Passkey",
			"你的 Stavi 帳號已刪除 Passkey「"+name+"」，之後將無法再使用這組 Passkey 登入。",
			user.SecurityNoticeWarnDefault, r.GetClientIp())
	} else {
		g.Log().Error(ctx, "刪除 Passkey 通知信寄送失敗（讀取使用者）: ", getErr)
	}

	return &v1.DeletePasskeyRes{Id: req.Id}, nil
}
