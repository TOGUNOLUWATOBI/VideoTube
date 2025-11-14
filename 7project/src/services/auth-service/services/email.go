package services

import (
	"auth/config"
	"fmt"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
	"gopkg.in/gomail.v2"
)

type EmailService struct {
	config *config.Config
}

func NewEmailService(cfg *config.Config) *EmailService {
	return &EmailService{config: cfg}
}

func (e *EmailService) SendEmailVerification(email, token, username string) error {
	subject := "Verify Your Email Address"
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", e.config.FrontendURL, token)

	body := fmt.Sprintf(`
		<h2>Welcome %s!</h2>
		<p>Thank you for registering. Please verify your email address by clicking the link below:</p>
		<a href="%s">Verify Email</a>
		<p>If the link doesn't work, copy and paste this URL into your browser:</p>
		<p>%s</p>
		<p>This link will expire in 24 hours.</p>
	`, username, verifyURL, verifyURL)

	return e.sendEmail(email, subject, body)
}

func (e *EmailService) SendPasswordReset(email, token, username string) error {
	subject := "Reset Your Password"
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", e.config.FrontendURL, token)

	body := fmt.Sprintf(`
		<h2>Password Reset Request</h2>
		<p>Hi %s,</p>
		<p>You requested to reset your password. Click the link below to reset it:</p>
		<a href="%s">Reset Password</a>
		<p>If the link doesn't work, copy and paste this URL into your browser:</p>
		<p>%s</p>
		<p>This link will expire in 1 hour.</p>
		<p>If you didn't request this, please ignore this email.</p>
	`, username, resetURL, resetURL)

	return e.sendEmail(email, subject, body)
}

func (e *EmailService) sendEmail(to, subject, body string) error {
	// Prefer SendGrid if API key is provided
	if e.config.SendGridAPIKey != "" {
		fromAddr := e.config.SendGridFrom
		if fromAddr == "" {
			fromAddr = "no-reply@yourapp.com"
		}

		from := mail.NewEmail("No Reply", fromAddr)
		toEmail := mail.NewEmail("", to)
		message := mail.NewSingleEmail(from, subject, toEmail, "", body)

		client := sendgrid.NewSendClient(e.config.SendGridAPIKey)
		resp, err := client.Send(message)
		if err != nil {
			return fmt.Errorf("sendgrid send error: %w", err)
		}
		if resp.StatusCode >= 400 {
			return fmt.Errorf("sendgrid returned status %d: %s", resp.StatusCode, resp.Body)
		}
		return nil
	}

	// Fallback to SMTP if configured
	if e.config.SMTPHost == "" {
		// For development/testing - just log the email
		fmt.Printf("Email would be sent to %s with subject: %s\n", to, subject)
		fmt.Printf("Body: %s\n", body)
		return nil
	}

	m := gomail.NewMessage()
	m.SetHeader("From", e.config.SMTPFrom)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	port := 587
	if e.config.SMTPPort != "" {
		fmt.Sscanf(e.config.SMTPPort, "%d", &port)
	}

	d := gomail.NewDialer(e.config.SMTPHost, port, e.config.SMTPUsername, e.config.SMTPPassword)
	return d.DialAndSend(m)
}
