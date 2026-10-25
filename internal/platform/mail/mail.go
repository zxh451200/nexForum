// Package mail 是业务侧最小可用邮件层：SMTP 发送器 + 未配置时的 noop 发送器。
// 框架 pkg/mail 目前只有占位，未提供 API；这里不修改框架，只在用户区自建。
package mail

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

// Message 是一封纯文本 + HTML 的邮件。
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

// Sender 是发送接口，便于测试替换。
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// Config 从环境变量读取：NEXFORUM_SMTP_*（未配置 host 时使用 noop）。
type Config struct {
	Host    string
	Port    int
	User    string
	Pass    string
	From    string
	Timeout time.Duration
}

// FromEnv 读取 NEXFORUM_SMTP_* 环境变量。
func FromEnv() Config {
	port, _ := strconv.Atoi(strings.TrimSpace(os.Getenv("NEXFORUM_SMTP_PORT")))
	if port <= 0 {
		port = 587
	}
	timeout := 10 * time.Second
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv("NEXFORUM_SMTP_TIMEOUT_SECONDS"))); err == nil && v > 0 {
		timeout = time.Duration(v) * time.Second
	}
	return Config{
		Host:    strings.TrimSpace(os.Getenv("NEXFORUM_SMTP_HOST")),
		Port:    port,
		User:    strings.TrimSpace(os.Getenv("NEXFORUM_SMTP_USER")),
		Pass:    os.Getenv("NEXFORUM_SMTP_PASS"),
		From:    strings.TrimSpace(os.Getenv("NEXFORUM_SMTP_FROM")),
		Timeout: timeout,
	}
}

// Configured 表示是否配置了可用的 SMTP。
func (c Config) Configured() bool { return c.Host != "" }

// NewSender 根据配置返回 SMTP 或 noop 发送器。
func NewSender(c Config) Sender {
	if !c.Configured() {
		return noopSender{}
	}
	from := c.From
	if from == "" {
		from = "noreply@" + c.Host
	}
	c.From = from
	return &smtpSender{cfg: c}
}

// noopSender 在未配置 SMTP 时吞掉邮件，仅保证调用方行为一致。
type noopSender struct{}

func (noopSender) Send(context.Context, Message) error { return nil }

type smtpSender struct{ cfg Config }

func (s *smtpSender) Send(ctx context.Context, msg Message) error {
	if msg.To == "" {
		return fmt.Errorf("mail: empty recipient")
	}
	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	var auth smtp.Auth
	if s.cfg.User != "" {
		auth = smtp.PlainAuth("", s.cfg.User, s.cfg.Pass, s.cfg.Host)
	}
	body := buildMIME(s.cfg.From, msg)
	// 465 是隐式 TLS（SMTPS）；net/smtp.SendMail 只支持明文+STARTTLS，需要单独处理。
	if s.cfg.Port == 465 {
		return s.sendImplicitTLS(ctx, addr, auth, body, msg.To)
	}
	done := make(chan error, 1)
	go func() { done <- smtp.SendMail(addr, auth, s.cfg.From, []string{msg.To}, body) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(s.cfg.Timeout):
		return fmt.Errorf("mail: send timeout")
	}
}

func buildMIME(from string, msg Message) []byte {
	boundary := "nexforum-boundary"
	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + msg.To + "\r\n")
	b.WriteString("Subject: " + msg.Subject + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: multipart/alternative; boundary=" + boundary + "\r\n\r\n")
	b.WriteString("--" + boundary + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + msg.Text + "\r\n")
	b.WriteString("--" + boundary + "\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n" + msg.HTML + "\r\n")
	b.WriteString("--" + boundary + "--\r\n")
	return []byte(b.String())
}

// sendImplicitTLS 连接 465 端口（握手即 TLS），再走标准 SMTP 会话。
func (s *smtpSender) sendImplicitTLS(ctx context.Context, addr string, auth smtp.Auth, body []byte, to string) error {
	dialer := &net.Dialer{Timeout: s.cfg.Timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
		ServerName: s.cfg.Host,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(s.cfg.Timeout))
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return err
			}
		}
	}
	if err := client.Mail(s.cfg.From); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
