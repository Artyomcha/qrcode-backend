package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// NonfixPayments возвращает все nonfix платежи
func (r *QueryResolver) NonfixPayments(ctx context.Context) ([]*model.NonfixPayment, error) {
	query := `
		SELECT id, checkout_id, employee_id, amount, status, created_at, notes
		FROM nonfix_payment
		ORDER BY created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить nonfix платежи: %w", err)
	}
	defer rows.Close()

	var payments []*model.NonfixPayment
	for rows.Next() {
		var payment model.NonfixPayment
		err := rows.Scan(
			&payment.ID,
			&payment.CheckoutID,
			&payment.EmployeeID,
			&payment.Amount,
			&payment.Status,
			&payment.CreatedAt,
			&payment.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании платежа: %w", err)
		}
		payments = append(payments, &payment)
	}

	return payments, nil
}

// NonfixPaymentsByEmployee возвращает платежи конкретного сотрудника
func (r *QueryResolver) NonfixPaymentsByEmployee(ctx context.Context, employeeID int) ([]*model.NonfixPayment, error) {
	query := `
		SELECT id, checkout_id, employee_id, amount, status, created_at, notes
		FROM nonfix_payment
		WHERE employee_id = $1
		ORDER BY created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query, employeeID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить платежи сотрудника: %w", err)
	}
	defer rows.Close()

	var payments []*model.NonfixPayment
	for rows.Next() {
		var payment model.NonfixPayment
		err := rows.Scan(
			&payment.ID,
			&payment.CheckoutID,
			&payment.EmployeeID,
			&payment.Amount,
			&payment.Status,
			&payment.CreatedAt,
			&payment.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании платежа: %w", err)
		}
		payments = append(payments, &payment)
	}

	return payments, nil
}

// NonfixPaymentsByCheckout возвращает nonfix платежи конкретного checkout
func (r *QueryResolver) NonfixPaymentsByCheckout(ctx context.Context, checkoutID int) ([]*model.NonfixPayment, error) {
	query := `
		SELECT id, checkout_id, employee_id, amount, status, created_at, notes
		FROM nonfix_payment
		WHERE checkout_id = $1
		ORDER BY created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query, checkoutID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить nonfix платежи checkout: %w", err)
	}
	defer rows.Close()

	var payments []*model.NonfixPayment
	for rows.Next() {
		var payment model.NonfixPayment
		err := rows.Scan(
			&payment.ID,
			&payment.CheckoutID,
			&payment.EmployeeID,
			&payment.Amount,
			&payment.Status,
			&payment.CreatedAt,
			&payment.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка при сканировании платежа: %w", err)
		}
		payments = append(payments, &payment)
	}

	return payments, nil
}
