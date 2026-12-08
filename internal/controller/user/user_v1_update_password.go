package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) UpdatePassword(ctx context.Context, req *v1.UpdatePasswordReq) (res *v1.UpdatePasswordRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	userId := r.GetCtxVar("userId").Int()

	if err = user.ChangePassword(ctx, userId, req.Password, req.Totp, req.NewPassword); err != nil {
		return nil, respondError(r, err)
	}

	if err = user.RevokeOtherSessionsAndReissue(ctx, r, userId); err != nil {
		return nil, respondError(r, err)
	}

	if u, getErr := user.GetUser(ctx, userId); getErr == nil {
		user.SendSecurityNotice(ctx, u.Email, "密碼已變更", "你的 Stavi 帳號密碼已變更，其他裝置上的登入狀態已全部登出。", user.SecurityNoticeWarnDefault, r.GetClientIp())
	} else {
		g.Log().Error(ctx, "密碼變更通知信寄送失敗（讀取使用者）: ", getErr)
	}

	return &v1.UpdatePasswordRes{}, nil
}
