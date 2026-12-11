package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) FinishRegister(ctx context.Context, req *v1.FinishRegisterReq) (res *v1.FinishRegisterRes, err error) {
	r := ghttp.RequestFromCtx(ctx)

	userId, recoveryCodes, err := user.FinishRegister(ctx, req.SessionId, req.Totp)
	if err != nil {
		return nil, respondError(r, err)
	}

	// 帳號已建立，直接登入；登入失敗時仍回傳復原碼（只會出現這一次），使用者可之後再自行登入
	aToken, rToken, err := user.GenAuthToken(userId)
	if err == nil {
		err = user.SetCacheAuthRTokenJTI(ctx, rToken)
	}
	if err != nil {
		g.Log().Error(ctx, "註冊後自動登入失敗: ", err)
	} else {
		user.SetAuthCookies(r, aToken, rToken)
	}

	if u, getErr := user.GetUser(ctx, userId); getErr == nil {
		user.SendWelcomeEmail(ctx, u.Email, u.Username)
	} else {
		g.Log().Error(ctx, "歡迎信寄送失敗（讀取使用者）: ", getErr)
	}

	return &v1.FinishRegisterRes{
		RecoveryCodes: recoveryCodes,
	}, nil
}
