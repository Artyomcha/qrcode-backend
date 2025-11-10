package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// Checkouts is the resolver for the checkouts field.
func (r *QueryResolver) Checkouts(ctx context.Context) ([]*model.Checkout, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id, company_name, type, amount, status, created_at, stripe_payment_intent_id FROM checkouts ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить checkouts: %w", err)
	}
	defer rows.Close()

	var checkouts []*model.Checkout
	for rows.Next() {
		var c model.Checkout
		err := rows.Scan(&c.ID, &c.CompanyName, &c.Type, &c.Amount, &c.Status, &c.CreatedAt, &c.StripePaymentIntentID)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования checkouts: %w", err)
		}
		checkouts = append(checkouts, &c)
	}

	return checkouts, nil
}

// CheckoutsByCompany is the resolver for the checkoutsByCompany field.
func (r *QueryResolver) CheckoutsByCompany(ctx context.Context, companyName string) ([]*model.Checkout, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id, company_name, type, amount, status, created_at, stripe_payment_intent_id FROM checkouts WHERE company_name = $1 ORDER BY id`, companyName)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить checkouts для компании %s: %w", companyName, err)
	}
	defer rows.Close()

	var checkouts []*model.Checkout
	for rows.Next() {
		var c model.Checkout
		err := rows.Scan(&c.ID, &c.CompanyName, &c.Type, &c.Amount, &c.Status, &c.CreatedAt, &c.StripePaymentIntentID)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования checkout: %w", err)
		}
		checkouts = append(checkouts, &c)
	}

	return checkouts, nil
}
