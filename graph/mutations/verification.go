package mutations

import (
	"context"
	"fmt"
	"log"
	"os"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/middleware"
	"qrcode-backend/services"
	"qrcode-backend/utils"
)

// StartEmployerVerification создает Account Link для верификации работодателя
func (r *MutationResolver) StartEmployerVerification(ctx context.Context) (*model.VerificationLink, error) {
	// Получаем текущего работодателя из контекста
	employer, err := getCurrentEmployer(ctx)
	if err != nil {
		return nil, fmt.Errorf("unauthorized: %v", err)
	}

	// Проверяем что есть stripe_account_id
	if employer.StripeAccountID == nil || *employer.StripeAccountID == "" {
		// Создаем аккаунт если его еще нет
		cfg := config.LoadConfig()
		stripeSvc := services.NewStripeService(cfg)
		_, err = stripeSvc.EnsureConnectedAccount(ctx, employer.CompanyName, employer.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to create stripe account: %w", err)
		}
		// Перезагружаем employer чтобы получить account_id
		err = db.Pool.QueryRow(ctx,
			`SELECT stripe_account_id FROM employers WHERE id = $1`,
			employer.ID).Scan(&employer.StripeAccountID)
		if err != nil {
			return nil, fmt.Errorf("failed to get stripe account id: %w", err)
		}
	}

	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)

	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	refreshURL := fmt.Sprintf("%s/dashboard/profile?verify=refresh", frontendURL)
	returnURL := fmt.Sprintf("%s/dashboard/profile?verify=success", frontendURL)

	if employer.StripeAccountID == nil || *employer.StripeAccountID == "" {
		return nil, fmt.Errorf("stripe account id is missing")
	}
	linkURL, err := stripeSvc.CreateAccountLink(ctx, *employer.StripeAccountID, refreshURL, returnURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create verification link: %w", err)
	}

	log.Printf("🔗 Created verification link for employer %s", employer.ID)

	return &model.VerificationLink{URL: linkURL}, nil
}

// StartEmployeeVerification создает Account Link для верификации сотрудника
func (r *MutationResolver) StartEmployeeVerification(ctx context.Context) (*model.VerificationLink, error) {
	// Получаем текущего сотрудника из контекста
	authHeader := ctx.Value(middleware.AuthorizationKey)
	if authHeader == nil {
		return nil, fmt.Errorf("unauthorized: no token provided")
	}

	tokenString := authHeader.(string)
	if len(tokenString) > 7 {
		tokenString = tokenString[7:] // Remove "Bearer "
	}

	claims, err := utils.ValidateJWT(tokenString)
	if err != nil || claims.UserType != "employee" {
		return nil, fmt.Errorf("unauthorized")
	}

	var employee model.Employee
	var stripeAccountID *string
	err = db.Pool.QueryRow(ctx,
		`SELECT id, email, stripe_account_id, first_name, second_name FROM employees WHERE id = $1`,
		claims.ID).Scan(&employee.ID, &employee.Email, &stripeAccountID, &employee.FirstName, &employee.SecondName)
	if err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}
	employee.StripeAccountID = stripeAccountID

	// Создаем аккаунт если его еще нет
	if employee.StripeAccountID == nil || *employee.StripeAccountID == "" {
		cfg := config.LoadConfig()
		stripeSvc := services.NewStripeService(cfg)
		displayName := employee.FirstName + " " + employee.SecondName
		accountID, err := stripeSvc.EnsureEmployeeConnectedAccount(ctx, employee.ID, employee.Email, displayName)
		if err != nil {
			return nil, fmt.Errorf("failed to create stripe account: %w", err)
		}
		temp := accountID
		employee.StripeAccountID = &temp
	}

	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)

	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	refreshURL := fmt.Sprintf("%s/employee/profile?verify=refresh", frontendURL)
	returnURL := fmt.Sprintf("%s/employee/profile?verify=success", frontendURL)

	if employee.StripeAccountID == nil || *employee.StripeAccountID == "" {
		return nil, fmt.Errorf("stripe account id is missing")
	}
	linkURL, err := stripeSvc.CreateAccountLink(ctx, *employee.StripeAccountID, refreshURL, returnURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create verification link: %w", err)
	}

	log.Printf("🔗 Created verification link for employee %s", employee.ID)

	return &model.VerificationLink{URL: linkURL}, nil
}

// RefreshVerificationStatus обновляет статус верификации из Stripe
func (r *MutationResolver) RefreshVerificationStatus(ctx context.Context) (bool, error) {
	authHeader := ctx.Value(middleware.AuthorizationKey)
	if authHeader == nil {
		return false, fmt.Errorf("unauthorized")
	}

	tokenString := authHeader.(string)
	if len(tokenString) > 7 {
		tokenString = tokenString[7:]
	}

	claims, err := utils.ValidateJWT(tokenString)
	if err != nil {
		return false, fmt.Errorf("unauthorized")
	}

	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)

	if claims.UserType == "employer" {
		var accountID string
		err = db.Pool.QueryRow(ctx,
			`SELECT stripe_account_id FROM employers WHERE id = $1`,
			claims.ID).Scan(&accountID)
		if err != nil || accountID == "" {
			return false, fmt.Errorf("stripe account not found")
		}

		verified, charges, payouts, err := stripeSvc.CheckAccountVerificationStatus(ctx, accountID)
		if err != nil {
			return false, err
		}

		var companyName string
		db.Pool.QueryRow(ctx, `SELECT company_name FROM employers WHERE id = $1`, claims.ID).Scan(&companyName)
		err = stripeSvc.UpdateEmployerVerificationStatus(ctx, companyName, verified, charges, payouts)
		return err == nil, err
	} else if claims.UserType == "employee" {
		var accountID string
		err = db.Pool.QueryRow(ctx,
			`SELECT stripe_account_id FROM employees WHERE id = $1`,
			claims.ID).Scan(&accountID)
		if err != nil || accountID == "" {
			return false, fmt.Errorf("stripe account not found")
		}

		verified, charges, payouts, err := stripeSvc.CheckAccountVerificationStatus(ctx, accountID)
		if err != nil {
			return false, err
		}

		err = stripeSvc.UpdateEmployeeVerificationStatus(ctx, claims.ID, verified, charges, payouts)
		return err == nil, err
	}

	return false, fmt.Errorf("unknown user type")
}
