package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"backend/utility"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) FinishChangeEmail(ctx context.Context, req *v1.FinishChangeEmailReq) (res *v1.FinishChangeEmailRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	oldEmail, newEmail, err := user.FinishChangeEmail(ctx, r.GetCtxVar("userId").Int(), req.VerifyEmailCode)
	if err != nil {
		return nil, respondError(r, err)
	}

	user.SendSecurityNotice(ctx, oldEmail, "登入信箱已變更",
		"你的 Stavi 帳號登入信箱已變更為 "+utility.MaskEmail(newEmail)+"，之後請使用新信箱登入。",
		user.SecurityNoticeWarnEmailChanged, r.GetClientIp())

	return &v1.FinishChangeEmailRes{Email: newEmail}, nil
}
