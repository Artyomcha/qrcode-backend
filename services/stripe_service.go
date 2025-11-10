package services

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"strings"

	stripe "github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/account"
	"github.com/stripe/stripe-go/v78/accountlink"
	"github.com/stripe/stripe-go/v78/paymentintent"
)

type StripeService struct {
	cfg *config.Config
}

// GetPaymentIntent helper
func GetPaymentIntent(ctx context.Context, id string) (*stripe.PaymentIntent, error) {
	pi, err := paymentintent.Get(id, nil)
	if err != nil {
		return nil, err
	}
	return pi, nil
}

func NewStripeService(cfg *config.Config) *StripeService {
	stripe.Key = cfg.StripeSecretKey
	return &StripeService{cfg: cfg}
}

// EnsureConnectedAccount creates or retrieves a connected account for a company.
// Returns the connected account ID that will receive transfers.
func (s *StripeService) EnsureConnectedAccount(ctx context.Context, companyName string, email string) (string, error) {
	// First, check if account already exists in DB
	var existingAccountID string
	query := `SELECT stripe_account_id FROM employers WHERE company_name = $1 AND stripe_account_id IS NOT NULL LIMIT 1`
	err := db.Pool.QueryRow(ctx, query, companyName).Scan(&existingAccountID)

	if err == nil && existingAccountID != "" {
		// Verify account still exists in Stripe
		_, getErr := account.GetByID(existingAccountID, nil)
		if getErr == nil {
			log.Printf("♻️ Using existing Stripe account %s for %s", existingAccountID, companyName)
			return existingAccountID, nil
		}
		// Account doesn't exist in Stripe - need to recreate
		log.Printf("⚠️ Account %s not found in Stripe, recreating...", existingAccountID)
	}

	// If not found or error (except sql.ErrNoRows), create new account
	if err != nil && err != sql.ErrNoRows {
		log.Printf("⚠️ Error checking existing account: %v, creating new one", err)
	}

	// Create new connected account
	params := &stripe.AccountParams{
		Type:  stripe.String(string(stripe.AccountTypeCustom)),
		Email: stripe.String(email),
		BusinessProfile: &stripe.AccountBusinessProfileParams{
			Name: stripe.String(companyName),
		},
		Capabilities: &stripe.AccountCapabilitiesParams{
			CardPayments: &stripe.AccountCapabilitiesCardPaymentsParams{Requested: stripe.Bool(true)},
			Transfers:    &stripe.AccountCapabilitiesTransfersParams{Requested: stripe.Bool(true)},
		},
		Country: stripe.String(s.cfg.StripeDefaultCountry),
	}
	acc, err := account.New(params)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "Connect") || strings.Contains(errMsg, "signed up for Connect") {
			return "", fmt.Errorf("stripe Connect is not enabled. Go to Stripe Dashboard → Settings → Connect and activate it to accept payments")
		}
		return "", fmt.Errorf("failed to create connected account: %w", err)
	}

	log.Printf("✅ Created new Stripe connected account %s for %s", acc.ID, companyName)

	// Save to database (not verified yet - requires Account Link)
	_, err = db.Pool.Exec(ctx,
		`UPDATE employers SET stripe_account_id = $1, stripe_account_verified = FALSE WHERE company_name = $2`,
		acc.ID, companyName)
	if err != nil {
		log.Printf("⚠️ Failed to save stripe_account_id to DB: %v", err)
		// Continue anyway - account is created
	}

	log.Printf("📝 Employer account created but NOT verified - verification required via Account Link")
	return acc.ID, nil
}

// EnsureEmployeeConnectedAccount creates or retrieves a connected account for an employee (individual)
func (s *StripeService) EnsureEmployeeConnectedAccount(ctx context.Context, employeeID string, email string, displayName string) (string, error) {
	// Check existing
	var existingAccountID string
	err := db.Pool.QueryRow(ctx, `SELECT stripe_account_id FROM employees WHERE id = $1 AND stripe_account_id IS NOT NULL`, employeeID).Scan(&existingAccountID)
	if err == nil && existingAccountID != "" {
		// Verify account still exists in Stripe
		_, getErr := account.GetByID(existingAccountID, nil)
		if getErr == nil {
			log.Printf("♻️ Using existing Stripe account %s for employee %s", existingAccountID, employeeID)
			return existingAccountID, nil
		}
		// Account doesn't exist in Stripe - need to recreate
		log.Printf("⚠️ Employee account %s not found in Stripe, recreating...", existingAccountID)
	}

	if err != nil && err != sql.ErrNoRows {
		log.Printf("⚠️ Error checking employee account: %v", err)
	}

	// Create new connected account (individual)
	params := &stripe.AccountParams{
		Type:  stripe.String(string(stripe.AccountTypeCustom)),
		Email: stripe.String(email),
		BusinessProfile: &stripe.AccountBusinessProfileParams{
			Name: stripe.String(displayName),
		},
		Capabilities: &stripe.AccountCapabilitiesParams{
			CardPayments: &stripe.AccountCapabilitiesCardPaymentsParams{Requested: stripe.Bool(true)},
			Transfers:    &stripe.AccountCapabilitiesTransfersParams{Requested: stripe.Bool(true)},
		},
		Country: stripe.String(s.cfg.StripeDefaultCountry),
	}
	acc, err := account.New(params)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "Connect") || strings.Contains(errMsg, "signed up for Connect") {
			return "", fmt.Errorf("stripe Connect is not enabled. Go to Stripe Dashboard → Settings → Connect and activate it to accept payments")
		}
		return "", fmt.Errorf("failed to create employee connected account: %w", err)
	}

	_, err = db.Pool.Exec(ctx, `UPDATE employees SET stripe_account_id = $1, stripe_account_verified = FALSE WHERE id = $2`, acc.ID, employeeID)
	if err != nil {
		log.Printf("⚠️ Failed to save employee stripe_account_id: %v", err)
	}
	log.Printf("📝 Employee account created but NOT verified - verification required via Account Link")
	return acc.ID, nil
}

// GetEmployeeConnectedAccountID retrieves Stripe account ID for an employee
func (s *StripeService) GetEmployeeConnectedAccountID(ctx context.Context, employeeID string) (string, error) {
	var accountID string
	err := db.Pool.QueryRow(ctx, `SELECT stripe_account_id FROM employees WHERE id = $1 AND stripe_account_id IS NOT NULL`, employeeID).Scan(&accountID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("stripe account not found for employee %s", employeeID)
		}
		return "", fmt.Errorf("failed to get employee stripe account: %w", err)
	}
	return accountID, nil
}

// CreateDestinationPayment creates a PaymentIntent destined for a connected account,
// with platform application fee in basis points of the amount.
// Returns PaymentIntent ID, ClientSecret for frontend, and error.
func (s *StripeService) CreateDestinationPayment(ctx context.Context, amountCents int64, currency string, destinationAccount string, description string, metadata map[string]string) (string, string, error) {
	if amountCents <= 0 {
		return "", "", fmt.Errorf("amount must be > 0")
	}
	if destinationAccount == "" {
		return "", "", fmt.Errorf("destination account is required")
	}

	// Calculate platform fee (commission)
	fee := amountCents * int64(s.cfg.PlatformFeeBps) / 10000

	log.Printf("💳 Creating PaymentIntent: amount=%d cents, fee=%d cents (%.2f%%), destination=%s",
		amountCents, fee, float64(s.cfg.PlatformFeeBps)/100, destinationAccount)

	params := &stripe.PaymentIntentParams{
		Amount:               stripe.Int64(amountCents),
		Currency:             stripe.String(currency),
		ApplicationFeeAmount: stripe.Int64(fee),
		TransferData: &stripe.PaymentIntentTransferDataParams{
			Destination: stripe.String(destinationAccount),
		},
		// Ensure settlement happens in the connected account's country (ES) when platform is US
		OnBehalfOf: stripe.String(destinationAccount),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}

	if description != "" {
		params.Description = stripe.String(description)
	}

	if len(metadata) > 0 {
		params.Metadata = metadata
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return "", "", fmt.Errorf("failed to create payment intent: %w", err)
	}

	log.Printf("✅ PaymentIntent created: %s, client_secret=%s", pi.ID, pi.ClientSecret)
	return pi.ID, pi.ClientSecret, nil
}

// GetConnectedAccountID retrieves Stripe account ID for a company from database
func (s *StripeService) GetConnectedAccountID(ctx context.Context, companyName string) (string, error) {
	var accountID string
	err := db.Pool.QueryRow(ctx,
		`SELECT stripe_account_id FROM employers WHERE company_name = $1 AND stripe_account_id IS NOT NULL`,
		companyName).Scan(&accountID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("stripe account not found for company %s", companyName)
		}
		return "", fmt.Errorf("failed to get stripe account: %w", err)
	}
	return accountID, nil
}

// CreateAccountLink creates a Stripe Account Link for onboarding/verification
// Returns URL where user should be redirected to complete verification
func (s *StripeService) CreateAccountLink(ctx context.Context, accountID string, refreshURL string, returnURL string) (string, error) {
	params := &stripe.AccountLinkParams{
		Account:    stripe.String(accountID),
		RefreshURL: stripe.String(refreshURL),
		ReturnURL:  stripe.String(returnURL),
		Type:       stripe.String("account_onboarding"),
	}

	link, err := accountlink.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create account link: %w", err)
	}

	log.Printf("🔗 Created Account Link for %s: %s", accountID, link.URL)
	return link.URL, nil
}

// CheckAccountVerificationStatus checks if Stripe account is verified and can accept payments
func (s *StripeService) CheckAccountVerificationStatus(ctx context.Context, accountID string) (verified bool, chargesEnabled bool, payoutsEnabled bool, err error) {
	acc, err := account.GetByID(accountID, nil)
	if err != nil {
		return false, false, false, fmt.Errorf("failed to get account status: %w", err)
	}

	chargesEnabled = acc.ChargesEnabled
	payoutsEnabled = acc.PayoutsEnabled
	// Account is verified if both charges and payouts are enabled
	verified = chargesEnabled && payoutsEnabled

	return verified, chargesEnabled, payoutsEnabled, nil
}

// IsAccountVerified checks if account is verified in database
func (s *StripeService) IsEmployerAccountVerified(ctx context.Context, companyName string) (bool, error) {
	var verified bool
	err := db.Pool.QueryRow(ctx,
		`SELECT stripe_account_verified FROM employers WHERE company_name = $1`,
		companyName).Scan(&verified)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("employer not found")
		}
		return false, fmt.Errorf("failed to check verification status: %w", err)
	}
	return verified, nil
}

// IsEmployeeAccountVerified checks if employee account is verified in database
func (s *StripeService) IsEmployeeAccountVerified(ctx context.Context, employeeID string) (bool, error) {
	var verified bool
	err := db.Pool.QueryRow(ctx,
		`SELECT stripe_account_verified FROM employees WHERE id = $1`,
		employeeID).Scan(&verified)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("employee not found")
		}
		return false, fmt.Errorf("failed to check verification status: %w", err)
	}
	return verified, nil
}

// UpdateAccountVerificationStatus updates verification status in database
func (s *StripeService) UpdateEmployerVerificationStatus(ctx context.Context, companyName string, verified bool, chargesEnabled bool, payoutsEnabled bool) error {
	_, err := db.Pool.Exec(ctx,
		`UPDATE employers SET stripe_account_verified = $1, stripe_charges_enabled = $2, stripe_payouts_enabled = $3 
		 WHERE company_name = $4`,
		verified, chargesEnabled, payoutsEnabled, companyName)
	if err != nil {
		return fmt.Errorf("failed to update verification status: %w", err)
	}
	return nil
}

// UpdateEmployeeVerificationStatus updates employee verification status
func (s *StripeService) UpdateEmployeeVerificationStatus(ctx context.Context, employeeID string, verified bool, chargesEnabled bool, payoutsEnabled bool) error {
	_, err := db.Pool.Exec(ctx,
		`UPDATE employees SET stripe_account_verified = $1, stripe_charges_enabled = $2, stripe_payouts_enabled = $3 
		 WHERE id = $4`,
		verified, chargesEnabled, payoutsEnabled, employeeID)
	if err != nil {
		return fmt.Errorf("failed to update employee verification status: %w", err)
	}
	return nil
}
