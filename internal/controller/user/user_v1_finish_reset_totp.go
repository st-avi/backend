package user

import (
	v1 "backend/api/user/v1"
	"backend/internal/logic/user"
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) FinishResetTotp(ctx context.Context, req *v1.FinishResetTotpReq) (res *v1.FinishResetTotpRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	userId := r.GetCtxVar("userId").Int()

	recoveryCodes, err := user.FinishResetTotp(ctx, userId, req.Totp)
	if err != nil {
		return nil, respondError(r, err)
	}

	// 驗證器已替換，新復原碼只會出現這一次
	if err = user.RevokeOtherSessionsAndReissue(ctx, r, userId); err != nil {
		g.Log().Error(ctx, "重設驗證器後撤銷 session 失敗: ", err)
	}

	if u, getErr := user.GetUser(ctx, userId); getErr == nil {
		user.SendSecurityNotice(ctx, u.Email, "驗證器已重設", "你的 Stavi 帳號已重新設定驗證器，原本的驗證器與復原碼已全部失效並已換發新的復原碼，其他裝置上的登入狀態已全部登出。", user.SecurityNoticeWarnTotpReset, r.GetClientIp())
	} else {
		g.Log().Error(ctx, "驗證器重設通知信寄送失敗（讀取使用者）: ", getErr)
	}

	return &v1.FinishResetTotpRes{
		RecoveryCodes: recoveryCodes,
	}, nil
}
