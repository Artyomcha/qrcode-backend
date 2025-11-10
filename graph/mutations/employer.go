package mutations

import (
	"context"
	"fmt"
	"log"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/services"
	"qrcode-backend/utils"
)

// LoginEmployer - вход для работодателя
func (r *MutationResolver) LoginEmployer(
	ctx context.Context,
	email string,
	password string,
) (*model.AuthResponse, error) {
	var employer model.Employer
	var hashedPassword string

	// Получаем работодателя по email
	query := `
		SELECT id, first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account, created_at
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
		&hashedPassword,
		&employer.BankAccount,
		&employer.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	// Проверяем пароль
	if !utils.CheckPasswordHash(password, hashedPassword) {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	// Генерируем токен
	tokenInfo, err := utils.GenerateAuthToken(employer.ID, "employer")
	if err != nil {
		return nil, fmt.Errorf("не удалось создать токен: %w", err)
	}

	employer.Password = "" // Не возвращаем пароль

	return &model.AuthResponse{
		Employer: &employer,
		Token:    tokenInfo.Token,
	}, nil
}

// RegisterEmployer - регистрация работодателя
func (r *MutationResolver) RegisterEmployer(
	ctx context.Context,
	firstName string,
	secondName string,
	email string,
	avatarUrl *string,
	phone string,
	password string,
	companyName string,
	bankAccount *string,
) (*model.AuthResponse, error) {
	// Cross-entity uniqueness checks (email, phone)
	var exists bool
	// Check in employers
	err := db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM employers WHERE email = $1 OR phone = $2)`, email, phone).Scan(&exists)
	if err == nil && exists {
		return nil, fmt.Errorf("email or phone already in use")
	}
	// Check in employees
	err = db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM employees WHERE email = $1 OR phone = $2)`, email, phone).Scan(&exists)
	if err == nil && exists {
		return nil, fmt.Errorf("email or phone already in use")
	}
	// Хешируем пароль
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("не удалось обработать пароль: %w", err)
	}

	// Устанавливаем дефолтный avatarUrl если не передан
	var finalAvatarUrl string
	if avatarUrl == nil || *avatarUrl == "" {
		finalAvatarUrl = "https://api.dicebear.com/7.x/initials/svg?seed=" + firstName + "%20" + secondName
	} else {
		finalAvatarUrl = *avatarUrl
	}

	var employer model.Employer

	query := `
		INSERT INTO employers (
			first_name, second_name, email, avatar_url, phone, 
			company_name, password, bank_account, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, first_name, second_name, email, avatar_url, phone, 
		          company_name, password, bank_account, created_at
	`

	err = db.Pool.QueryRow(
		ctx,
		query,
		firstName,
		secondName,
		email,
		finalAvatarUrl,
		phone,
		companyName,
		hashedPassword,
		bankAccount,
	).Scan(
		&employer.ID,
		&employer.FirstName,
		&employer.SecondName,
		&employer.Email,
		&employer.AvatarUrl,
		&employer.Phone,
		&employer.CompanyName,
		&employer.Password,
		&employer.BankAccount,
		&employer.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось зарегистрировать работодателя: %w", err)
	}

	// Создаем Stripe Connect Custom account для автоматических выплат
	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)
	stripeAccountID, err := stripeSvc.EnsureConnectedAccount(ctx, companyName, email)
	if err != nil {
		log.Printf("⚠️ Failed to create Stripe account for %s: %v", companyName, err)
		// Continue registration even if Stripe account creation fails
		// The account can be created later
	} else {
		// Update employer with stripe_account_id
		_, err = db.Pool.Exec(ctx,
			`UPDATE employers SET stripe_account_id = $1 WHERE id = $2`,
			stripeAccountID, employer.ID)
		if err != nil {
			log.Printf("⚠️ Failed to save stripe_account_id: %v", err)
		} else {
			log.Printf("✅ Stripe account %s linked to employer %s", stripeAccountID, employer.ID)
		}
	}

	// Генерируем токен
	tokenInfo, err := utils.GenerateAuthToken(employer.ID, "employer")
	if err != nil {
		return nil, fmt.Errorf("не удалось создать токен: %w", err)
	}

	employer.Password = "" // Не возвращаем пароль

	return &model.AuthResponse{
		Employer: &employer,
		Token:    tokenInfo.Token,
	}, nil
}

// UpdateEmployer - обновление данных работодателя
func (r *MutationResolver) UpdateEmployer(
	ctx context.Context,
	id string,
	firstName *string,
	secondName *string,
	email *string,
	avatarUrl *string,
	phone *string,
	password *string,
	companyName *string,
	bankAccount *string,
) (*model.Employer, error) {
	var employer model.Employer

	// Получаем текущие данные
	currentQuery := `
		SELECT first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account
		FROM employers 
		WHERE id = $1
	`
	err := db.Pool.QueryRow(ctx, currentQuery, id).Scan(
		&employer.FirstName,
		&employer.SecondName,
		&employer.Email,
		&employer.AvatarUrl,
		&employer.Phone,
		&employer.CompanyName,
		&employer.Password,
		&employer.BankAccount,
	)
	if err != nil {
		return nil, fmt.Errorf("работодатель с ID %s не найден: %w", id, err)
	}

	// Обновляем только переданные поля
	if firstName != nil {
		employer.FirstName = *firstName
	}
	if secondName != nil {
		employer.SecondName = *secondName
	}
	if email != nil {
		employer.Email = *email
	}
	if avatarUrl != nil {
		employer.AvatarUrl = avatarUrl
	}
	if phone != nil {
		employer.Phone = *phone
	}
	if password != nil {
		employer.Password = *password
	}
	if companyName != nil {
		employer.CompanyName = *companyName
	}
	if bankAccount != nil {
		employer.BankAccount = bankAccount
	}

	updateQuery := `
		UPDATE employers 
		SET first_name = $2, second_name = $3, email = $4, avatar_url = $5, 
		    phone = $6, company_name = $7, password = $8, bank_account = $9
		WHERE id = $1
		RETURNING id, first_name, second_name, email, avatar_url, phone, 
		          company_name, password, bank_account, created_at
	`

	err = db.Pool.QueryRow(
		ctx,
		updateQuery,
		id,
		employer.FirstName,
		employer.SecondName,
		employer.Email,
		employer.AvatarUrl,
		employer.Phone,
		employer.CompanyName,
		employer.Password,
		employer.BankAccount,
	).Scan(
		&employer.ID,
		&employer.FirstName,
		&employer.SecondName,
		&employer.Email,
		&employer.AvatarUrl,
		&employer.Phone,
		&employer.CompanyName,
		&employer.Password,
		&employer.BankAccount,
		&employer.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить работодателя: %w", err)
	}

	return &employer, nil
}
