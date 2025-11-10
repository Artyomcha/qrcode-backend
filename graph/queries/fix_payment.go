package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// FixPayments возвращает все fix платежи
func (r *QueryResolver) FixPayments(ctx context.Context) ([]*model.FixPayment, error) {
	query := `
		SELECT id, checkout_id, amount, status, created_at
		FROM fix_payment
		ORDER BY created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить fix платежи: %w", err)
	}
	defer rows.Close()

	var payments []*model.FixPayment
	for rows.Next() {
		var payment model.FixPayment
		err := rows.Scan(
			&payment.ID,
			&payment.CheckoutID,
			&payment.Amount,
			&payment.Status,
			&payment.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании платежа: %w", err)
		}
		payments = append(payments, &payment)
	}

	return payments, nil
}

// FixPaymentsByCheckout возвращает fix платежи конкретного checkout
func (r *QueryResolver) FixPaymentsByCheckout(ctx context.Context, checkoutID int) ([]*model.FixPayment, error) {
	query := `
		SELECT id, checkout_id, amount, status, created_at
		FROM fix_payment
		WHERE checkout_id = $1
		ORDER BY created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query, checkoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить fix платежи checkout: %w", err)
	}
	defer rows.Close()

	var payments []*model.FixPayment
	for rows.Next() {
		var payment model.FixPayment
		err := rows.Scan(
			&payment.ID,
			&payment.CheckoutID,
			&payment.Amount,
			&payment.Status,
			&payment.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании платежа: %w", err)
		}
		payments = append(payments, &payment)
	}

	return payments, nil
}
