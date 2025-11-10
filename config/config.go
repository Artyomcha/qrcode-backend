package config

import (
	"fmt"
	"log"
	"os"
)

type Config struct {
	DBUrl                 string
	Port                  string
	StripeSecretKey       string
	StripePublishableKey  string
	StripeWebhookSecret   string
	PlatformFeeBps        int // basis points, e.g. 200 = 2%
	StripeDefaultCountry  string
	StripeDefaultCurrency string
}

func LoadConfig() *Config {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("DATABASE_URL не задан")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey == "" {
		log.Fatal("STRIPE_SECRET_KEY не задан")
	}

	stripePublishableKey := os.Getenv("STRIPE_PUBLISHABLE_KEY")
	if stripePublishableKey == "" {
		log.Fatal("STRIPE_PUBLISHABLE_KEY не задан")
	}

	stripeWebhook := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if stripeWebhook == "" {
		log.Fatal("STRIPE_WEBHOOK_SECRET не задан")
	}

	// Platform fee in basis points, default 2% (200 bps)
	platformFeeBps := 200
	if v := os.Getenv("PLATFORM_FEE_BPS"); v != "" {
		// best-effort parse
		var parsed int
		_, err := fmt.Sscanf(v, "%d", &parsed)
		if err == nil {
			platformFeeBps = parsed
		}
	}

	defaultCountry := os.Getenv("STRIPE_DEFAULT_COUNTRY")
	if defaultCountry == "" {
		defaultCountry = "ES"
	}
	defaultCurrency := os.Getenv("STRIPE_DEFAULT_CURRENCY")
	if defaultCurrency == "" {
		defaultCurrency = "eur"
	}

	return &Config{
		DBUrl:                 dbUrl,
		Port:                  port,
		StripeSecretKey:       stripeKey,
		StripePublishableKey:  stripePublishableKey,
		StripeWebhookSecret:   stripeWebhook,
		PlatformFeeBps:        platformFeeBps,
		StripeDefaultCountry:  defaultCountry,
		StripeDefaultCurrency: defaultCurrency,
	}
}
