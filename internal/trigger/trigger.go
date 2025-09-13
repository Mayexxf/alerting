package trigger

import (
	"bytes"
	"fmt"
	"log"
	"sanador-alert/internal/config"
	"sanador-alert/internal/mail"
	services2 "sanador-alert/internal/services"
	"strconv"
)

func OnTrigger(config *config.Config) error {

	emailTo := config.Email.EmailTo // куда шлём
	m := mail.Mail{
		SmtpHost: config.Email.SMTPHost,
		SmtpPort: config.Email.SMTPPort,
		SmtpUser: config.Email.SMTPUser,
		SmtpPass: config.Email.SMTPPass,
	}

	svcs := []services2.Service{
		&services2.ProxyMarket{
			URL:    config.Service.ProxyMarketURL,
			APIKey: config.Service.ProxyMarketAPIKey,
		},
		&services2.SmsRu{
			URL:    config.Service.SMSRuURL,
			APIKey: config.Service.SMSRuAPIKey,
		},
	}

	var report bytes.Buffer
	for _, svc := range svcs {
		data, err := svc.Fetch()
		if data.Status == 0 {
			continue
		}
		if err != nil {
			report.WriteString(
				fmt.Sprintf("%s: ошибка получения: %v\n", svc.Name(), err),
			)
		} else {
			report.WriteString(
				fmt.Sprintf("%s: %s\n", data.ServiceName, data.Balance),
			)
		}

	}

	fmt.Println(report.String())

	if len(report.String()) > 0 {
		return mail.SendMail(&m, emailTo, report.String())
	}

	return nil
}

func mustAtoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return i
}
