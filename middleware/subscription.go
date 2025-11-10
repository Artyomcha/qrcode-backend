package middleware

import (
	"context"
)

// CheckSubscription now disabled: monetization moved to per-transaction commission via Stripe
func CheckSubscription(ctx context.Context, companyName string) error {
	return nil
}
