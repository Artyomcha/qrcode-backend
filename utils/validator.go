package utils

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidateEmail проверяет валидность email
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	email = strings.TrimSpace(strings.ToLower(email))

	// Регулярное выражение для email
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

	if !emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format")
	}

	// Дополнительные проверки
	if len(email) > 100 {
		return fmt.Errorf("email is too long (max 100 characters)")
	}

	return nil
}

// ValidatePassword проверяет валидность пароля
func ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password is required")
	}

	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}

	if len(password) > 100 {
		return fmt.Errorf("password is too long (max 100 characters)")
	}

	// Проверка на наличие буквы и цифры (опционально)
	// hasLetter := regexp.MustCompile(`[a-zA-Z]`).MatchString(password)
	// hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	// if !hasLetter || !hasDigit {
	// 	return fmt.Errorf("password must contain letters and numbers")
	// }

	return nil
}

// ValidatePhone проверяет валидность телефона
func ValidatePhone(phone string) error {
	if phone == "" {
		return fmt.Errorf("phone is required")
	}

	phone = strings.TrimSpace(phone)

	// Удаляем пробелы, тире и скобки для проверки
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")

	// Проверяем что остались только цифры и опционально +
	phoneRegex := regexp.MustCompile(`^\+?[0-9]{10,15}$`)

	if !phoneRegex.MatchString(cleaned) {
		return fmt.Errorf("invalid phone format (10-15 digits)")
	}

	return nil
}

// ValidateName проверяет валидность имени
func ValidateName(name string, fieldName string) error {
	if name == "" {
		return fmt.Errorf("%s is required", fieldName)
	}

	name = strings.TrimSpace(name)

	if len(name) < 2 {
		return fmt.Errorf("%s must be at least 2 characters", fieldName)
	}

	if len(name) > 50 {
		return fmt.Errorf("%s is too long (max 50 characters)", fieldName)
	}

	// Проверка на недопустимые символы (только буквы, пробелы, дефисы)
	nameRegex := regexp.MustCompile(`^[a-zA-Zа-яА-ЯёЁ\s\-']+$`)

	if !nameRegex.MatchString(name) {
		return fmt.Errorf("%s contains invalid characters", fieldName)
	}

	return nil
}

// ValidateCompanyName проверяет валидность названия компании
func ValidateCompanyName(companyName string) error {
	if companyName == "" {
		return fmt.Errorf("company name is required")
	}

	companyName = strings.TrimSpace(companyName)

	if len(companyName) < 2 {
		return fmt.Errorf("company name must be at least 2 characters")
	}

	if len(companyName) > 100 {
		return fmt.Errorf("company name is too long (max 100 characters)")
	}

	return nil
}

// ValidateAmount проверяет валидность суммы платежа
func ValidateAmount(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	if amount > 1000000 {
		return fmt.Errorf("amount is too large (max 1,000,000)")
	}

	return nil
}

// SanitizeString очищает строку от потенциально опасных символов
func SanitizeString(input string) string {
	// Удаляем управляющие символы
	input = strings.TrimSpace(input)

	// Удаляем NULL байты
	input = strings.ReplaceAll(input, "\x00", "")

	// Удаляем потенциально опасные SQL символы (дополнительная защита)
	// Параметризованные запросы уже защищают, но на всякий случай
	dangerous := []string{"--", "/*", "*/", "xp_", "sp_", "DROP ", "DELETE ", "INSERT ", "UPDATE "}
	for _, d := range dangerous {
		input = strings.ReplaceAll(input, d, "")
	}

	return input
}

// ValidateRole проверяет валидность роли сотрудника
func ValidateRole(role string) error {
	if role == "" {
		return fmt.Errorf("role is required")
	}

	role = strings.TrimSpace(role)

	if len(role) < 2 || len(role) > 50 {
		return fmt.Errorf("role must be 2-50 characters")
	}

	return nil
}
