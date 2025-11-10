package middleware

import (
	"context"
	"net/http"
)

// ContextKey для хранения данных в контексте
type ContextKey string

const (
	// AuthorizationKey - ключ для Authorization header в контексте
	AuthorizationKey ContextKey = "Authorization"
)

// AuthContextMiddleware добавляет Authorization header в контекст
func AuthContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем Authorization header
		authHeader := r.Header.Get("Authorization")

		// Добавляем в контекст
		ctx := context.WithValue(r.Context(), AuthorizationKey, authHeader)

		// Передаем дальше с обновленным контекстом
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
