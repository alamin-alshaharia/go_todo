package email

import (
	"github.com/alamin-alshaharia/go_todo/config"
	"gopkg.in/gomail.v2"
)

func SendVerificationEmail(to, token string, cfg *config.Config) error {
	mailer := gomail.NewMessage()
	mailer.SetHeader("From", cfg.Server.EmailFrom) // ← From .env
	mailer.SetHeader("To", to)
	mailer.SetHeader("Subject", "Verify Your Email")

	verifyURL := "http://localhost:8080/auth/verify-email?token=" + token
	body := `
    <h1>Welcome! 🎉</h1>
    <p>Thanks for signing up. Please verify your email:</p>
    <a href="` + verifyURL + `">Click here to verify</a>
    <p>This link expires in 24 hours.</p>
    `
	mailer.SetBody("text/html", body)

	// Use values from config
	dialer := gomail.NewDialer(
		"smtp.gmail.com",
		587,
		cfg.Server.EmailFrom,        // ← Gmail address from .env
		cfg.Server.EmailAppPassword, // ← App password from .env
	)

	return dialer.DialAndSend(mailer)
}
