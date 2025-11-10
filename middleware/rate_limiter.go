package middleware

import (
	"net/http"
	"sync"
	"time"
)

// RateLimiter структура для ограничения запросов
type RateLimiter struct {
	visitors map[string]*Visitor
	mu       sync.RWMutex
	rate     int           // количество запросов
	interval time.Duration // за какой период
}

// Visitor информация о посетителе
type Visitor struct {
	lastSeen  time.Time
	tokens    int
	resetTime time.Time
}

// NewRateLimiter создает новый rate limiter
// rate - количество запросов, interval - период (например 100 запросов за 1 минуту)
func NewRateLimiter(rate int, interval time.Duration) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*Visitor),
		rate:     rate,
		interval: interval,
	}

	// Очистка старых записей каждую минуту
	go rl.cleanupRoutine()

	return rl
}

// Allow проверяет можно ли пропустить запрос от данного IP
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	visitor, exists := rl.visitors[ip]
	if !exists {
		// Новый посетитель
		rl.visitors[ip] = &Visitor{
			lastSeen:  now,
			tokens:    rl.rate - 1,
			resetTime: now.Add(rl.interval),
		}
		return true
	}

	// Обновляем время последнего визита
	visitor.lastSeen = now

	// Если прошел период - сбрасываем счетчик
	if now.After(visitor.resetTime) {
		visitor.tokens = rl.rate - 1
		visitor.resetTime = now.Add(rl.interval)
		return true
	}

	// Проверяем есть ли токены
	if visitor.tokens > 0 {
		visitor.tokens--
		return true
	}

	// Лимит превышен
	return false
}

// cleanupRoutine очищает старые записи
func (rl *RateLimiter) cleanupRoutine() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, visitor := range rl.visitors {
			// Удаляем записи старше 10 минут
			if now.Sub(visitor.lastSeen) > 10*time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// Middleware HTTP middleware для rate limiting
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем IP адрес клиента
		ip := getClientIP(r)

		if !rl.Allow(ip) {
			http.Error(w, "Rate limit exceeded. Please try again later.", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getClientIP получает IP адрес клиента
func getClientIP(r *http.Request) string {
	// Проверяем X-Forwarded-For (если за прокси)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	// Проверяем X-Real-IP
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Используем RemoteAddr
	return r.RemoteAddr
}
