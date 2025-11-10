package services

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// OTPCode хранит информацию о коде верификации
type OTPCode struct {
	Code       string
	Email      string
	FirstName  string
	UserType   string // "employer" или "employee"
	ExpiresAt  time.Time
	Attempts   int
	LastSentAt time.Time // Время последней отправки для rate limiting
}

// OTPService управляет OTP кодами в памяти
type OTPService struct {
	codes map[string]*OTPCode // email -> OTPCode
	mu    sync.RWMutex
}

var otpService *OTPService
var otpOnce sync.Once

// GetOTPService возвращает singleton инстанс OTPService
func GetOTPService() *OTPService {
	otpOnce.Do(func() {
		otpService = &OTPService{
			codes: make(map[string]*OTPCode),
		}
		// Запускаем горутину для очистки истекших кодов
		go otpService.cleanupExpired()
	})
	return otpService
}

// GenerateOTP генерирует 6-значный код
func (s *OTPService) GenerateOTP(email, firstName, userType string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Проверяем rate limiting (не чаще раза в минуту)
	if existing, ok := s.codes[email]; ok {
		if time.Since(existing.LastSentAt) < 1*time.Minute {
			remainingSeconds := int(60 - time.Since(existing.LastSentAt).Seconds())
			return "", fmt.Errorf("код можно запросить снова через %d сек", remainingSeconds)
		}
	}

	// Генерируем 6-значный код
	code := fmt.Sprintf("%06d", rand.Intn(1000000))

	// Сохраняем код с временем истечения 5 минут
	s.codes[email] = &OTPCode{
		Code:       code,
		Email:      email,
		FirstName:  firstName,
		UserType:   userType,
		ExpiresAt:  time.Now().Add(5 * time.Minute),
		Attempts:   0,
		LastSentAt: time.Now(),
	}

	return code, nil
}

// VerifyOTP проверяет код верификации
func (s *OTPService) VerifyOTP(email, code, userType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	otpData, exists := s.codes[email]
	if !exists {
		return fmt.Errorf("код не найден или истек")
	}

	// Проверяем тип пользователя
	if otpData.UserType != userType {
		return fmt.Errorf("неверный тип пользователя")
	}

	// Проверяем истечение
	if time.Now().After(otpData.ExpiresAt) {
		delete(s.codes, email)
		return fmt.Errorf("код истек")
	}

	// Проверяем количество попыток (максимум 3)
	if otpData.Attempts >= 3 {
		delete(s.codes, email)
		return fmt.Errorf("превышено количество попыток")
	}

	// Увеличиваем счетчик попыток
	otpData.Attempts++

	// Проверяем код
	if otpData.Code != code {
		return fmt.Errorf("неверный код")
	}

	// Код верный - удаляем его
	delete(s.codes, email)
	return nil
}

// InvalidateOTP удаляет код для указанного email
func (s *OTPService) InvalidateOTP(email string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.codes, email)
}

// GetRemainingTime возвращает оставшееся время до возможности запросить новый код
func (s *OTPService) GetRemainingTime(email string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if otpData, ok := s.codes[email]; ok {
		elapsed := time.Since(otpData.LastSentAt)
		if elapsed < 1*time.Minute {
			return int(60 - elapsed.Seconds())
		}
	}
	return 0
}

// cleanupExpired периодически удаляет истекшие коды
func (s *OTPService) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for email, otpData := range s.codes {
			if now.After(otpData.ExpiresAt) {
				delete(s.codes, email)
			}
		}
		s.mu.Unlock()
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
