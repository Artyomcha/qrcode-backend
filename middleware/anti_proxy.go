package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// AntiProxyProtection - комплексная защита от прокси и ботов
type AntiProxyProtection struct {
	secret string
}

// NewAntiProxyProtection создает новую защиту
func NewAntiProxyProtection() *AntiProxyProtection {
	secret := os.Getenv("APP_SECRET")
	if secret == "" {
		secret = "default-secret-change-in-production"
	}
	return &AntiProxyProtection{secret: secret}
}

// ValidateUserAgent проверяет User-Agent на признаки ботов
func (a *AntiProxyProtection) ValidateUserAgent(userAgent string) bool {
	if userAgent == "" {
		return false // Нет User-Agent = бот
	}

	// Список известных ботов и инструментов
	botSignatures := []string{
		"curl", "wget", "python", "go-http-client", "java",
		"postman", "insomnia", "httpie", "scrapy", "bot",
		"crawler", "spider", "axios", "node-fetch",
	}

	userAgentLower := strings.ToLower(userAgent)
	for _, botSig := range botSignatures {
		if strings.Contains(userAgentLower, botSig) {
			return false
		}
	}

	// Проверяем что есть признаки настоящего браузера
	browserSignatures := []string{
		"mozilla", "chrome", "safari", "firefox", "edge", "opera",
	}

	hasBrowserSignature := false
	for _, browserSig := range browserSignatures {
		if strings.Contains(userAgentLower, browserSig) {
			hasBrowserSignature = true
			break
		}
	}

	return hasBrowserSignature
}

// ValidateRequestSignature проверяет криптографическую подпись запроса
func (a *AntiProxyProtection) ValidateRequestSignature(signature, timestamp, nonce string) bool {
	if signature == "" || timestamp == "" || nonce == "" {
		return false
	}

	// Проверяем timestamp (не старше 5 минут)
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}

	now := time.Now().Unix()
	if now-ts > 300 { // 5 минут
		log.Printf("⏰ Request signature expired: %d seconds old", now-ts)
		return false
	}

	if ts > now+60 { // Не из будущего (с запасом 1 минута)
		log.Printf("⏰ Request signature from future")
		return false
	}

	// Вычисляем ожидаемую подпись
	message := fmt.Sprintf("%s:%s:%s", timestamp, nonce, a.secret)
	mac := hmac.New(sha256.New, []byte(a.secret))
	mac.Write([]byte(message))
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	// Сравниваем с полученной подписью
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// Middleware для защиты от прокси
func (a *AntiProxyProtection) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пропускаем GET запросы
		if r.Method == http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		// Пропускаем OPTIONS
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Пропускаем webhooks
		if strings.HasPrefix(r.URL.Path, "/api/webhook/") {
			next.ServeHTTP(w, r)
			return
		}

		// Пропускаем /api/pay (платежные страницы)
		if strings.HasPrefix(r.URL.Path, "/api/pay/") {
			next.ServeHTTP(w, r)
			return
		}

		// Проверяем User-Agent
		userAgent := r.Header.Get("User-Agent")
		if !a.ValidateUserAgent(userAgent) {
			log.Printf("🤖 Blocked bot/proxy: UA=%s, Path=%s, IP=%s",
				userAgent, r.URL.Path, getClientIP(r))
			http.Error(w, "Forbidden: Invalid client", http.StatusForbidden)
			return
		}

		// Проверяем подпись запроса
		signature := r.Header.Get("X-Request-Signature")
		timestamp := r.Header.Get("X-Request-Timestamp")
		nonce := r.Header.Get("X-Request-Nonce")

		if !a.ValidateRequestSignature(signature, timestamp, nonce) {
			log.Printf("🔐 Blocked request with invalid signature: Path=%s, IP=%s",
				r.URL.Path, getClientIP(r))
			http.Error(w, "Forbidden: Invalid request signature", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// BrowserFingerprintValidator проверяет fingerprint браузера
func BrowserFingerprintValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пропускаем GET
		if r.Method == http.MethodGet || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Пропускаем webhooks
		if strings.HasPrefix(r.URL.Path, "/api/webhook/") || strings.HasPrefix(r.URL.Path, "/api/pay/") {
			next.ServeHTTP(w, r)
			return
		}

		// Проверяем наличие fingerprint
		fingerprint := r.Header.Get("X-Browser-Fingerprint")
		if fingerprint == "" || len(fingerprint) < 32 {
			log.Printf("🔍 Blocked request without browser fingerprint: Path=%s", r.URL.Path)
			http.Error(w, "Forbidden: Browser verification failed", http.StatusForbidden)
			return
		}

		// Проверяем типичные браузерные заголовки
		acceptHeader := r.Header.Get("Accept")
		acceptLanguage := r.Header.Get("Accept-Language")
		acceptEncoding := r.Header.Get("Accept-Encoding")

		if acceptHeader == "" || acceptLanguage == "" || acceptEncoding == "" {
			log.Printf("🔍 Missing browser headers: Path=%s", r.URL.Path)
			http.Error(w, "Forbidden: Invalid browser", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
