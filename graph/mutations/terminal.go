package mutations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/middleware"
	"qrcode-backend/utils"
	"strings"
)

// CreateTerminal - Создание нового терминала
func (r *MutationResolver) CreateTerminal(ctx context.Context, terminalID string, name string, location *string) (*model.Terminal, error) {
	// Получаем текущего работодателя из контекста
	employer, err := getCurrentEmployer(ctx)
	if err != nil {
		return nil, fmt.Errorf("unauthorized: %v", err)
	}

	// Генерируем секретный ключ
	secretKeyBytes := make([]byte, 32)
	_, err = rand.Read(secretKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to generate secret key: %v", err)
	}
	secretKey := hex.EncodeToString(secretKeyBytes)

	// Хешируем секретный ключ для хранения в БД
	secretKeyHash, err := utils.HashPassword(secretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to hash secret key: %v", err)
	}

	// Создаем терминал в БД
	query := `
		INSERT INTO terminals (terminal_id, company_name, name, location, secret_key_hash, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 'active', NOW(), NOW())
		RETURNING id, terminal_id, company_name, name, location, status, created_at, updated_at, request_count
	`

	var terminal model.Terminal
	err = db.Pool.QueryRow(ctx, query, terminalID, employer.CompanyName, name, location, secretKeyHash).Scan(
		&terminal.ID,
		&terminal.TerminalID,
		&terminal.CompanyName,
		&terminal.Name,
		&terminal.Location,
		&terminal.Status,
		&terminal.CreatedAt,
		&terminal.UpdatedAt,
		&terminal.RequestCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create terminal: %v", err)
	}

	// Устанавливаем секретный ключ только при создании
	terminal.SecretKey = secretKey

	return &terminal, nil
}

// UpdateTerminal - Обновление терминала
func (r *MutationResolver) UpdateTerminal(ctx context.Context, id string, name *string, location *string, status *string) (*model.Terminal, error) {
	// Получаем текущего работодателя из контекста
	employer, err := getCurrentEmployer(ctx)
	if err != nil {
		return nil, fmt.Errorf("unauthorized: %v", err)
	}

	// Строим динамический запрос
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *name)
		argIndex++
	}
	if location != nil {
		setParts = append(setParts, fmt.Sprintf("location = $%d", argIndex))
		args = append(args, *location)
		argIndex++
	}
	if status != nil {
		setParts = append(setParts, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *status)
		argIndex++
	}

	if len(setParts) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	// Добавляем updated_at
	setParts = append(setParts, "updated_at = NOW()")
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE terminals 
		SET %s 
		WHERE id = $%d AND company_name = $%d
		RETURNING id, terminal_id, company_name, name, location, status, created_at, updated_at, last_seen, request_count
	`, fmt.Sprintf("%s", setParts), argIndex, argIndex+1)

	// Добавляем company_name в аргументы
	args = append(args, employer.CompanyName)

	var terminal model.Terminal
	err = db.Pool.QueryRow(ctx, query, args...).Scan(
		&terminal.ID,
		&terminal.TerminalID,
		&terminal.CompanyName,
		&terminal.Name,
		&terminal.Location,
		&terminal.Status,
		&terminal.CreatedAt,
		&terminal.UpdatedAt,
		&terminal.LastSeen,
		&terminal.RequestCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update terminal: %v", err)
	}

	return &terminal, nil
}

// DeleteTerminal - Удаление терминала
func (r *MutationResolver) DeleteTerminal(ctx context.Context, id string) (bool, error) {
	// Получаем текущего работодателя из контекста
	employer, err := getCurrentEmployer(ctx)
	if err != nil {
		return false, fmt.Errorf("unauthorized: %v", err)
	}

	query := "DELETE FROM terminals WHERE id = $1 AND company_name = $2"
	result, err := db.Pool.Exec(ctx, query, id, employer.CompanyName)
	if err != nil {
		return false, fmt.Errorf("failed to delete terminal: %v", err)
	}

	rowsAffected := result.RowsAffected()
	return rowsAffected > 0, nil
}

// RegenerateTerminalSecret - Регенерация секретного ключа терминала
func (r *MutationResolver) RegenerateTerminalSecret(ctx context.Context, id string) (*model.Terminal, error) {
	// Генерируем новый секретный ключ
	secretKeyBytes := make([]byte, 32)
	_, err := rand.Read(secretKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to generate secret key: %v", err)
	}
	secretKey := hex.EncodeToString(secretKeyBytes)

	// Хешируем секретный ключ для хранения в БД
	secretKeyHash, err := utils.HashPassword(secretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to hash secret key: %v", err)
	}

	// Обновляем секретный ключ в БД
	query := `
		UPDATE terminals 
		SET secret_key_hash = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, terminal_id, company_name, name, location, status, created_at, updated_at, last_seen, request_count
	`

	var terminal model.Terminal
	err = db.Pool.QueryRow(ctx, query, secretKeyHash, id).Scan(
		&terminal.ID,
		&terminal.TerminalID,
		&terminal.CompanyName,
		&terminal.Name,
		&terminal.Location,
		&terminal.Status,
		&terminal.CreatedAt,
		&terminal.UpdatedAt,
		&terminal.LastSeen,
		&terminal.RequestCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to regenerate terminal secret: %v", err)
	}

	// Устанавливаем НЕхешированный ключ для возврата пользователю
	terminal.SecretKey = secretKey

	log.Printf("🔑 Generated new secret key for terminal %s: %s", id, secretKey)
	log.Printf("📊 Terminal data: %+v", terminal)
	log.Printf("🔍 Returning terminal with SecretKey: %s", terminal.SecretKey)

	return &terminal, nil
}

// getCurrentEmployer - Получение текущего работодателя из контекста
func getCurrentEmployer(ctx context.Context) (*model.Employer, error) {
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
	var stripeAccountID *string
	query := `
		SELECT id, first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account, created_at, stripe_account_id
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
		&stripeAccountID,
	)

	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	employer.StripeAccountID = stripeAccountID

	employer.Password = "" // Не возвращаем пароль

	return &employer, nil
}
