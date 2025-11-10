package mutations

import (
	"context"
	"fmt"
	"log"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/services"
	"qrcode-backend/utils"
)

// RequestLoginCode - Шаг 1: запрос кода для входа (проверка пароля + отправка кода на email)
func (r *MutationResolver) RequestLoginCode(
	ctx context.Context,
	email string,
	password string,
	userType string,
) (*model.CodeSentResponse, error) {
	// Валидируем userType
	if userType != "employer" && userType != "employee" {
		return &model.CodeSentResponse{
			Success:     false,
			Message:     "Неверный тип пользователя. Используйте 'employer' или 'employee'",
			CanResendIn: 0,
		}, nil
	}

	var firstName string
	var hashedPassword string

	// Проверяем пользователя в зависимости от типа
	if userType == "employer" {
		query := `SELECT first_name, password FROM employers WHERE email = $1`
		err := db.Pool.QueryRow(ctx, query, email).Scan(&firstName, &hashedPassword)
		if err != nil {
			return &model.CodeSentResponse{
				Success:     false,
				Message:     "Неверный email или пароль",
				CanResendIn: 0,
			}, nil
		}
	} else {
		query := `SELECT first_name, password FROM employees WHERE email = $1`
		err := db.Pool.QueryRow(ctx, query, email).Scan(&firstName, &hashedPassword)
		if err != nil {
			return &model.CodeSentResponse{
				Success:     false,
				Message:     "Неверный email или пароль",
				CanResendIn: 0,
			}, nil
		}
	}

	// Проверяем пароль
	if !utils.CheckPasswordHash(password, hashedPassword) {
		return &model.CodeSentResponse{
			Success:     false,
			Message:     "Неверный email или пароль",
			CanResendIn: 0,
		}, nil
	}

	// Пароль верный - генерируем OTP код
	otpService := services.GetOTPService()
	code, err := otpService.GenerateOTP(email, firstName, userType)
	if err != nil {
		// Если ошибка rate limiting, возвращаем информацию
		remaining := otpService.GetRemainingTime(email)
		return &model.CodeSentResponse{
			Success:     false,
			Message:     fmt.Sprintf("Код уже был отправлен. Повторная отправка возможна через %d сек", remaining),
			CanResendIn: remaining,
		}, nil
	}

	// Отправляем код на email
	emailService := services.NewEmailService()
	err = emailService.SendVerificationCode(email, code, firstName)
	if err != nil {
		log.Printf("⚠️ Failed to send email to %s: %v", email, err)
		// Даже если email не отправился, для безопасности скажем что отправили
		return &model.CodeSentResponse{
			Success:     true,
			Message:     "Код отправлен на ваш email",
			CanResendIn: 60,
		}, nil
	}

	log.Printf("✅ Verification code sent to %s (%s)", email, userType)

	return &model.CodeSentResponse{
		Success:     true,
		Message:     "Код отправлен на ваш email. Проверьте почту и введите 6-значный код",
		CanResendIn: 60,
	}, nil
}

// VerifyLoginCode - Шаг 2: проверка кода и выдача токена
func (r *MutationResolver) VerifyLoginCode(
	ctx context.Context,
	email string,
	code string,
	userType string,
) (*model.AuthResponse, error) {
	// Валидируем userType
	if userType != "employer" && userType != "employee" {
		return nil, fmt.Errorf("неверный тип пользователя")
	}

	// Проверяем код
	otpService := services.GetOTPService()
	err := otpService.VerifyOTP(email, code, userType)
	if err != nil {
		return nil, err
	}

	// Код верный - получаем пользователя и выдаем токен
	if userType == "employer" {
		var employer model.Employer
		query := `
			SELECT id, first_name, second_name, email, avatar_url, phone, 
			       company_name, bank_account, created_at
			FROM employers 
			WHERE email = $1
		`
		err := db.Pool.QueryRow(ctx, query, email).Scan(
			&employer.ID,
			&employer.FirstName,
			&employer.SecondName,
			&employer.Email,
			&employer.AvatarUrl,
			&employer.Phone,
			&employer.CompanyName,
			&employer.BankAccount,
			&employer.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("пользователь не найден")
		}

		// Генерируем токен
		tokenInfo, err := utils.GenerateAuthToken(employer.ID, "employer")
		if err != nil {
			return nil, fmt.Errorf("не удалось создать токен: %w", err)
		}

		log.Printf("✅ Employer %s logged in successfully", email)

		return &model.AuthResponse{
			Employer: &employer,
			Token:    tokenInfo.Token,
		}, nil
	} else {
		var employee model.Employee
		query := `
			SELECT id, first_name, second_name, role, email, avatar_url, phone, 
			       company_name, created_at
			FROM employees 
			WHERE email = $1
		`
		err := db.Pool.QueryRow(ctx, query, email).Scan(
			&employee.ID,
			&employee.FirstName,
			&employee.SecondName,
			&employee.Role,
			&employee.Email,
			&employee.AvatarUrl,
			&employee.Phone,
			&employee.CompanyName,
			&employee.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("пользователь не найден")
		}

		// Генерируем токен
		tokenInfo, err := utils.GenerateAuthToken(employee.ID, "employee")
		if err != nil {
			return nil, fmt.Errorf("не удалось создать токен: %w", err)
		}

		log.Printf("✅ Employee %s logged in successfully", email)

		// Для AuthResponse создаем employer из employee данных
		employer := &model.Employer{
			ID:          employee.ID,
			FirstName:   employee.FirstName,
			SecondName:  employee.SecondName,
			Email:       employee.Email,
			AvatarUrl:   employee.AvatarUrl,
			Phone:       employee.Phone,
			CompanyName: employee.CompanyName,
			CreatedAt:   employee.CreatedAt,
		}

		return &model.AuthResponse{
			Employer: employer,
			Token:    tokenInfo.Token,
		}, nil
	}
}
