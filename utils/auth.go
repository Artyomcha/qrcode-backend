package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword хеширует пароль с помощью bcrypt
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashedBytes), nil
}

// CheckPasswordHash проверяет соответствие пароля хешу
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// JWTClaims содержит данные в JWT токене
type JWTClaims struct {
	ID       string `json:"id"`
	UserType string `json:"type"` // "employer" или "employee"
	jwt.RegisteredClaims
}

// TokenInfo содержит информацию о токене
type TokenInfo struct {
	Token     string
	ExpiresAt time.Time
}

// GenerateJWT генерирует JWT токен с данными пользователя
func GenerateJWT(userID string, userType string) (string, error) {
	// Получаем секретный ключ из env
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-jwt-secret-change-in-production"
	}

	// TTL из ENV (в часах), по умолчанию 24 часа
	ttlHours := 24
	if v := os.Getenv("JWT_TTL_HOURS"); v != "" {
		var parsed int
		_, _ = fmt.Sscanf(v, "%d", &parsed)
		if parsed > 0 {
			ttlHours = parsed
		}
	}
	// Создаем claims
	expiresAt := time.Now().Add(time.Duration(ttlHours) * time.Hour)
	claims := JWTClaims{
		ID:       userID,
		UserType: userType,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Создаем токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	return tokenString, nil
}

// GenerateAuthToken создает JWT токен для пользователя
func GenerateAuthToken(userID string, userType string) (*TokenInfo, error) {
	token, err := GenerateJWT(userID, userType)
	if err != nil {
		return nil, err
	}

	return &TokenInfo{
		Token: token,
		ExpiresAt: time.Now().Add(time.Duration(func() int {
			ttl := 24
			if v := os.Getenv("JWT_TTL_HOURS"); v != "" {
				var parsed int
				_, _ = fmt.Sscanf(v, "%d", &parsed)
				if parsed > 0 {
					ttl = parsed
				}
			}
			return ttl
		}()) * time.Hour),
	}, nil
}

// ValidateJWT проверяет JWT токен и возвращает claims
func ValidateJWT(tokenString string) (*JWTClaims, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-jwt-secret-change-in-production"
	}

	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверяем метод подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// ValidateAuthToken проверяет токен и возвращает данные пользователя
func ValidateAuthToken(tokenString string) (interface{}, error) {
	claims, err := ValidateJWT(tokenString)
	if err != nil {
		return nil, err
	}

	// Возвращаем claims для дальнейшего использования
	return claims, nil
}
