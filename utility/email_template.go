package utility

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io/fs"
	"path"
	"strings"
	texttemplate "text/template"
)

type EmailTemplate string

const (
	EmailTemplateVerifyCode     EmailTemplate = "verify_code"
	EmailTemplateSecurityNotice EmailTemplate = "security_notice"
	EmailTemplateWelcome        EmailTemplate = "welcome"
)

// 每個信件模板需要兩個檔案：
//   - {name}.txt：text/template，需 define "subject"、"content"
//   - {name}.html：html/template，需 define "preheader"、"content"
//
// 兩者分別套用 layout.txt、layout.html 這兩個共用外框。
//
//go:embed templates/email/*.html templates/email/*.txt
var emailTemplateFS embed.FS

const emailTemplateDir = "templates/email"

var (
	emailHTMLTemplates = map[EmailTemplate]*htmltemplate.Template{}
	emailTextTemplates = map[EmailTemplate]*texttemplate.Template{}
)

func init() {
	htmlLayout := htmltemplate.Must(htmltemplate.ParseFS(emailTemplateFS, path.Join(emailTemplateDir, "layout.html")))
	textLayout := texttemplate.Must(texttemplate.ParseFS(emailTemplateFS, path.Join(emailTemplateDir, "layout.txt")))

	entries, err := fs.ReadDir(emailTemplateFS, emailTemplateDir)
	if err != nil {
		panic("email 模板讀取失敗: " + err.Error())
	}
	for _, entry := range entries {
		file := entry.Name()
		if strings.HasPrefix(file, "layout.") {
			continue
		}
		filePath := path.Join(emailTemplateDir, file)
		name := EmailTemplate(strings.TrimSuffix(file, path.Ext(file)))

		switch path.Ext(file) {
		case ".html":
			tpl := htmltemplate.Must(htmlLayout.Clone())
			emailHTMLTemplates[name] = htmltemplate.Must(tpl.ParseFS(emailTemplateFS, filePath))
		case ".txt":
			tpl := texttemplate.Must(textLayout.Clone())
			emailTextTemplates[name] = texttemplate.Must(tpl.ParseFS(emailTemplateFS, filePath))
		}
	}

	for name := range emailTextTemplates {
		if _, ok := emailHTMLTemplates[name]; !ok {
			panic("email 模板缺少 HTML 版本: " + string(name))
		}
	}
	for name := range emailHTMLTemplates {
		if _, ok := emailTextTemplates[name]; !ok {
			panic("email 模板缺少純文字版本: " + string(name))
		}
	}
}

// NewTemplateEmail 依模板產生信件（主旨、純文字、HTML）
func NewTemplateEmail(to string, name EmailTemplate, data any) (Email, error) {
	htmlTpl, ok := emailHTMLTemplates[name]
	if !ok {
		return Email{}, fmt.Errorf("找不到 email 模板: %s", name)
	}
	textTpl := emailTextTemplates[name]

	var subject, text, html bytes.Buffer
	if err := textTpl.ExecuteTemplate(&subject, "subject", data); err != nil {
		return Email{}, fmt.Errorf("email 主旨產生失敗: %w", err)
	}
	if err := textTpl.ExecuteTemplate(&text, "layout.txt", data); err != nil {
		return Email{}, fmt.Errorf("email 純文字內容產生失敗: %w", err)
	}
	if err := htmlTpl.ExecuteTemplate(&html, "layout.html", data); err != nil {
		return Email{}, fmt.Errorf("email HTML 內容產生失敗: %w", err)
	}

	return Email{
		To:      to,
		Subject: strings.TrimSpace(subject.String()),
		Text:    strings.TrimSpace(text.String()),
		HTML:    html.String(),
	}, nil
}
