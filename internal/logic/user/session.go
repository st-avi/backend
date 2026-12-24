package user

import (
	"backend/internal/consts"
	"backend/utility"
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

const (
	accessTokenTTL  = time.Hour          // aToken 有效時間（JWT、cookie、revoked_before 共用）
	refreshTokenTTL = 7 * 24 * time.Hour // rToken 有效時間（JWT、cookie、白名單、使用者 JTI 集合共用）
)

// SetCacheAuthRTokenJTI 將 rToken 的 JTI 加入白名單，並記錄到該使用者的 JTI 集合（每次寫入都把集合 TTL 延長到 7 天）
func SetCacheAuthRTokenJTI(ctx context.Context, rToken string) error {
	rClaims, err := utility.ParseToken(rToken)
	if err != nil {
		return err
	}
	err = g.Redis().SetEX(ctx, consts.CacheAuthRTokenJTI+rClaims.ID,
		g.Map{
			"uid": rClaims.Subject,
		},
		int64(refreshTokenTTL.Seconds()),
	)
	if err != nil {
		return err
	}
	setKey := consts.CacheAuthUserRTokens + rClaims.Subject
	if _, err = g.Redis().SAdd(ctx, setKey, rClaims.ID); err != nil {
		return err
	}
	_, err = g.Redis().Expire(ctx, setKey, int64(refreshTokenTTL.Seconds()))
	return err
}

// DelCacheAuthRTokenJTI 從白名單移除單一 rToken JTI，並從使用者的 JTI 集合 SREM（登出、refresh 輪替用）
func DelCacheAuthRTokenJTI(ctx context.Context, rClaims *utility.JwtClaims) error {
	if _, err := g.Redis().Del(ctx, consts.CacheAuthRTokenJTI+rClaims.ID); err != nil {
		return err
	}
	_, err := g.Redis().SRem(ctx, consts.CacheAuthUserRTokens+rClaims.Subject, rClaims.ID)
	return err
}

// RevokeUserSessions 撤銷使用者的所有 session
func RevokeUserSessions(ctx context.Context, userId int, exceptJti string) error {
	uid := strconv.Itoa(userId)
	setKey := consts.CacheAuthUserRTokens + uid

	// revoked_before 的 TTL 不可短於 aToken 壽命，否則已撤銷的 aToken 會重新生效
	// 先寫 revoked_before，再刪 JTI：即使後續步驟失敗，aToken 也已經失效
	err := g.Redis().SetEX(ctx, consts.CacheAuthRevokedBefore+uid, time.Now().Unix(), int64(accessTokenTTL.Seconds()))
	if err != nil {
		return err
	}

	members, err := g.Redis().SMembers(ctx, setKey)
	if err != nil {
		return err
	}
	var jtiKeys []string
	var jtis []any
	for _, m := range members {
		jti := m.String()
		if jti == "" || jti == exceptJti {
			continue
		}
		jtiKeys = append(jtiKeys, consts.CacheAuthRTokenJTI+jti)
		jtis = append(jtis, jti)
	}
	if len(jtiKeys) == 0 {
		return nil
	}
	if _, err = g.Redis().Del(ctx, jtiKeys...); err != nil {
		return err
	}
	_, err = g.Redis().SRem(ctx, setKey, jtis[0], jtis[1:]...)
	return err
}

// RevokeOtherSessionsAndReissue 撤銷使用者其他所有 session，但讓目前這個裝置保持登入（例如改密碼）
func RevokeOtherSessionsAndReissue(ctx context.Context, r *ghttp.Request, userId int) error {
	if err := RevokeUserSessions(ctx, userId, ""); err != nil {
		g.Log().Error(ctx, "撤銷 session 失敗: ", err)
		return gerror.NewCode(gcode.CodeInternalError)
	}
	aToken, rToken, err := GenAuthToken(userId)
	if err != nil {
		return err
	}
	if err = SetCacheAuthRTokenJTI(ctx, rToken); err != nil {
		g.Log().Error(ctx, "寫入 rToken 白名單失敗: ", err)
		return gerror.NewCode(gcode.CodeInternalError)
	}
	SetAuthCookies(r, aToken, rToken)
	return nil
}

// IsATokenRevoked 檢查 aToken 是否在 RevokeUserSessions 之前簽發
func IsATokenRevoked(ctx context.Context, claims *utility.JwtClaims) (bool, error) {
	v, err := g.Redis().Get(ctx, consts.CacheAuthRevokedBefore+claims.Subject)
	if err != nil {
		return false, err
	}
	if v.IsNil() || v.IsEmpty() {
		return false, nil
	}
	if claims.IssuedAt == nil {
		return true, nil
	}
	return claims.IssuedAt.Unix() < v.Int64(), nil
}
