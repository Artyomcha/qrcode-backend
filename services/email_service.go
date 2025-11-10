package services

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"os"
)

type EmailService struct{}

func NewEmailService() *EmailService {
	return &EmailService{}
}

// SendVerificationCode отправляет красиво оформленный email с кодом верификации
func (s *EmailService) SendVerificationCode(to, code, firstName string) error {
	subject := "Ваш код для входа - MiAmigo"

	htmlBody := s.generateVerificationHTML(code, firstName)

	return s.sendEmail(to, subject, htmlBody)
}

// generateVerificationHTML создает красивый HTML для email
func (s *EmailService) generateVerificationHTML(code, firstName string) string {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            margin: 0;
            padding: 20px;
        }
        .container {
            max-width: 600px;
            margin: 0 auto;
            background: white;
            border-radius: 16px;
            overflow: hidden;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 40px 20px;
            text-align: center;
        }
        .header h1 {
            color: white;
            margin: 0;
            font-size: 32px;
            font-weight: 700;
        }
        .content {
            padding: 40px 30px;
            text-align: center;
        }
        .greeting {
            font-size: 20px;
            color: #333;
            margin-bottom: 20px;
        }
        .message {
            font-size: 16px;
            color: #666;
            margin-bottom: 30px;
            line-height: 1.6;
        }
        .code-container {
            background: #f7f9fc;
            border-radius: 12px;
            padding: 30px;
            margin: 30px 0;
            border: 2px dashed #667eea;
        }
        .code {
            font-size: 48px;
            font-weight: 700;
            color: #667eea;
            letter-spacing: 8px;
            font-family: 'Courier New', monospace;
        }
        .expiry {
            font-size: 14px;
            color: #999;
            margin-top: 20px;
        }
        .footer {
            background: #f7f9fc;
            padding: 30px;
            text-align: center;
            color: #999;
            font-size: 14px;
            border-top: 1px solid #eee;
        }
        .footer a {
            color: #667eea;
            text-decoration: none;
        }
        .icon {
            width: 60px;
            height: 60px;
            background: white;
            border-radius: 50%;
            margin: 0 auto 20px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 30px;
            line-height: 1;
            text-align: center;
        }

        .icon p {
            margin-top: 10px;
            margin-left: 15px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="icon">
            <p>🔐</p>
            </div>
            <h1>MiAmigo</h1>
        </div>
        <div class="content">
            <div class="greeting">Привет{{if .FirstName}}, {{.FirstName}}{{end}}! 👋</div>
            <div class="message">
                Вы запросили вход в систему. Используйте код ниже для подтверждения:
            </div>
            <div class="code-container">
                <div class="code">{{.Code}}</div>
                <div class="expiry">⏱ Код действителен 5 минут</div>
            </div>
            <div class="message">
                Если вы не запрашивали этот код, просто проигнорируйте это письмо.
            </div>
        </div>
        <div class="footer">
            <p>© 2025 MiAmigo. Все права защищены.</p>
            <p>Есть вопросы? <a href="mailto:support@miamigo.com">Напишите нам</a></p>
        </div>
    </div>
</body>
</html>
`

	t := template.Must(template.New("email").Parse(tmpl))
	var buf bytes.Buffer

	data := map[string]string{
		"Code":      code,
		"FirstName": firstName,
	}

	t.Execute(&buf, data)
	return buf.String()
}

// sendEmail отправляет email через SMTP
func (s *EmailService) sendEmail(to, subject, htmlBody string) error {
	// Получаем настройки из env
	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "smtp.gmail.com"
	}

	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" {
		smtpPort = "587"
	}

	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASSWORD")
	fromEmail := os.Getenv("FROM_EMAIL")
	if fromEmail == "" {
		fromEmail = smtpUser
	}

	fromName := os.Getenv("FROM_NAME")
	if fromName == "" {
		fromName = "MiAmigo"
	}

	if smtpHost == "" || smtpUser == "" || smtpPass == "" {
		return fmt.Errorf("SMTP configuration is missing. Please set SMTP_USER and SMTP_PASSWORD env variables")
	}

	// Формируем письмо
	from := fmt.Sprintf("%s <%s>", fromName, fromEmail)

	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + htmlBody

	// Подключаемся к SMTP серверу
	auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)

	err := smtp.SendMail(addr, auth, fromEmail, []string{to}, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
