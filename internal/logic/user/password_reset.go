package user

import (
	"backend/internal/consts"
	"backend/internal/dao"
	"backend/internal/model/entity"
	"backend/utility"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

const (
	passwordResetIpWindow   = time.Hour // 同一 IP 寄送次數的計算區間
	passwordResetIpMaxSends = 20        // 區間內同一 IP 最多寄送次數
)

// findUserByEmail 以正規化後的 email 查詢使用者（已軟刪除的視為不存在，回傳 nil）
func findUserByEmail(ctx context.Context, email string) (*entity.Users, error) {
	var user entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().Email, utility.NormalizeEmail(email)).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.WrapCode(gcode.CodeInternalError, err, "使用者讀取失敗")
	}
	if user.Id == 0 {
		return nil, nil
	}
	return &user, nil
}

// checkPasswordResetIpLimit 同一 IP 每小時最多請求 passwordResetIpMaxSends 次（每次請求都計數）
func checkPasswordResetIpLimit(ctx context.Context, ip string) error {
	if ip == "" {
		return nil
	}
	key := consts.CachePasswordResetIp + ip
	n, err := g.Redis().Incr(ctx, key)
	if err != nil {
		return gerror.WrapCode(gcode.CodeInternalError, err, "重設密碼寄送次數更新失敗")
	}
	if n == 1 {
		if _, err = g.Redis().Expire(ctx, key, int64(passwordResetIpWindow.Seconds())); err != nil {
			return gerror.WrapCode(gcode.CodeInternalError, err, "重設密碼寄送次數設定失敗")
		}
	}
	if n > passwordResetIpMaxSends {
		return ErrVerifyCodeTooFrequent
	}
	return nil
}

// SendPasswordResetCode 寄送忘記密碼驗證碼
func SendPasswordResetCode(ctx context.Context, email, ip string) error {
	const purpose = consts.VerifyPurposeResetPassword
	content := verifyCodeEmailContent[purpose]
	email = utility.NormalizeEmail(email)

	if err := checkPasswordResetIpLimit(ctx, ip); err != nil {
		return err
	}
	if err := checkVerifyCodeSendLimit(ctx, purpose, email); err != nil {
		return err
	}

	user, err := findUserByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user == nil {
		return nil
	}

	code, err := issueVerifyCode(ctx, purpose, email)
	if err != nil {
		return err
	}
	// 背景寄送，讓帳號存在與否的回應時間一致
	sendEmailAsync(ctx, "重設密碼驗證碼信", func() (utility.Email, error) {
		return newVerifyCodeEmail(email, content.title, content.description, code)
	})
	return nil
}

// ResetPassword 以 Email 驗證碼重設密碼，回傳使用者信箱（寄通知信用）
// 成功後清除驗證碼、撤銷所有 session、清除登入失敗次數；不簽發任何 token
func ResetPassword(ctx context.Context, email, code, newPassword string) (string, error) {
	const purpose = consts.VerifyPurposeResetPassword
	email = utility.NormalizeEmail(email)

	if err := CheckVerifyCode(ctx, purpose, email, code); err != nil {
		return "", err
	}

	user, err := findUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	// 驗證碼存在但帳號已不存在（例如寄送後被刪除），與驗證碼過期回相同錯誤
	if user == nil {
		ClearVerifyCode(ctx, purpose, email)
		return "", ErrVerifyCodeExpired
	}

	// 不清除驗證碼，讓使用者換個密碼重送
	if same, verifyErr := utility.VerifySecret(newPassword, user.Password); verifyErr == nil && same {
		return "", ErrPasswordUnchanged
	}

	hash, err := utility.HashSecret(newPassword)
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "密碼 Hash 失敗")
	}
	cols := dao.Users.Columns()
	result, err := dao.Users.Ctx(ctx).Where(cols.Id, user.Id).Data(g.Map{
		cols.Password:  hash,
		cols.UpdatedAt: gtime.Now(),
	}).Update()
	if err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "密碼更新失敗")
	}
	if n, _ := result.RowsAffected(); n == 0 {
		ClearVerifyCode(ctx, purpose, email)
		return "", ErrVerifyCodeExpired
	}

	ClearVerifyCode(ctx, purpose, email)
	if err = RevokeUserSessions(ctx, user.Id, ""); err != nil {
		return "", gerror.WrapCode(gcode.CodeInternalError, err, "撤銷 session 失敗")
	}
	clearLoginFailures(ctx, email)
	return user.Email, nil
}
