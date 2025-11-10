package middleware

import (
	"net/http"
	"os"
	"strings"
)

// APIKeyAuth middleware для проверки API ключа
func APIKeyAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем API ключ из переменных окружения
		validAPIKey := os.Getenv("API_KEY")
		
		// Если API ключ не настроен - пропускаем проверку
		if validAPIKey == "" {
			next.ServeHTTP(w, r)
			return
		}
		
		// Пропускаем для некоторых путей (Playground, webhooks)
		exemptPaths := []string{"/", "/api/webhook/", "/graphql"}
		for _, path := range exemptPaths {
			if r.URL.Path == path || strings.HasPrefix(r.URL.Path, path) {
				next.ServeHTTP(w, r)
				return
			}
		}
		
		// Получаем API ключ из заголовка
		apiKey := r.Header.Get("X-API-Key")
		
		if apiKey == "" {
			// Также проверяем Authorization header с Bearer схемой
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "ApiKey ") {
				apiKey = strings.TrimPrefix(authHeader, "ApiKey ")
			}
		}
		
		if apiKey != validAPIKey {
			http.Error(w, "Unauthorized: Invalid API Key", http.StatusUnauthorized)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

