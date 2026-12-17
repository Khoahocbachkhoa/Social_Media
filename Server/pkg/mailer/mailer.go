package mailer

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strings"
)

type Mailer struct {
	host string
	port string
	user string
	pass string
}

func NewMailer(host, port, user, pass string) *Mailer {
	return &Mailer{
		host: host,
		port: port,
		user: user,
		pass: pass,
	}
}

func buildOtpEmailHtml(heading, description, otp string, expireMinutes int) string {
	return fmt.Sprintf(`
		<div style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Arial, sans-serif; font-size: 14px; line-height: 1.6; color: #222222;">
			<p style="margin: 0 0 16px 0;">%s</p>
			<p style="margin: 0 0 16px 0;">%s</p>
			<p style="margin: 0 0 16px 0;">
				Mã xác thực của bạn là: <strong>%s</strong><br />
				Mã này có hiệu lực trong vòng %d phút.
			</p>
			<p style="margin: 0 0 16px 0;">Nếu bạn không yêu cầu mã này, vui lòng bỏ qua email.</p>
			<p style="margin: 0;">--<br />Social Media</p>
		</div>
	`, heading, description, otp, expireMinutes)
}

func (m *Mailer) sendOtpEmail(email, otp, subject, heading, description string) error {
	if strings.TrimSpace(m.user) == "" || strings.TrimSpace(m.pass) == "" {
		return errors.New("Missing Mail username or password")
	}
	if email == "" || otp == "" {
		return errors.New("Missing email or otp")
	}

	body := buildOtpEmailHtml(heading, description, otp, 5)

	msg := strings.Join([]string{
		fmt.Sprintf("From: \"Social media\" <%s>", m.user),
		fmt.Sprintf("To: %s", email),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := net.JoinHostPort(m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)

	if m.port == "465" {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: m.host})
		if err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, m.host)
		if err != nil {
			return err
		}
		defer client.Close()
		if err := client.Auth(auth); err != nil {
			return err
		}
		if err := client.Mail(m.user); err != nil {
			return err
		}
		if err := client.Rcpt(email); err != nil {
			return err
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(msg)); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		return client.Quit()
	}

	if err := smtp.SendMail(addr, auth, m.user, []string{email}, []byte(msg)); err != nil {
		log.Printf("[SMTP] Failed to send email: %v", err)
		return err
	}
	log.Printf("[SMTP] Successfully sent email %s", email)
	return nil
}

func (m *Mailer) SendOTP(email, otp string) error {
	return m.sendOtpEmail(
		email,
		otp,
		fmt.Sprintf("%s là mã xác thực tài khoản của bạn", otp),
		"Chào mừng bạn đến với Social App!",
		"Bạn vừa đăng ký hoặc yêu cầu xác thực tài khoản. Dưới đây là mã OTP của bạn:",
	)
}

func (m *Mailer) SendResetPasswordOTP(email, otp string) error {
	return m.sendOtpEmail(
		email,
		otp,
		fmt.Sprintf("%s là mã đặt lại mật khẩu của bạn", otp),
		"Đặt lại mật khẩu",
		"Bạn vừa yêu cầu đặt lại mật khẩu cho tài khoản của mình. Dưới đây là mã OTP xác nhận của bạn:",
	)
}
