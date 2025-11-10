package middleware

import (
	"log"
	"net/http"
	"os"
	"strings"
)

// OriginValidator проверяет Origin и Referer на серверной стороне
// В отличие от CORS, это работает даже против прокси
func OriginValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Разрешенные домены
		allowedOrigins := []string{
			"http://localhost:3000",
			"http://localhost:8080", // для Playground
		}

		// В продакшене добавить свой домен из env
		prodOrigin := os.Getenv("ALLOWED_ORIGIN")
		if prodOrigin != "" {
			allowedOrigins = append(allowedOrigins, prodOrigin)
		}

		// Пропускаем GET запросы (публичное API для чтения)
		if r.Method == http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		// Пропускаем webhooks (они от Stripe, не от браузера)
		if strings.HasPrefix(r.URL.Path, "/api/webhook/") {
			next.ServeHTTP(w, r)
			return
		}

		// Проверяем Origin header
		origin := r.Header.Get("Origin")
		referer := r.Header.Get("Referer")

		// Проверяем что запрос идет с разрешенного домена
		validOrigin := false

		if origin != "" {
			for _, allowed := range allowedOrigins {
				if origin == allowed {
					validOrigin = true
					break
				}
			}
		} else if referer != "" {
			// Если нет Origin - проверяем Referer
			for _, allowed := range allowedOrigins {
				if strings.HasPrefix(referer, allowed) {
					validOrigin = true
					break
				}
			}
		}

		// Если запрос не от разрешенного источника - блокируем
		if !validOrigin {
			log.Printf("🚫 Blocked request from unauthorized origin: Origin=%s, Referer=%s, Path=%s",
				origin, referer, r.URL.Path)
			http.Error(w, "Forbidden: Invalid origin", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// CustomHeaderValidator проверяет наличие кастомного заголовка
// Это дополнительная защита - прокси/боты обычно не добавляют кастомные заголовки
func CustomHeaderValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пропускаем GET и OPTIONS
		if r.Method == http.MethodGet || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Пропускаем webhooks
		if strings.HasPrefix(r.URL.Path, "/api/webhook/") {
			next.ServeHTTP(w, r)
			return
		}

		// Проверяем кастомный заголовок
		customHeader := r.Header.Get("X-Requested-With")

		// Наш фронтенд должен отправлять этот заголовок
		if customHeader != "MiPago-Client" {
			log.Printf("🚫 Blocked request without custom header: Path=%s, Headers=%v",
				r.URL.Path, r.Header)
			http.Error(w, "Forbidden: Invalid client", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
