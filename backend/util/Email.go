package util

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

// SendEmail sends an authentication OTP email via Gmail SMTP.
func SendEmail(to string, otp string) error {
	smtpPassword := os.Getenv("GOOGLE_SMTP_APP_PASSWORD")
	if smtpPassword == "" {
		return fmt.Errorf("GOOGLE_SMTP_APP_PASSWORD is not configured")
	}

	m := gomail.NewMessage()
	m.SetHeader("From", "code.rx.official.channel@gmail.com")
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Your OTP for NexCare authentication")
	m.SetBody("text/html", "Your OTP for NexCare Authentication is: "+otp)

	d := gomail.NewDialer("smtp.gmail.com", 587, "code.rx.official.channel@gmail.com", smtpPassword)

	if err := d.DialAndSend(m); err != nil {
		return err
	}
	return nil
}