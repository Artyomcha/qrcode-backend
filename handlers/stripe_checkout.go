package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"qrcode-backend/config"
	"qrcode-backend/db"
	"qrcode-backend/services"
	"strconv"
	"strings"
)

// HandleStripeCheckout - renders a simple Stripe Elements page for a checkout
func HandleStripeCheckout(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/stripe/pay/")
		checkoutID, err := strconv.Atoi(path)
		if err != nil {
			http.Error(w, "Invalid checkout id", http.StatusBadRequest)
			return
		}

		ctx := context.Background()
		var companyName string
		var amount float64
		var existingPaymentIntentID *string
		err = db.Pool.QueryRow(ctx,
			`SELECT company_name, amount, stripe_payment_intent_id FROM checkouts WHERE id=$1`,
			checkoutID).Scan(&companyName, &amount, &existingPaymentIntentID)
		if err != nil {
			http.Error(w, "Checkout not found", http.StatusNotFound)
			return
		}

		stripeSvc := services.NewStripeService(cfg)
		var clientSecret string

		// Check if clientSecret was provided in query params (from frontend confirmation)
		clientSecretParam := r.URL.Query().Get("client_secret")
		if clientSecretParam != "" {
			clientSecret = clientSecretParam
		} else if existingPaymentIntentID != nil && *existingPaymentIntentID != "" {
			// If PaymentIntent exists but no clientSecret provided, try to retrieve it
			// For now, return error - clientSecret should come from frontend
			http.Error(w, "PaymentIntent exists but client_secret not provided. Please use the client secret from the confirmation.", http.StatusBadRequest)
			return
		}

		// If no clientSecret provided and no PaymentIntent, create one
		// This shouldn't normally happen - PaymentIntent should be created in ConfirmPayment
		if clientSecret == "" {
			var employerEmail string
			db.Pool.QueryRow(ctx, `SELECT email FROM employers WHERE company_name = $1 LIMIT 1`, companyName).Scan(&employerEmail)
			if employerEmail == "" {
				employerEmail = "noreply@example.com"
			}

			acctID, err := stripeSvc.EnsureConnectedAccount(ctx, companyName, employerEmail)
			if err != nil {
				http.Error(w, "Failed to prepare payout account", http.StatusInternalServerError)
				return
			}

			amountCents := int64(amount * 100)
			_, clientSecret, err = stripeSvc.CreateDestinationPayment(ctx, amountCents, cfg.StripeDefaultCurrency, acctID, fmt.Sprintf("Payment at %s", companyName), nil)
			if err != nil {
				http.Error(w, "Failed to create payment intent", http.StatusInternalServerError)
				return
			}
		}

		frontendURL := os.Getenv("FRONTEND_URL")
		if frontendURL == "" {
			frontendURL = "http://localhost:3000"
		}

		html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8" />
  <title>Stripe Payment</title>
  <script src="https://js.stripe.com/v3/"></script>
  <style>body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;padding:24px;max-width:600px;margin:auto}</style>
  </head>
<body>
  <h2>Pay $%0.2f to %s</h2>
  <form id="payment-form">
    <div id="payment-element"></div>
    <button id="submit" style="margin-top:12px;background:#000;color:#fff;border:none;border-radius:10px;padding:14px 16px;cursor:pointer;font-size:16px;font-weight:600">Pay</button>
    <div id="message" style="margin-top:12px;color:#666"></div>
  </form>
  <script>
    const stripe = Stripe('%s');
    const clientSecret = '%s';
    const returnUrl = '%s/success';
    const options = {clientSecret: clientSecret};
    const elements = stripe.elements(options);
    const paymentElement = elements.create('payment');
    paymentElement.mount('#payment-element');
    const form = document.getElementById('payment-form');
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      const btn = document.getElementById('submit');
      const msg = document.getElementById('message');
      btn.disabled = true;
      msg.textContent = 'Processing payment...';
      const {error, paymentIntent} = await stripe.confirmPayment({
        elements,
        confirmParams: {return_url: returnUrl},
        redirect: 'if_required'
      });
      if (error) {
        msg.textContent = error.message;
        btn.disabled = false;
      } else if (paymentIntent && paymentIntent.status === 'succeeded') {
        window.location.href = returnUrl + '?payment_intent=' + paymentIntent.id + '&redirect_status=succeeded';
      } else if (paymentIntent && paymentIntent.status === 'requires_action') {
        msg.textContent = 'Please complete additional verification...';
      } else if (paymentIntent) {
        msg.textContent = 'Payment is being processed. Please wait...';
        let attempts = 0;
        const maxAttempts = 20;
        const checkInterval = setInterval(async () => {
          attempts++;
          try {
            const latestPI = await stripe.retrievePaymentIntent(clientSecret);
            if (latestPI.paymentIntent.status === 'succeeded') {
              clearInterval(checkInterval);
              window.location.href = returnUrl + '?payment_intent=' + latestPI.paymentIntent.id + '&redirect_status=succeeded';
            } else if (latestPI.paymentIntent.status === 'requires_action') {
              clearInterval(checkInterval);
              msg.textContent = 'Please complete additional verification...';
              btn.disabled = false;
            } else if (latestPI.paymentIntent.status === 'canceled' || latestPI.paymentIntent.status === 'payment_failed') {
              clearInterval(checkInterval);
              msg.textContent = 'Payment failed. Please try again.';
              btn.disabled = false;
            }
          } catch (err) {
            console.error('Error checking payment status:', err);
          }
          if (attempts >= maxAttempts) {
            clearInterval(checkInterval);
            msg.textContent = 'Payment is still processing. You can safely close this page.';
            btn.disabled = false;
          }
        }, 2000);
      }
    });
  </script>
</body>
</html>`, amount, companyName, cfg.StripePublishableKey, clientSecret, frontendURL)

		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}
