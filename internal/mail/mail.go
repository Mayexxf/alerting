package mail

import (
	"crypto/tls"
	"github.com/go-gomail/gomail"
)

type Mail struct {
	SmtpHost string
	SmtpPort int
	SmtpUser string
	SmtpPass string
}

func SendMail(smtp *Mail, emailTo string, body string) error {
	d := gomail.NewDialer(smtp.SmtpHost, smtp.SmtpPort, smtp.SmtpUser, smtp.SmtpPass)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	m := gomail.NewMessage()
	m.SetHeader("From", smtp.SmtpUser)
	m.SetHeader("To", emailTo)
	m.SetHeader("Subject", "Недостаточно средств для продления сервиса")
	m.SetBody("text/plain", body)

	return d.DialAndSend(m)
}
