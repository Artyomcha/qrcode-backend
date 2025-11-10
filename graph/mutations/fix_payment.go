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
	"qrcode-backend/utils"
)

// CreateFixPayment создается при сканировании QR с фиксированной суммой
func (r *MutationResolver) CreateFixPayment(ctx context.Context, companyName string, amount float64) (*model.FixPayment, error) {
	// ===== INPUT VALIDATION =====
	if err := utils.ValidateCompanyName(companyName); err != nil {
		return nil, err
	}
	if err := utils.ValidateAmount(amount); err != nil {
		return nil, err
	}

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
	err = tx.QueryRow(ctx, checkoutQuery, companyName, "fix", amount, "pending").Scan(&checkoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать checkout: %w", err)
	}

	var payment model.FixPayment
	paymentQuery := `
		INSERT INTO fix_payment (checkout_id, amount, status, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, checkout_id, amount, status, created_at
	`
	err = tx.QueryRow(ctx, paymentQuery, checkoutID, amount, "pending").Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать fix платеж: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("не удалось завершить транзакцию: %w", err)
	}

	return &payment, nil
}

// ConfirmFixPayment подтверждает платёж и создает Stripe PaymentIntent
func (r *MutationResolver) ConfirmFixPayment(ctx context.Context, id string) (*model.PaymentConfirmation, error) {
	var payment model.FixPayment
	query := `SELECT id, checkout_id, amount, status, created_at FROM fix_payment WHERE id = $1`
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("платеж не найден: %w", err)
	}

	if payment.Status != "pending" {
		return nil, fmt.Errorf("платеж не в статусе pending")
	}

	// Получаем company_name из checkout
	var companyName string
	checkoutQuery := `SELECT company_name FROM checkouts WHERE id = $1`
	err = db.Pool.QueryRow(ctx, checkoutQuery, payment.CheckoutID).Scan(&companyName)
	if err != nil {
		return nil, fmt.Errorf("checkout не найден: %w", err)
	}

	// ПРОВЕРКА ПОДПИСКИ
	if err := middleware.CheckSubscription(ctx, companyName); err != nil {
		return nil, err
	}

	// ПРОВЕРКА ВЕРИФИКАЦИИ СТРИП АККАУНТА
	cfg := config.LoadConfig()
	stripeSvc := services.NewStripeService(cfg)
	isVerified, err := stripeSvc.IsEmployerAccountVerified(ctx, companyName)
	if err != nil {
		return nil, fmt.Errorf("failed to check verification status: %w", err)
	}
	if !isVerified {
		return nil, fmt.Errorf("payment account is not verified. Please complete verification in your account settings to receive payments. Go to Verification section in the menu to complete the process")
	}

	// Создаем Stripe PaymentIntent с application_fee и transfer_data

	// Гарантируем валидный connected account в Stripe (пересоздадим при необходимости)
	var employerEmail string
	db.Pool.QueryRow(ctx, `SELECT email FROM employers WHERE company_name = $1 LIMIT 1`, companyName).Scan(&employerEmail)
	if employerEmail == "" {
		return nil, fmt.Errorf("employer email not found")
	}
	stripeAccountID, err := stripeSvc.EnsureConnectedAccount(ctx, companyName, employerEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure Stripe account: %w", err)
	}

	// Создаем PaymentIntent
	amountCents := int64(payment.Amount * 100)
	description := fmt.Sprintf("Payment at %s", companyName)
	paymentIntentID, clientSecret, err := stripeSvc.CreateDestinationPayment(ctx, amountCents, "usd", stripeAccountID, description, map[string]string{
		"checkout_id": payment.CheckoutID,
		"type":        "fix",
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

	log.Printf("✅ Fix платеж %s подтвержден, PaymentIntent создан: %s", id, paymentIntentID)
	log.Printf("🔑 Client Secret: %s", clientSecret)

	// Меняем статус на confirmed
	updatedPayment, err := r.updateFixPaymentStatus(ctx, id, "confirmed")
	if err != nil {
		return nil, err
	}

	// Возвращаем PaymentConfirmation с clientSecret
	return &model.PaymentConfirmation{
		Payment:         updatedPayment,
		ClientSecret:    clientSecret,
		PaymentIntentID: paymentIntentID,
	}, nil
}

// CompleteFixPayment завершает платёж
func (r *MutationResolver) CompleteFixPayment(ctx context.Context, id string) (*model.FixPayment, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	var payment model.FixPayment
	checkQuery := `SELECT id, checkout_id, amount, status, created_at FROM fix_payment WHERE id = $1`
	err = tx.QueryRow(ctx, checkQuery, id).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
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
		UPDATE fix_payment 
		SET status = $2
		WHERE id = $1
		RETURNING id, checkout_id, amount, status, created_at
	`
	err = tx.QueryRow(ctx, updateQuery, id, "completed").Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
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

	log.Printf("✅ Fix платеж %s успешно завершен (completed)", id)

	return &payment, nil
}

// CancelFixPayment отменяет платёж (меняет статус на cancelled)
func (r *MutationResolver) CancelFixPayment(ctx context.Context, id string) (*model.FixPayment, error) {
	// Получаем текущий статус
	var currentStatus string
	err := db.Pool.QueryRow(ctx, `SELECT status FROM fix_payment WHERE id = $1`, id).Scan(&currentStatus)
	if err != nil {
		return nil, fmt.Errorf("платеж не найден: %w", err)
	}

	// Если уже cancelled - просто возвращаем (избегаем дублирования)
	if currentStatus == "cancelled" {
		log.Printf("ℹ️ Fix платеж %s уже cancelled, пропускаем", id)
		var payment model.FixPayment
		query := `SELECT id, checkout_id, amount, status, created_at FROM fix_payment WHERE id = $1`
		db.Pool.QueryRow(ctx, query, id).Scan(&payment.ID, &payment.CheckoutID, &payment.Amount, &payment.Status, &payment.CreatedAt)
		return &payment, nil
	}

	// Если completed - нельзя отменить
	if currentStatus == "completed" {
		return nil, fmt.Errorf("нельзя отменить завершенный платеж")
	}

	log.Printf("⚠️ Fix платеж %s отменен (cancelled)", id)
	return r.updateFixPaymentStatus(ctx, id, "cancelled")
}

// updateFixPaymentStatus вспомогательная функция
func (r *MutationResolver) updateFixPaymentStatus(ctx context.Context, id string, status string) (*model.FixPayment, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback(ctx)

	var payment model.FixPayment
	updateQuery := `
		UPDATE fix_payment 
		SET status = $2
		WHERE id = $1
		RETURNING id, checkout_id, amount, status, created_at
	`
	err = tx.QueryRow(ctx, updateQuery, id, status).Scan(
		&payment.ID,
		&payment.CheckoutID,
		&payment.Amount,
		&payment.Status,
		&payment.CreatedAt,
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
