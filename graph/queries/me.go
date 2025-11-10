package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/middleware"
	"qrcode-backend/utils"
	"strings"
)

// Me - возвращает текущего работодателя по JWT токену
func (r *QueryResolver) Me(ctx context.Context) (*model.Employer, error) {
	// Получаем токен из контекста (устанавливается middleware)
	authHeader := ctx.Value(middleware.AuthorizationKey)
	if authHeader == nil {
		return nil, fmt.Errorf("unauthorized: no token provided")
	}

	tokenString, ok := authHeader.(string)
	if !ok || tokenString == "" {
		return nil, fmt.Errorf("unauthorized: invalid token format")
	}

	// Убираем "Bearer " prefix
	if len(tokenString) > 7 && strings.HasPrefix(tokenString, "Bearer ") {
		tokenString = tokenString[7:]
	}

	// Валидируем JWT и получаем claims
	claims, err := utils.ValidateJWT(tokenString)
	if err != nil {
		return nil, fmt.Errorf("unauthorized: %w", err)
	}

	// Проверяем что это employer
	if claims.UserType != "employer" {
		return nil, fmt.Errorf("unauthorized: wrong user type")
	}

	// Получаем данные работодателя из базы
	var employer model.Employer
	query := `
		SELECT id, first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account, created_at,
		       stripe_account_verified, stripe_charges_enabled, stripe_payouts_enabled
		FROM employers 
		WHERE id = $1
	`

	err = db.Pool.QueryRow(ctx, query, claims.ID).Scan(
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
		&employer.StripeAccountVerified,
		&employer.StripeChargesEnabled,
		&employer.StripePayoutsEnabled,
	)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	employer.Password = "" // Не возвращаем пароль

	return &employer, nil
}

// MeEmployee - возвращает текущего сотрудника по JWT токену
func (r *QueryResolver) MeEmployee(ctx context.Context) (*model.Employee, error) {
	// Получаем токен из контекста
	authHeader := ctx.Value(middleware.AuthorizationKey)
	if authHeader == nil {
		return nil, fmt.Errorf("unauthorized: no token provided")
	}

	tokenString, ok := authHeader.(string)
	if !ok || tokenString == "" {
		return nil, fmt.Errorf("unauthorized: invalid token format")
	}

	// Убираем "Bearer " prefix
	if len(tokenString) > 7 && strings.HasPrefix(tokenString, "Bearer ") {
		tokenString = tokenString[7:]
	}

	// Валидируем JWT и получаем claims
	claims, err := utils.ValidateJWT(tokenString)
	if err != nil {
		return nil, fmt.Errorf("unauthorized: %w", err)
	}

	// Проверяем что это employee
	if claims.UserType != "employee" {
		return nil, fmt.Errorf("unauthorized: wrong user type")
	}

	// Получаем данные сотрудника из базы
	var employee model.Employee
	query := `
		SELECT id, first_name, second_name, role, email, avatar_url, 
		       phone, company_name, password, created_at,
		       stripe_account_verified, stripe_charges_enabled, stripe_payouts_enabled
		FROM employees 
		WHERE id = $1
	`

	err = db.Pool.QueryRow(ctx, query, claims.ID).Scan(
		&employee.ID,
		&employee.FirstName,
		&employee.SecondName,
		&employee.Role,
		&employee.Email,
		&employee.AvatarUrl,
		&employee.Phone,
		&employee.CompanyName,
		&employee.Password,
		&employee.CreatedAt,
		&employee.StripeAccountVerified,
		&employee.StripeChargesEnabled,
		&employee.StripePayoutsEnabled,
	)
	if err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	employee.Password = "" // Не возвращаем пароль

	return &employee, nil
}
