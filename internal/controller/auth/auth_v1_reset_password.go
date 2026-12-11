package auth

import (
	v1 "backend/api/auth/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

// ResetPassword 以 Email 驗證碼重設密碼
func (c *ControllerV1) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (res *v1.ResetPasswordRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	email, err := user.ResetPassword(ctx, req.Email, req.VerifyEmailCode, req.NewPassword)
	if err != nil {
		return nil, respondError(r, err)
	}

	user.SendSecurityNotice(ctx, email, "密碼已重設",
		"你的 Stavi 帳號密碼已透過「忘記密碼」重設，所有裝置上的登入狀態已全部登出。",
		user.SecurityNoticeWarnPasswordReset, r.GetClientIp())

	return &v1.ResetPasswordRes{}, nil
}
