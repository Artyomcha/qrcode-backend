package mutations

import (
	"context"
	"fmt"
	"log"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"qrcode-backend/middleware"
	"qrcode-backend/services"
)

// CreateNonfixPayment создается при сканировании QR БЕЗ amount
func (r *MutationResolver) CreateNonfixPayment(ctx context.Context, employeeID string, companyName string) (*model.NonfixPayment, error) {
	// ПРОВЕРКА ПОДПИСКИ
	if err := middleware.CheckSubscription(ctx, companyName); err != nil {
		return nil, err
	}

	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	var checkoutID int
	checkoutQuery := `
		INSERT INTO checkouts (company_name, type, amount, status, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id
	`
	err = tx.QueryRow(ctx, checkoutQuery, companyName, "nonfix", nil, "pending").Scan(&checkoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать checkout: %w", err)
	}

	var payment model.NonfixPayment
	paymentQuery := `
		INSERT INTO nonfix_payment (checkout_id, employee_id, amount, status, created_at, notes)
		VALUES ($1, $2, $3, $4, NOW(), $5)
		RETURNING id, checkout_id, employee_id, amount, status, created_at, notes
	`
	err = tx.QueryRow(ctx, paymentQuery, checkoutID, employeeID, nil, "pending", nil).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать nonfix платеж: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("не удалось завершить транзакцию: %w", err)
	}

	return &payment, nil
}

// UpdateNonfixPayment обновляет amount и notes
func (r *MutationResolver) UpdateNonfixPayment(ctx context.Context, id string, amount float64, notes *string) (*model.NonfixPayment, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	var payment model.NonfixPayment
	currentQuery := `SELECT id, checkout_id, employee_id, amount, status, created_at, notes FROM nonfix_payment WHERE id = $1`
	err = tx.QueryRow(ctx, currentQuery, id).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("платеж с ID %s не найден: %w", id, err)
	}

	payment.Amount = &amount
	if notes != nil {
		payment.Notes = notes
	}

	updateQuery := `
		UPDATE nonfix_payment 
		SET amount = $2, notes = $3
		WHERE id = $1
		RETURNING id, checkout_id, employee_id, amount, status, created_at, notes
	`
	err = tx.QueryRow(ctx, updateQuery, id, payment.Amount, payment.Notes).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить платеж: %w", err)
	}

	checkoutUpdateQuery := `UPDATE checkouts SET amount = $1 WHERE id = $2`
	_, err = tx.Exec(ctx, checkoutUpdateQuery, payment.Amount, payment.CheckoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить checkout: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("не удалось завершить транзакцию: %w", err)
	}

	return &payment, nil
}

// ConfirmNonfixPayment подтверждает платёж и создает Stripe PaymentIntent
func (r *MutationResolver) ConfirmNonfixPayment(ctx context.Context, id string) (*model.NonfixPaymentConfirmation, error) {
	var payment model.NonfixPayment
	query := `SELECT id, checkout_id, employee_id, amount, status, created_at, notes FROM nonfix_payment WHERE id = $1`
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("платеж не найден: %w", err)
	}

	if payment.Status != "pending" {
		return nil, fmt.Errorf("платеж не в статусе pending")
	}

	if payment.Amount == nil || *payment.Amount <= 0 {
		return nil, fmt.Errorf("сумма должна быть установлена")
	}

	// Получаем данные сотрудника
	var employeeName, companyName string
	employeeQuery := `SELECT first_name || ' ' || second_name, company_name FROM employees WHERE id = $1`
	err = db.Pool.QueryRow(ctx, employeeQuery, payment.EmployeeID).Scan(&employeeName, &companyName)
	if err != nil {
		return nil, fmt.Errorf("сотрудник не найден: %w", err)
	}

	// ПРОВЕРКА ПОДПИСКИ
	if err := middleware.CheckSubscription(ctx, companyName); err != nil {
		return nil, err
	}

	// ПРОВЕРКА ВЕРИФИКАЦИИ СТРИП АККАУНТА СОТРУДНИКА
	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)
	isVerified, err := stripeSvc.IsEmployeeAccountVerified(ctx, payment.EmployeeID)
	if err != nil {
		return nil, fmt.Errorf("failed to check employee verification status: %w", err)
	}
	if !isVerified {
		return nil, fmt.Errorf("payment account is not verified. The employee must complete verification to receive tips. Go to Verification section in the menu to complete the process")
	}

	// Создаем Stripe PaymentIntent с application_fee и transfer_data

	// Гарантируем валидный connected account для сотрудника
	var employeeEmail string
	db.Pool.QueryRow(ctx, `SELECT email FROM employees WHERE id = $1`, payment.EmployeeID).Scan(&employeeEmail)
	if employeeEmail == "" {
		return nil, fmt.Errorf("employee email not found")
	}
	stripeAccountID, err := stripeSvc.EnsureEmployeeConnectedAccount(ctx, payment.EmployeeID, employeeEmail, employeeName)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure employee Stripe account: %w", err)
	}

	// Создаем PaymentIntent
	amountCents := int64(*payment.Amount * 100)
	description := fmt.Sprintf("Payment at %s for %s", companyName, employeeName)
	paymentIntentID, clientSecret, err := stripeSvc.CreateDestinationPayment(ctx, amountCents, "usd", stripeAccountID, description, map[string]string{
		"checkout_id": payment.CheckoutID,
		"type":        "nonfix",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	// Сохраняем PaymentIntent ID в checkout
	_, err = db.Pool.Exec(ctx,
		`UPDATE checkouts SET stripe_payment_intent_id = $1 WHERE id = $2`,
		paymentIntentID, payment.CheckoutID)
	if err != nil {
		log.Printf("⚠️ Failed to save stripe_payment_intent_id: %v", err)
	}

	log.Printf("✅ Nonfix платеж %s подтвержден, PaymentIntent создан: %s", id, paymentIntentID)
	log.Printf("🔑 Client Secret: %s", clientSecret)

	// Меняем статус на confirmed
	updatedPayment, err := r.updateNonfixPaymentStatus(ctx, id, "confirmed")
	if err != nil {
		return nil, err
	}

	// Возвращаем NonfixPaymentConfirmation с clientSecret
	return &model.NonfixPaymentConfirmation{
		Payment:         updatedPayment,
		ClientSecret:    clientSecret,
		PaymentIntentID: paymentIntentID,
	}, nil
}

// CompleteNonfixPayment завершает платёж
func (r *MutationResolver) CompleteNonfixPayment(ctx context.Context, id string) (*model.NonfixPayment, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	var payment model.NonfixPayment
	checkQuery := `SELECT id, checkout_id, employee_id, amount, status, created_at, notes FROM nonfix_payment WHERE id = $1`
	err = tx.QueryRow(ctx, checkQuery, id).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("платеж с ID %s не найден: %w", id, err)
	}

	if payment.Status != "confirmed" {
		// Если уже completed - возвращаем как успех (избегаем дублирования webhook)
		if payment.Status == "completed" {
			log.Printf("ℹ️ Платеж %s уже completed, пропускаем", id)
			return &payment, nil
		}
		// Если cancelled или pending - ошибка
		log.Printf("⚠️ Попытка завершить платеж %s в статусе %s", id, payment.Status)
		return nil, fmt.Errorf("платеж не в статусе confirmed, текущий статус: %s", payment.Status)
	}

	updateQuery := `
		UPDATE nonfix_payment 
		SET status = $2
		WHERE id = $1
		RETURNING id, checkout_id, employee_id, amount, status, created_at, notes
	`
	err = tx.QueryRow(ctx, updateQuery, id, "completed").Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить статус платежа: %w", err)
	}

	_, err = tx.Exec(ctx, `UPDATE checkouts SET status = $1 WHERE id = $2`, "completed", payment.CheckoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить статус checkout: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("не удалось завершить транзакцию: %w", err)
	}

	log.Printf("✅ Nonfix платеж %s успешно завершен (completed)", id)

	return &payment, nil
}

// CancelNonfixPayment отменяет платёж (меняет статус на cancelled)
func (r *MutationResolver) CancelNonfixPayment(ctx context.Context, id string) (*model.NonfixPayment, error) {
	// Получаем текущий статус
	var currentStatus string
	err := db.Pool.QueryRow(ctx, `SELECT status FROM nonfix_payment WHERE id = $1`, id).Scan(&currentStatus)
	if err != nil {
		return nil, fmt.Errorf("платеж не найден: %w", err)
	}

	// Если уже cancelled - просто возвращаем (избегаем дублирования)
	if currentStatus == "cancelled" {
		log.Printf("ℹ️ Nonfix платеж %s уже cancelled, пропускаем", id)
		var payment model.NonfixPayment
		query := `SELECT id, checkout_id, employee_id, amount, status, created_at, notes FROM nonfix_payment WHERE id = $1`
		db.Pool.QueryRow(ctx, query, id).Scan(&payment.ID, &payment.CheckoutID, &payment.EmployeeID, &payment.Amount, &payment.Status, &payment.CreatedAt, &payment.Notes)
		return &payment, nil
	}

	// Если completed - нельзя отменить
	if currentStatus == "completed" {
		return nil, fmt.Errorf("нельзя отменить завершенный платеж")
	}

	log.Printf("⚠️ Nonfix платеж %s отменен (cancelled)", id)
	return r.updateNonfixPaymentStatus(ctx, id, "cancelled")
}

// updateNonfixPaymentStatus вспомогательная функция
func (r *MutationResolver) updateNonfixPaymentStatus(ctx context.Context, id string, status string) (*model.NonfixPayment, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	var payment model.NonfixPayment
	updateQuery := `
		UPDATE nonfix_payment 
		SET status = $2
		WHERE id = $1
		RETURNING id, checkout_id, employee_id, amount, status, created_at, notes
	`
	err = tx.QueryRow(ctx, updateQuery, id, status).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.EmployeeID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
		&payment.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить статус платежа: %w", err)
	}

	_, err = tx.Exec(ctx, `UPDATE checkouts SET status = $1 WHERE id = $2`, status, payment.CheckoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось обновить статус checkout: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("не удалось завершить транзакцию: %w", err)
	}

	return &payment, nil
}
