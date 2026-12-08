package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"backend/utility"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) DeleteUser(ctx context.Context, req *v1.DeleteUserReq) (res *v1.DeleteUserRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	userId := r.GetCtxVar("userId").Int()

	email, err := user.DeleteAccount(ctx, userId, req.Password, req.Totp, req.Confirm)
	if err != nil {
		return nil, respondError(r, err)
	}

	if err = user.RevokeUserSessions(ctx, userId, ""); err != nil {
		g.Log().Error(ctx, "刪除帳號後撤銷 session 失敗: ", err)
	}
	r.Cookie.RemoveCookie("aToken", utility.JwtDomain, "/")
	r.Cookie.RemoveCookie("rToken", utility.JwtDomain, "/")

	user.SendSecurityNotice(ctx, email, "帳號已刪除", "你的 Stavi 帳號已刪除，所有裝置上的登入狀態已全部登出。", user.SecurityNoticeWarnAccountDeleted, r.GetClientIp())

	return &v1.DeleteUserRes{}, nil
}
