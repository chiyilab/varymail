// Package mail SMTP 邮件发送，配置来自后台「系统设置 → 邮件服务」。
// 支持 465（隐式 TLS）和 587/25（STARTTLS / 明文）。
// 未配置 SMTP 时视为开发模式：验证码不发信，只打印到日志。
package mail

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"strings"

	"vue-go-app/backend/internal/setting"
)

type Sender struct {
	Settings *setting.Store
}

func NewSender(st *setting.Store) *Sender {
	return &Sender{Settings: st}
}

// Enabled SMTP 是否已在后台配置
func (s *Sender) Enabled() bool {
	cfg := s.Settings.Get()
	return cfg.SMTPHost != "" && cfg.SMTPUser != ""
}

// SendCode 发送验证码邮件。purpose 如 "注册" / "找回密码"。开发模式下只打印日志。
func (s *Sender) SendCode(to, code, purpose string) error {
	cfg := s.Settings.Get()
	subject := fmt.Sprintf("%s %s验证码", cfg.SiteName, purpose)
	body := fmt.Sprintf(`<div style="max-width:480px;margin:0 auto;font-family:sans-serif">
<h2 style="color:#2b50e0">%s</h2>
<p>你的%s验证码是：</p>
<p style="font-size:32px;font-weight:800;letter-spacing:8px;color:#1a1a1a">%s</p>
<p style="color:#888;font-size:13px">验证码 10 分钟内有效。如果这不是你的操作，请忽略本邮件。</p>
</div>`, cfg.SiteName, purpose, code)
	return s.Send(to, subject, body)
}

// SendTest 后台「测试发送」
func (s *Sender) SendTest(to string) error {
	cfg := s.Settings.Get()
	return s.Send(to, fmt.Sprintf("%s SMTP 测试邮件", cfg.SiteName),
		`<p>这是一封测试邮件。收到即说明 SMTP 配置正确。</p>`)
}

// headerValue 清理拼进邮件头的值，去掉 CR/LF 防止头注入
func headerValue(v string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(v)
}

// Send 发送 HTML 邮件
func (s *Sender) Send(to, subject, htmlBody string) error {
	cfg := s.Settings.Get()
	if cfg.SMTPHost == "" || cfg.SMTPUser == "" {
		log.Printf("📧 [DEV] SMTP 未配置，邮件未发送。收件人 %s 主题 %q", to, subject)
		return nil
	}

	from := cfg.SMTPFrom
	if from == "" {
		from = cfg.SMTPUser
	}
	port := cfg.SMTPPort
	if port == 0 {
		port = 465
	}

	msg := []byte(fmt.Sprintf("From: %s <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		headerValue(cfg.SiteName), headerValue(from), headerValue(to), headerValue(subject), htmlBody))

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, port)
	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)

	if port == 465 {
		return sendImplicitTLS(addr, cfg.SMTPHost, auth, from, to, msg)
	}
	if cfg.SMTPStarttls {
		return sendStartTLS(addr, cfg.SMTPHost, auth, from, to, msg)
	}
	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}

// sendImplicitTLS 465 端口隐式 TLS，net/smtp.SendMail 不支持，需手动建连
func sendImplicitTLS(addr, host string, auth smtp.Auth, from, to string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()
	return transmit(client, auth, from, to, msg)
}

// sendStartTLS 587 等端口先明文连接再升级 TLS
func sendStartTLS(addr, host string, auth smtp.Auth, from, to string, msg []byte) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
		return err
	}
	return transmit(client, auth, from, to, msg)
}

func transmit(client *smtp.Client, auth smtp.Auth, from, to string, msg []byte) error {
	if err := client.Auth(auth); err != nil {
		return err
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
