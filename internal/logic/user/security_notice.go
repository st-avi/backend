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

// SendSecurityNotice 在背景寄出安全通知信（例如密碼已變更、登入信箱已變更）
func SendSecurityNotice(ctx context.Context, to, title, content, ip string) {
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
