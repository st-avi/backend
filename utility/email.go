package utility

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/wneessen/go-mail"
)

// emailTimeout 為 SMTP 連線與指令的逾時時間
const emailTimeout = 30 * time.Second

type EmailCfg struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	FromName string `json:"fromName"`
}

type Email struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

var EmailDefaultCfg EmailCfg

func init() {
	ctx := gctx.New()

	emailCfg, err := gcfg.Instance().Get(ctx, "email")
	if err != nil {
		panic("email 讀取失敗: " + err.Error())
	}
	err = emailCfg.Scan(&EmailDefaultCfg)
	if err != nil {
		panic("email 解析失敗: " + err.Error())
	}
}

// SendEmail 透過 SMTP 寄出一封信（強制 STARTTLS）
func SendEmail(ctx context.Context, email Email) error {
	cfg := EmailDefaultCfg
	if cfg.Host == "" || cfg.Port == 0 || cfg.From == "" {
		return errors.New("email 設定不完整")
	}

	msg, err := newEmailMsg(cfg, email)
	if err != nil {
		return err
	}

	opts := []mail.Option{
		mail.WithPort(cfg.Port),
		mail.WithTLSPolicy(mail.TLSMandatory),
		mail.WithTimeout(emailTimeout),
	}
	if cfg.Username != "" {
		opts = append(opts,
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.Username),
			mail.WithPassword(cfg.Password),
		)
	}

	client, err := mail.NewClient(cfg.Host, opts...)
	if err != nil {
		return fmt.Errorf("SMTP client 初始化失敗: %w", err)
	}
	if err = client.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("寄送信件失敗: %w", err)
	}
	return nil
}

// newEmailMsg 依設定與信件內容組出 Msg
func newEmailMsg(cfg EmailCfg, email Email) (*mail.Msg, error) {
	if strings.ContainsAny(email.Subject, "\r\n") {
		return nil, errors.New("信件主旨不可包含換行")
	}
	if email.Text == "" && email.HTML == "" {
		return nil, errors.New("信件內容不可為空")
	}

	msg := mail.NewMsg()
	if err := msg.FromFormat(cfg.FromName, cfg.From); err != nil {
		return nil, fmt.Errorf("寄件者 Email 格式錯誤: %w", err)
	}
	if err := msg.To(email.To); err != nil {
		return nil, fmt.Errorf("收件者 Email 格式錯誤: %w", err)
	}
	msg.Subject(email.Subject)
	msg.SetDate()
	// go-mail 預設用主機名稱當 Message-ID 的網域，在容器內會是隨機 hostname，改用寄件者網域
	msg.SetMessageIDWithValue(newMessageID(cfg.From))

	switch {
	case email.Text != "" && email.HTML != "":
		msg.SetBodyString(mail.TypeTextPlain, email.Text)
		msg.AddAlternativeString(mail.TypeTextHTML, email.HTML)
	case email.HTML != "":
		msg.SetBodyString(mail.TypeTextHTML, email.HTML)
	default:
		msg.SetBodyString(mail.TypeTextPlain, email.Text)
	}
	return msg, nil
}

func newMessageID(fromAddress string) string {
	domain := "localhost"
	if at := strings.LastIndex(fromAddress, "@"); at != -1 {
		domain = fromAddress[at+1:]
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b) + "@" + domain
}

// NormalizeEmail 正規化 Email：去除前後空白並轉小寫
// 寫入、查詢資料庫與組 Redis key 前都要先經過這個函式，避免同一信箱因大小寫不同被視為不同帳號
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// MaskEmail 遮罩 Email 的本機部分，只保留第一個字元（例如 alice@example.com → a***@example.com）
func MaskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return "***"
	}
	first, _ := utf8.DecodeRuneInString(email)
	return string(first) + "***" + email[at:]
}
