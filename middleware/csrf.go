package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
	"time"
)

// CSRFProtection структура для CSRF защиты
type CSRFProtection struct {
	tokens map[string]time.Time
	mu     sync.RWMutex
}

// NewCSRFProtection создает новый CSRF protection
func NewCSRFProtection() *CSRFProtection {
	csrf := &CSRFProtection{
		tokens: make(map[string]time.Time),
	}

	// Очистка старых токенов каждые 10 минут
	go csrf.cleanupRoutine()

	return csrf
}

// GenerateToken генерирует новый CSRF токен
func (c *CSRFProtection) GenerateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	token := base64.URLEncoding.EncodeToString(bytes)

	c.mu.Lock()
	c.tokens[token] = time.Now().Add(1 * time.Hour) // Токен действителен 1 час
	c.mu.Unlock()

	return token, nil
}

// ValidateToken проверяет валидность CSRF токена
func (c *CSRFProtection) ValidateToken(token string) bool {
	if token == "" {
		return false
	}

	c.mu.RLock()
	expiry, exists := c.tokens[token]
	c.mu.RUnlock()

	if !exists {
		return false
	}

	if time.Now().After(expiry) {
		// Токен истек, удаляем
		c.mu.Lock()
		delete(c.tokens, token)
		c.mu.Unlock()
		return false
	}

	return true
}

// InvalidateToken удаляет использованный токен
func (c *CSRFProtection) InvalidateToken(token string) {
	c.mu.Lock()
	delete(c.tokens, token)
	c.mu.Unlock()
}

// cleanupRoutine очищает истекшие токены
func (c *CSRFProtection) cleanupRoutine() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for token, expiry := range c.tokens {
			if now.After(expiry) {
				delete(c.tokens, token)
			}
		}
		c.mu.Unlock()
	}
}

// Middleware HTTP middleware для CSRF защиты
func (c *CSRFProtection) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// GET запросы не требуют CSRF токена
		if r.Method == http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		// Для OPTIONS (preflight) разрешаем
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Для webhooks пропускаем CSRF (они имеют свою подпись)
		if len(r.URL.Path) >= 13 && r.URL.Path[:13] == "/api/webhook/" {
			next.ServeHTTP(w, r)
			return
		}

		// Для платежных страниц (/api/stripe/pay/) тоже пропускаем (они редиректят на Stripe)
		if len(r.URL.Path) >= 9 && r.URL.Path[:9] == "/api/pay/" {
			next.ServeHTTP(w, r)
			return
		}

		// Проверяем CSRF токен в заголовке
		// ДВОЙНАЯ ЗАЩИТА: JWT (аутентификация) + CSRF (защита от атак)
		// Теперь даже GraphQL Playground требует CSRF!
		token := r.Header.Get("X-CSRF-Token")
		if !c.ValidateToken(token) {
			http.Error(w, "Invalid CSRF token. Please refresh the page.", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// GetTokenHandler возвращает CSRF токен клиенту
func (c *CSRFProtection) GetTokenHandler(w http.ResponseWriter, r *http.Request) {
	token, err := c.GenerateToken()
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"csrfToken":"` + token + `"}`))
}
