package user

import (
	"backend/internal/consts"
	"backend/utility"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"math/big"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const (
	VerifyCodeTTL         = 10 * time.Minute // 驗證碼有效時間
	verifyCodeCooldown    = time.Minute      // 同一信箱兩次寄送的最短間隔
	verifyCodeSendWindow  = time.Hour        // 寄送次數的計算區間
	verifyCodeMaxSends    = 5                // 區間內同一信箱最多寄送次數
	verifyCodeMaxAttempts = 5                // 同一組驗證碼最多可嘗試次數
)

type verifyCodeEmail struct {
	title        string // 標題（同時用於信件主旨）
	description  string // 驗證碼上方的說明
	ignoreNotice string // 非本人操作時的說明（信件底部）
}

var (
	ErrVerifyCodeTooFrequent     = gerror.NewCode(gcode.CodeSecurityReason, "驗證碼寄送過於頻繁，請稍後再試")
	ErrVerifyCodeExpired         = gerror.NewCode(gcode.CodeValidationFailed, "Email 驗證碼已過期或不存在")
	ErrVerifyCodeWrong           = gerror.NewCode(gcode.CodeValidationFailed, "Email 驗證碼錯誤")
	ErrVerifyCodeTooManyAttempts = gerror.NewCode(gcode.CodeValidationFailed, "Email 驗證碼錯誤次數過多，請重新取得驗證碼")
	verifyCodeEmailContent       = map[consts.VerifyPurpose]verifyCodeEmail{
		consts.VerifyPurposeRegister:      {"Stavi 註冊驗證碼", "感謝你註冊 Stavi！", "如果這不是你本人的操作，請忽略這封信。"},
		consts.VerifyPurposeChangeEmail:   {"Stavi 變更信箱驗證碼", "你正在將 Stavi 帳號的登入信箱變更為此信箱。", "如果這不是你本人的操作，請忽略這封信，你的信箱不會被做任何變更。"},
		consts.VerifyPurposeResetPassword: {"Stavi 重設密碼驗證碼", "你正在重設 Stavi 帳號的密碼。", "如果這不是你本人的操作，請忽略這封信，你的密碼不會被變更。"},
	}
)

// verifyCodeKey 組驗證碼相關的 Redis key，email 一律正規化，確保寄送與驗證兩端一致
func verifyCodeKey(purpose consts.VerifyPurpose, kind, email string) string {
	return consts.CacheVerifyCodePrefix + string(purpose) + ":" + kind + ":" + utility.NormalizeEmail(email)
}

// SendVerifyCode 產生驗證碼並寄到指定信箱，同一信箱有寄送冷卻與次數上限
func SendVerifyCode(ctx context.Context, purpose consts.VerifyPurpose, email string) error {
	content, ok := verifyCodeEmailContent[purpose]
	if !ok {
		return gerror.NewCodef(gcode.CodeInternalError, "未知的驗證碼用途: %s", purpose)
	}
	email = utility.NormalizeEmail(email)

	if err := checkVerifyCodeSendLimit(ctx, purpose, email); err != nil {
		return err
	}

	code, err := issueVerifyCode(ctx, purpose, email)
	if err != nil {
		return err
	}

	mail, err := newVerifyCodeEmail(email, content, code)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼信件產生失敗")
	}
	if err = utility.SendEmail(ctx, mail); err != nil {
		// 寄送失敗時解除冷卻，讓使用者可以馬上重試
		if _, delErr := g.Redis().Del(ctx, verifyCodeKey(purpose, "cooldown", email)); delErr != nil {
			g.Log().Error(ctx, "解除驗證碼冷卻失敗: ", delErr)
		}
		return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼信件寄送失敗")
	}
	return nil
}

// checkVerifyCodeSendLimit 檢查並記錄同一信箱的寄送冷卻與區間內寄送次數
func checkVerifyCodeSendLimit(ctx context.Context, purpose consts.VerifyPurpose, email string) error {
	var (
		cooldownKey = verifyCodeKey(purpose, "cooldown", email)
		sendsKey    = verifyCodeKey(purpose, "sends", email)
	)

	// 寄送冷卻：key 已存在代表冷卻中
	cooldownSec := int64(verifyCodeCooldown.Seconds())
	set, err := g.Redis().Set(ctx, cooldownKey, 1, gredis.SetOption{
		TTLOption: gredis.TTLOption{EX: &cooldownSec},
		NX:        true,
	})
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼冷卻設定失敗")
	}
	if set.IsNil() {
		return ErrVerifyCodeTooFrequent
	}

	// 區間內寄送次數上限
	sends, err := g.Redis().Incr(ctx, sendsKey)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼寄送次數更新失敗")
	}
	if sends == 1 {
		if _, err = g.Redis().Expire(ctx, sendsKey, int64(verifyCodeSendWindow.Seconds())); err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼寄送次數設定失敗")
		}
	}
	if sends > verifyCodeMaxSends {
		return ErrVerifyCodeTooFrequent
	}
	return nil
}

// issueVerifyCode 產生新驗證碼並存入 Redis（覆蓋舊碼），同時重設嘗試次數
func issueVerifyCode(ctx context.Context, purpose consts.VerifyPurpose, email string) (string, error) {
	code, err := genVerifyCode()
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼產生失敗")
	}
	if err = g.Redis().SetEX(ctx, verifyCodeKey(purpose, "code", email), code, int64(VerifyCodeTTL.Seconds())); err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼儲存失敗")
	}
	// 新驗證碼重新計算嘗試次數
	if _, err = g.Redis().Del(ctx, verifyCodeKey(purpose, "attempts", email)); err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼嘗試次數重設失敗")
	}
	return code, nil
}

// newVerifyCodeEmail 組驗證碼信件
func newVerifyCodeEmail(to string, content verifyCodeEmail, code string) (utility.Email, error) {
	return utility.NewTemplateEmail(to, utility.EmailTemplateVerifyCode, g.Map{
		"Title":         content.title,
		"Description":   content.description,
		"IgnoreNotice":  content.ignoreNotice,
		"Code":          code,
		"ExpireMinutes": int(VerifyCodeTTL.Minutes()),
	})
}

// CheckVerifyCode 檢查驗證碼，錯誤次數達上限時驗證碼直接失效
// 驗證成功後不會刪除驗證碼，需在後續操作完成後呼叫 ClearVerifyCode
func CheckVerifyCode(ctx context.Context, purpose consts.VerifyPurpose, email, code string) error {
	codeKey := verifyCodeKey(purpose, "code", email)
	attemptsKey := verifyCodeKey(purpose, "attempts", email)

	stored, err := g.Redis().Get(ctx, codeKey)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼讀取失敗")
	}
	if stored.IsNil() || stored.IsEmpty() {
		return ErrVerifyCodeExpired
	}

	attempts, err := g.Redis().Incr(ctx, attemptsKey)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼嘗試次數更新失敗")
	}
	if attempts == 1 {
		if _, err = g.Redis().Expire(ctx, attemptsKey, int64(VerifyCodeTTL.Seconds())); err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "驗證碼嘗試次數設定失敗")
		}
	}
	if attempts > verifyCodeMaxAttempts {
		ClearVerifyCode(ctx, purpose, email)
		return ErrVerifyCodeTooManyAttempts
	}

	if subtle.ConstantTimeCompare([]byte(code), stored.Bytes()) != 1 {
		return ErrVerifyCodeWrong
	}
	return nil
}

// ClearVerifyCode 清除驗證碼與嘗試次數（寄送冷卻與次數上限保留）
func ClearVerifyCode(ctx context.Context, purpose consts.VerifyPurpose, email string) {
	_, err := g.Redis().Del(ctx,
		verifyCodeKey(purpose, "code", email),
		verifyCodeKey(purpose, "attempts", email),
	)
	if err != nil {
		g.Log().Error(ctx, "清理 Email 驗證碼失敗: ", err)
	}
}

// genVerifyCode 產生 6 位數字驗證碼
func genVerifyCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
