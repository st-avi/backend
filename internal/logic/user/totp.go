package user

import (
	"backend/internal/consts"
	"backend/utility"
	"context"
	"strconv"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// VerifyUserTotp 驗證使用者的 TOTP 碼（encryptedSecret 為資料庫中加密後的值）
// 驗證成功後會把該組碼標記為已使用，同一組碼不能再用第二次（RFC 6238 §5.2）
func VerifyUserTotp(ctx context.Context, userId int, encryptedSecret, code string) (bool, error) {
	if encryptedSecret == "" {
		return false, nil
	}
	secret, err := utility.DecryptTotpSecret(encryptedSecret)
	if err != nil {
		return false, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP secret 解密失敗")
	}
	if !utility.ValidateTotp(code, secret) {
		return false, nil
	}
	return markTotpUsed(ctx, userId, code)
}

// markTotpUsed 標記 TOTP 碼已使用；回傳 false 代表這組碼先前已被使用過
func markTotpUsed(ctx context.Context, userId int, code string) (bool, error) {
	ttl := int64(utility.TotpCodeTTL.Seconds())
	set, err := g.Redis().Set(ctx, consts.CacheTotpUsed+strconv.Itoa(userId)+":"+code, 1, gredis.SetOption{
		TTLOption: gredis.TTLOption{EX: &ttl},
		NX:        true,
	})
	if err != nil {
		return false, gerror.WrapCode(gcode.CodeInternalError, err, "TOTP 使用紀錄寫入失敗")
	}
	return !set.IsNil(), nil
}
