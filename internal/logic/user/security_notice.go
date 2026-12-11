package user

import (
	"backend/utility"
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// backgroundEmailTimeout 為背景寄送通知信的最長時間（含 SMTP 連線）
const backgroundEmailTimeout = time.Minute

// taipeiLocation 通知信時間一律以台灣時間（UTC+8，無日光節約）顯示
var taipeiLocation = time.FixedZone("Asia/Taipei", 8*60*60)

type SecurityNoticeWarning string

const (
	SecurityNoticeWarnDefault        SecurityNoticeWarning = "你的帳號可能已遭他人使用，請立即登入 Stavi 修改密碼，並檢查帳號設定與 Passkey；若已無法登入，請盡快與我們聯繫。"
	SecurityNoticeWarnEmailChanged   SecurityNoticeWarning = "你的帳號可能已遭他人使用，且已無法再用這個信箱登入，請盡快與我們聯繫。"
	SecurityNoticeWarnAccountDeleted SecurityNoticeWarning = "你的帳號可能已遭他人刪除，請盡快與我們聯繫。"
	SecurityNoticeWarnTotpReset      SecurityNoticeWarning = "你的帳號可能已遭他人使用，原本的驗證器與復原碼皆已失效，請盡快與我們聯繫。"
	SecurityNoticeWarnRecoveryCode   SecurityNoticeWarning = "你的帳號密碼與復原碼可能已外洩，請立即登入 Stavi 修改密碼並重新設定驗證器（舊復原碼會全部失效），同時檢查帳號設定與 Passkey；若已無法登入，請盡快與我們聯繫。"
	SecurityNoticeWarnPasswordReset  SecurityNoticeWarning = "若這不是你本人的操作，代表你的信箱可能已遭他人使用。由於登入仍需驗證器，對方無法僅憑新密碼登入你的帳號；請立即確認信箱安全，並透過「忘記密碼」重新設定密碼。"
	SecurityNoticeWarnPasskeyAdded   SecurityNoticeWarning = "他人可能已能用這組 Passkey 登入你的帳號，請立即登入 Stavi 刪除這組 Passkey 並修改密碼，同時檢查帳號設定與其他 Passkey；若已無法登入，請盡快與我們聯繫。"
)

// sendEmailAsync 在背景產生並寄出信件
func sendEmailAsync(ctx context.Context, label string, build func() (utility.Email, error)) {
	bgCtx := context.WithoutCancel(ctx)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				g.Log().Errorf(bgCtx, "寄送%s panic: %v", label, r)
			}
		}()

		mail, err := build()
		if err != nil {
			g.Log().Errorf(bgCtx, "%s產生失敗: %v", label, err)
			return
		}

		sendCtx, cancel := context.WithTimeout(bgCtx, backgroundEmailTimeout)
		defer cancel()
		if err = utility.SendEmail(sendCtx, mail); err != nil {
			g.Log().Errorf(bgCtx, "%s寄送失敗: %v", label, err)
		}
	}()
}

// SendSecurityNotice 在背景寄出安全通知信
func SendSecurityNotice(ctx context.Context, to, title, content string, warning SecurityNoticeWarning, ip string) {
	now := time.Now().In(taipeiLocation).Format("2006-01-02 15:04:05 (UTC+8)")

	sendEmailAsync(ctx, "安全通知信（"+title+"）", func() (utility.Email, error) {
		return utility.NewTemplateEmail(to, utility.EmailTemplateSecurityNotice, g.Map{
			"Title":   title,
			"Content": content,
			"Time":    now,
			"IP":      ip,
			"Warning": string(warning),
		})
	})
}

// SendWelcomeEmail 在背景寄出註冊完成的歡迎信
func SendWelcomeEmail(ctx context.Context, to, username string) {
	sendEmailAsync(ctx, "歡迎信", func() (utility.Email, error) {
		return utility.NewTemplateEmail(to, utility.EmailTemplateWelcome, g.Map{
			"Username":          username,
			"RecoveryCodeCount": utility.RecoveryCodeCount,
		})
	})
}
