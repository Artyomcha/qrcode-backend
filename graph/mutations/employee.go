package mutations

import (
	"context"
	"fmt"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/services"
	"qrcode-backend/utils"
	"strings"
)

// LoginEmployee - вход для сотрудника
func (r *MutationResolver) LoginEmployee(
	ctx context.Context,
	email string,
	password string,
) (*model.EmployeeAuthResponse, error) {
	var employee model.Employee
	var hashedPassword string

	// Получаем сотрудника по email
	query := `
		SELECT id, first_name, second_name, role, email, avatar_url, phone, 
		       company_name, password, created_at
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
		&hashedPassword,
		&employee.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	// Проверяем пароль
	if !utils.CheckPasswordHash(password, hashedPassword) {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	// Генерируем JWT токен с данными сотрудника
	tokenInfo, err := utils.GenerateAuthToken(employee.ID, "employee")
	if err != nil {
		return nil, fmt.Errorf("не удалось создать токен: %w", err)
	}

	employee.Password = "" // Не возвращаем пароль

	return &model.EmployeeAuthResponse{
		Employee: &employee,
		Token:    tokenInfo.Token,
	}, nil
}

// RegisterEmployee - регистрация нового сотрудника
func (r *MutationResolver) RegisterEmployee(ctx context.Context, firstName string, secondName string, role string, email string, avatarUrl *string, phone string, password string, companyName string) (*model.Employee, error) {
	// ===== INPUT VALIDATION =====
	if err := utils.ValidateName(firstName, "First name"); err != nil {
		return nil, err
	}
	if err := utils.ValidateName(secondName, "Last name"); err != nil {
		return nil, err
	}
	if err := utils.ValidateRole(role); err != nil {
		return nil, err
	}
	if err := utils.ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := utils.ValidatePhone(phone); err != nil {
		return nil, err
	}
	if err := utils.ValidatePassword(password); err != nil {
		return nil, err
	}
	if err := utils.ValidateCompanyName(companyName); err != nil {
		return nil, err
	}

	// Sanitize strings
	firstName = utils.SanitizeString(firstName)
	secondName = utils.SanitizeString(secondName)
	role = utils.SanitizeString(role)
	email = strings.TrimSpace(strings.ToLower(email))
	companyName = utils.SanitizeString(companyName)

	// Cross-entity uniqueness checks (email, phone)
	var exists bool
	// Check in employees
	if err := db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM employees WHERE email = $1 OR phone = $2)`, email, phone).Scan(&exists); err == nil && exists {
		return nil, fmt.Errorf("email or phone already in use")
	}
	// Check in employers
	if err := db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM employers WHERE email = $1 OR phone = $2)`, email, phone).Scan(&exists); err == nil && exists {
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

	var employee model.Employee

	query := `
		INSERT INTO employees (first_name, second_name, role, email, avatar_url, phone, company_name, password, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		RETURNING id, first_name, second_name, role, email, avatar_url, phone, company_name, password, created_at
	`

	err = db.Pool.QueryRow(
		ctx,
		query,
		firstName,
		secondName,
		role,
		email,
		finalAvatarUrl,
		phone,
		companyName,
		hashedPassword,
	).Scan(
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
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось зарегистрировать сотрудника: %w", err)
	}

	// Ensure Stripe connected account for employee (tips destination)
	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)
	displayName := firstName + " " + secondName
	if _, err := stripeSvc.EnsureEmployeeConnectedAccount(ctx, employee.ID, email, displayName); err != nil {
		// Log and continue — account can be created later
		// (без аккаунта чаевые не смогут быть переведены)
		fmt.Println("⚠️ Failed to ensure employee Stripe account:", err)
	}

	employee.Password = "" // Не возвращаем пароль

	return &employee, nil
}

// UpdateEmployee - универсальное обновление данных сотрудника
func (r *MutationResolver) UpdateEmployee(ctx context.Context, id string, firstName *string, secondName *string, role *string, email *string, avatarUrl *string, phone *string, password *string, companyName *string) (*model.Employee, error) {
	var employee model.Employee

	// Получаем текущие данные
	currentQuery := `SELECT first_name, second_name, role, email, avatar_url, phone, company_name, password FROM employees WHERE id = $1`
	err := db.Pool.QueryRow(ctx, currentQuery, id).Scan(
		&employee.FirstName,
		&employee.SecondName,
		&employee.Role,
		&employee.Email,
		&employee.AvatarUrl,
		&employee.Phone,
		&employee.CompanyName,
		&employee.Password,
	)
	if err != nil {
		return nil, fmt.Errorf("сотрудник с ID %s не найден: %w", id, err)
	}

	// Обновляем только переданные поля
	if firstName != nil {
		employee.FirstName = *firstName
	}
	if secondName != nil {
		employee.SecondName = *secondName
	}
	if role != nil {
		employee.Role = *role
	}
	if email != nil {
		employee.Email = *email
	}
	if avatarUrl != nil {
		employee.AvatarUrl = avatarUrl
	}
	if phone != nil {
		employee.Phone = *phone
	}
	if password != nil {
		// Хешируем новый пароль
		hashedPassword, err := utils.HashPassword(*password)
		if err != nil {
			return nil, fmt.Errorf("не удалось обработать пароль: %w", err)
		}
		employee.Password = hashedPassword
	}
	if companyName != nil {
		employee.CompanyName = *companyName
	}

	updateQuery := `
		UPDATE employees 
		SET first_name = $2, second_name = $3, role = $4, email = $5, avatar_url = $6, phone = $7, company_name = $8, password = $9
		WHERE id = $1
		RETURNING id, first_name, second_name, role, email, avatar_url, phone, company_name, password, created_at
	`

	err = db.Pool.QueryRow(ctx, updateQuery, id, employee.FirstName, employee.SecondName, employee.Role, employee.Email, employee.AvatarUrl, employee.Phone, employee.CompanyName, employee.Password).Scan(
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
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить сотрудника: %w", err)
	}

	employee.Password = "" // Не возвращаем пароль

	return &employee, nil
}

// DeleteEmployee - удаление сотрудника
func (r *MutationResolver) DeleteEmployee(ctx context.Context, id string) (bool, error) {
	// Проверяем существует ли сотрудник
	var exists bool
	err := db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM employees WHERE id = $1)`, id).Scan(&exists)
	if err != nil || !exists {
		return false, fmt.Errorf("сотрудник с ID %s не найден", id)
	}

	// Удаляем сотрудника
	_, err = db.Pool.Exec(ctx, `DELETE FROM employees WHERE id = $1`, id)
	if err != nil {
		return false, fmt.Errorf("не удалось удалить сотрудника: %w", err)
	}

	return true, nil
}
