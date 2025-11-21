package service

import (
	"fmt"
	"log"
	"net/smtp"
	"trust-score-backend/internal/config"
)

type EmailService struct {
	config *config.Config
}

func NewEmailService(cfg *config.Config) *EmailService {
	return &EmailService{
		config: cfg,
	}
}

// SendPasswordResetEmail отправляет email с ссылкой для сброса пароля
func (s *EmailService) SendPasswordResetEmail(toEmail, resetToken string) error {
	log.Printf("📧 Attempting to send password reset email to: %s", toEmail)
	log.Printf("📧 SMTP Config - Host: %s, Port: %s, Username: %s", 
		s.config.SMTPHost, s.config.SMTPPort, s.config.SMTPUsername)
	// Формируем ссылку для сброса
	resetLink := fmt.Sprintf("%s/reset-password?token=%s", s.config.FrontendURL, resetToken)

	// Тема письма
	subject := "Восстановление пароля Trust Score"

	// HTML содержимое письма
	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #8B5CF6 0%%, #7C3AED 100%%); color: white; padding: 30px; text-align: center; border-radius: 10px 10px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 10px 10px; }
        .button { display: inline-block; padding: 15px 30px; background: linear-gradient(135deg, #8B5CF6 0%%, #7C3AED 100%%); color: white; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; color: #666; font-size: 12px; }
        .warning { background: #fff3cd; border-left: 4px solid #ffc107; padding: 10px; margin: 20px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🛡️ Trust Score</h1>
            <p>Восстановление пароля</p>
        </div>
        <div class="content">
            <h2>Здравствуйте!</h2>
            <p>Вы запросили восстановление пароля для вашего аккаунта Trust Score.</p>
            <p>Нажмите на кнопку ниже, чтобы создать новый пароль:</p>
            <center>
                <a href="%s" class="button">Сбросить пароль</a>
            </center>
            <p>Или скопируйте эту ссылку в браузер:</p>
            <p style="word-break: break-all; background: #fff; padding: 10px; border: 1px solid #ddd; border-radius: 5px;">%s</p>
            <div class="warning">
                <strong>⚠️ Важно:</strong> Ссылка действительна в течение 1 часа.
            </div>
            <p>Если вы не запрашивали восстановление пароля, просто проигнорируйте это письмо. Ваш пароль останется без изменений.</p>
        </div>
        <div class="footer">
            <p>С уважением,<br>Команда Trust Score</p>
            <p>Это автоматическое письмо, пожалуйста, не отвечайте на него.</p>
        </div>
    </div>
</body>
</html>
	`, resetLink, resetLink)

	// Формируем сообщение
	message := fmt.Sprintf("From: %s\r\n", s.config.EmailFrom)
	message += fmt.Sprintf("To: %s\r\n", toEmail)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "MIME-Version: 1.0\r\n"
	message += "Content-Type: text/html; charset=UTF-8\r\n"
	message += "\r\n"
	message += htmlBody

	// Настройка аутентификации
	auth := smtp.PlainAuth(
		"",
		s.config.SMTPUsername,
		s.config.SMTPPassword,
		s.config.SMTPHost,
	)

	// Отправка email
	addr := fmt.Sprintf("%s:%s", s.config.SMTPHost, s.config.SMTPPort)
	log.Printf("📧 Sending email via: %s", addr)
	
	err := smtp.SendMail(
		addr,
		auth,
		s.config.EmailFrom,
		[]string{toEmail},
		[]byte(message),
	)

	if err != nil {
		log.Printf("❌ Failed to send email: %v", err)
		return err
	}

	log.Printf("✅ Email sent successfully to: %s", toEmail)
	return nil
}
