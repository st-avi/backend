package user

import (
	"backend/utility"
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// securityNoticeTimeout 為背景寄送安全通知信的最長時間（含 SMTP 連線）
const securityNoticeTimeout = time.Minute

// taipeiLocation 通知信時間一律以台灣時間（UTC+8，無日光節約）顯示
var taipeiLocation = time.FixedZone("Asia/Taipei", 8*60*60)

type SecurityNoticeWarning string

const (
	SecurityNoticeWarnDefault        SecurityNoticeWarning = "你的帳號可能已遭他人使用，請立即登入 Stavi 修改密碼，並檢查帳號設定與 Passkey；若已無法登入，請盡快與我們聯繫。"
	SecurityNoticeWarnEmailChanged   SecurityNoticeWarning = "你的帳號可能已遭他人使用，且已無法再用這個信箱登入，請盡快與我們聯繫。"
	SecurityNoticeWarnAccountDeleted SecurityNoticeWarning = "你的帳號可能已遭他人刪除，請盡快與我們聯繫。"
	SecurityNoticeWarnTotpReset      SecurityNoticeWarning = "你的帳號可能已遭他人使用，原本的驗證器與復原碼皆已失效，請盡快與我們聯繫。"
	SecurityNoticeWarnRecoveryCode   SecurityNoticeWarning = "你的帳號密碼與復原碼可能已外洩，請立即登入 Stavi 修改密碼並重新設定驗證器（舊復原碼會全部失效），同時檢查帳號設定與 Passkey；若已無法登入，請盡快與我們聯繫。"
)

// SendSecurityNotice 在背景寄出安全通知信（例如密碼已變更、登入信箱已變更）
func SendSecurityNotice(ctx context.Context, to, title, content string, warning SecurityNoticeWarning, ip string) {
	now := time.Now().In(taipeiLocation).Format("2006-01-02 15:04:05 (UTC+8)")
	bgCtx := context.WithoutCancel(ctx)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				g.Log().Errorf(bgCtx, "寄送安全通知信 panic: %v", r)
			}
		}()

		mail, err := utility.NewTemplateEmail(to, utility.EmailTemplateSecurityNotice, g.Map{
			"Title":   title,
			"Content": content,
			"Time":    now,
			"IP":      ip,
			"Warning": string(warning),
		})
		if err != nil {
			g.Log().Errorf(bgCtx, "安全通知信產生失敗（%s）: %v", title, err)
			return
		}

		sendCtx, cancel := context.WithTimeout(bgCtx, securityNoticeTimeout)
		defer cancel()
		if err = utility.SendEmail(sendCtx, mail); err != nil {
			g.Log().Errorf(bgCtx, "安全通知信寄送失敗（%s）: %v", title, err)
		}
	}()
}
