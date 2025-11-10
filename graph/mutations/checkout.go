package mutations

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// CreateCheckout is the resolver for the createCheckout field.
func (r *MutationResolver) CreateCheckout(ctx context.Context, companyName string, typeArg string, amount *float64) (*model.Checkout, error) {
	var checkout model.Checkout

	query := `
		INSERT INTO checkouts (company_name, type, amount, status, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, company_name, type, amount, status, created_at, stripe_payment_intent_id
	`

	err := db.Pool.QueryRow(ctx, query, companyName, typeArg, amount, "created").
		Scan(&checkout.ID, &checkout.CompanyName, &checkout.Type, &checkout.Amount, &checkout.Status, &checkout.CreatedAt, &checkout.StripePaymentIntentID)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать checkout: %w", err)
	}

	return &checkout, nil
}
