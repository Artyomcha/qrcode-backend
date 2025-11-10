package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"qrcode-backend/services"

	stripe "github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/webhook"
)

type StripeWebhookHandler struct {
	cfg                   *config.Config
	completeFixPayment    func(ctx context.Context, id string) error
	completeNonfixPayment func(ctx context.Context, id string) error
	cancelFixPayment      func(ctx context.Context, id string) error
	cancelNonfixPayment   func(ctx context.Context, id string) error
}

func NewStripeWebhookHandler(cfg *config.Config) *StripeWebhookHandler {
	return &StripeWebhookHandler{cfg: cfg}
}

// SetHandlers sets the mutation handlers for completing/canceling payments
func (h *StripeWebhookHandler) SetHandlers(
	completeFix func(ctx context.Context, id string) error,
	completeNonfix func(ctx context.Context, id string) error,
	cancelFix func(ctx context.Context, id string) error,
	cancelNonfix func(ctx context.Context, id string) error,
) {
	h.completeFixPayment = completeFix
	h.completeNonfixPayment = completeNonfix
	h.cancelFixPayment = cancelFix
	h.cancelNonfixPayment = cancelNonfix
}

func (h *StripeWebhookHandler) Handle(w http.ResponseWriter, r *http.Request) {
	payload, err := ioutil.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading webhook body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	sig := r.Header.Get("Stripe-Signature")
	// Support newest Stripe API versions without breaking on version mismatch
	event, err := webhook.ConstructEventWithOptions(
		payload,
		sig,
		h.cfg.StripeWebhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true},
	)
	if err != nil {
		log.Printf("Error verifying webhook signature: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	switch event.Type {
	case "payment_intent.succeeded":
		var pi stripe.PaymentIntent
		if err := json.Unmarshal(event.Data.Raw, &pi); err == nil {
			log.Printf("✅ PaymentIntent %s succeeded", pi.ID)
			h.handlePaymentSuccess(ctx, pi.ID)
		} else {
			log.Printf("Error unmarshaling payment_intent.succeeded: %v", err)
		}
	case "payment_intent.payment_failed":
		var pi stripe.PaymentIntent
		if err := json.Unmarshal(event.Data.Raw, &pi); err == nil {
			log.Printf("❌ PaymentIntent %s failed", pi.ID)
			h.handlePaymentFailed(ctx, pi.ID)
		} else {
			log.Printf("Error unmarshaling payment_intent.payment_failed: %v", err)
		}
	case "account.updated":
		var acc stripe.Account
		if err := json.Unmarshal(event.Data.Raw, &acc); err == nil {
			log.Printf("🔔 Account %s updated - charges_enabled: %v, payouts_enabled: %v", acc.ID, acc.ChargesEnabled, acc.PayoutsEnabled)
			h.handleAccountUpdated(ctx, acc.ID, acc.ChargesEnabled, acc.PayoutsEnabled)
		} else {
			log.Printf("Error unmarshaling account.updated: %v", err)
		}
	default:
		log.Printf("ℹ️ Unhandled event type: %s", event.Type)
	}
	w.WriteHeader(http.StatusOK)
}

func (h *StripeWebhookHandler) handlePaymentSuccess(ctx context.Context, paymentIntentID string) {
	// Find checkout by stripe_payment_intent_id
	var checkoutID int
	var checkoutType string
	err := db.Pool.QueryRow(ctx,
		`SELECT id, type FROM checkouts WHERE stripe_payment_intent_id = $1`,
		paymentIntentID).Scan(&checkoutID, &checkoutType)
	if err != nil {
		if err == sql.ErrNoRows {
			// Try to retrieve via PI metadata (checkout_id)
			pi, getErr := services.GetPaymentIntent(ctx, paymentIntentID)
			if getErr == nil && pi != nil {
				if cid, ok := pi.Metadata["checkout_id"]; ok && cid != "" {
					var parsed int
					_, _ = fmt.Sscanf(cid, "%d", &parsed)
					if parsed > 0 {
						checkoutID = parsed
						// determine type from DB
						_ = db.Pool.QueryRow(ctx, `SELECT type FROM checkouts WHERE id = $1`, checkoutID).Scan(&checkoutType)
					}
				}
			}
			if checkoutID == 0 {
				log.Printf("⚠️ Checkout not found for PaymentIntent %s", paymentIntentID)
				return
			}
		} else {
			log.Printf("Error finding checkout: %v", err)
			return
		}
	}

	// Find payment by checkout_id
	if checkoutType == "fix" {
		var paymentID string
		err = db.Pool.QueryRow(ctx,
			`SELECT id FROM fix_payment WHERE checkout_id = $1 AND status = 'confirmed'`,
			checkoutID).Scan(&paymentID)
		if err == nil && h.completeFixPayment != nil {
			if err := h.completeFixPayment(ctx, paymentID); err != nil {
				log.Printf("Error completing fix payment: %v", err)
			} else {
				log.Printf("✅ Fix payment %s completed via webhook", paymentID)
			}
		}
	} else if checkoutType == "nonfix" {
		var paymentID string
		err = db.Pool.QueryRow(ctx,
			`SELECT id FROM nonfix_payment WHERE checkout_id = $1 AND status = 'confirmed'`,
			checkoutID).Scan(&paymentID)
		if err == nil && h.completeNonfixPayment != nil {
			if err := h.completeNonfixPayment(ctx, paymentID); err != nil {
				log.Printf("Error completing nonfix payment: %v", err)
			} else {
				log.Printf("✅ Nonfix payment %s completed via webhook", paymentID)
			}
		}
	}
}

func (h *StripeWebhookHandler) handlePaymentFailed(ctx context.Context, paymentIntentID string) {
	// Find checkout by stripe_payment_intent_id
	var checkoutID int
	var checkoutType string
	err := db.Pool.QueryRow(ctx,
		`SELECT id, type FROM checkouts WHERE stripe_payment_intent_id = $1`,
		paymentIntentID).Scan(&checkoutID, &checkoutType)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("⚠️ Checkout not found for PaymentIntent %s", paymentIntentID)
			return
		}
		log.Printf("Error finding checkout: %v", err)
		return
	}

	// Cancel payment
	if checkoutType == "fix" {
		var paymentID string
		err = db.Pool.QueryRow(ctx,
			`SELECT id FROM fix_payment WHERE checkout_id = $1 AND status IN ('pending', 'confirmed')`,
			checkoutID).Scan(&paymentID)
		if err == nil && h.cancelFixPayment != nil {
			if err := h.cancelFixPayment(ctx, paymentID); err != nil {
				log.Printf("Error canceling fix payment: %v", err)
			} else {
				log.Printf("⚠️ Fix payment %s cancelled via webhook", paymentID)
			}
		}
	} else if checkoutType == "nonfix" {
		var paymentID string
		err = db.Pool.QueryRow(ctx,
			`SELECT id FROM nonfix_payment WHERE checkout_id = $1 AND status IN ('pending', 'confirmed')`,
			checkoutID).Scan(&paymentID)
		if err == nil && h.cancelNonfixPayment != nil {
			if err := h.cancelNonfixPayment(ctx, paymentID); err != nil {
				log.Printf("Error canceling nonfix payment: %v", err)
			} else {
				log.Printf("⚠️ Nonfix payment %s cancelled via webhook", paymentID)
			}
		}
	}
}

func (h *StripeWebhookHandler) handleAccountUpdated(ctx context.Context, accountID string, chargesEnabled bool, payoutsEnabled bool) {
	verified := chargesEnabled && payoutsEnabled

	stripeSvc := services.NewStripeService(h.cfg)

	// Check if it's an employer account
	var companyName string
	err := db.Pool.QueryRow(ctx,
		`SELECT company_name FROM employers WHERE stripe_account_id = $1`,
		accountID).Scan(&companyName)
	if err == nil {
		// Update employer verification status
		if err := stripeSvc.UpdateEmployerVerificationStatus(ctx, companyName, verified, chargesEnabled, payoutsEnabled); err != nil {
			log.Printf("Error updating employer verification status: %v", err)
		} else {
			log.Printf("✅ Updated employer verification status for %s: verified=%v", companyName, verified)
		}
		return
	}

	// Check if it's an employee account
	var employeeID string
	err = db.Pool.QueryRow(ctx,
		`SELECT id FROM employees WHERE stripe_account_id = $1`,
		accountID).Scan(&employeeID)
	if err == nil {
		// Update employee verification status
		if err := stripeSvc.UpdateEmployeeVerificationStatus(ctx, employeeID, verified, chargesEnabled, payoutsEnabled); err != nil {
			log.Printf("Error updating employee verification status: %v", err)
		} else {
			log.Printf("✅ Updated employee verification status for %s: verified=%v", employeeID, verified)
		}
		return
	}

	log.Printf("⚠️ Account %s not found in employers or employees", accountID)
}
