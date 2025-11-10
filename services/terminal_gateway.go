package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"qrcode-backend/db"
	"time"
)

// TerminalGateway - Безопасный шлюз для терминалов
type TerminalGateway struct {
	mainAPIURL   string
	mainAPIToken string
	terminalKeys map[string]string // terminalID -> secretKey
	rateLimiter  map[string][]time.Time
}

// TerminalRequest - Запрос от терминала
type TerminalRequest struct {
	TerminalID string                 `json:"terminal_id"`
	Action     string                 `json:"action"`
	Data       map[string]interface{} `json:"data"`
	Timestamp  int64                  `json:"timestamp"`
	Signature  string                 `json:"signature"`
	Nonce      string                 `json:"nonce"`
}

// TerminalResponse - Ответ терминалу
type TerminalResponse struct {
	Success   bool                   `json:"success"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
	RequestID string                 `json:"request_id"`
}

// NewTerminalGateway - Создать новый шлюз
func NewTerminalGateway(mainAPIURL, mainAPIToken string) *TerminalGateway {
	return &TerminalGateway{
		mainAPIURL:   mainAPIURL,
		mainAPIToken: mainAPIToken,
		terminalKeys: make(map[string]string),
		rateLimiter:  make(map[string][]time.Time),
	}
}

// RegisterTerminal - Регистрация терминала
func (tg *TerminalGateway) RegisterTerminal(terminalID, secretKey string) {
	tg.terminalKeys[terminalID] = secretKey
	fmt.Printf("🔑 Terminal %s registered\n", terminalID)
}

// RegisterTerminalFromDB - Регистрация терминала из БД
func (tg *TerminalGateway) RegisterTerminalFromDB(terminalID, secretKeyHash string) {
	// Здесь должна быть проверка хеша секретного ключа
	// Для простоты пока используем как есть
	tg.terminalKeys[terminalID] = secretKeyHash
	fmt.Printf("🔑 Terminal %s registered from DB\n", terminalID)
}

// LoadTerminalsFromDB - Загрузка всех терминалов из БД
func (tg *TerminalGateway) LoadTerminalsFromDB() error {
	query := `
		SELECT terminal_id, secret_key_hash 
		FROM terminals 
		WHERE status = 'active'
	`

	rows, err := db.Pool.Query(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to load terminals from DB: %v", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var terminalID, secretKeyHash string
		err := rows.Scan(&terminalID, &secretKeyHash)
		if err != nil {
			return fmt.Errorf("failed to scan terminal: %v", err)
		}

		tg.terminalKeys[terminalID] = secretKeyHash
		count++
	}

	fmt.Printf("🔑 Loaded %d terminals from DB\n", count)
	return nil
}

// LoadTerminalsByCompany - Загрузка терминалов конкретной компании
func (tg *TerminalGateway) LoadTerminalsByCompany(companyName string) error {
	query := `
		SELECT terminal_id, secret_key_hash 
		FROM terminals 
		WHERE status = 'active' AND company_name = $1
	`

	rows, err := db.Pool.Query(context.Background(), query, companyName)
	if err != nil {
		return fmt.Errorf("failed to load terminals for company %s: %v", companyName, err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var terminalID, secretKeyHash string
		err := rows.Scan(&terminalID, &secretKeyHash)
		if err != nil {
			return fmt.Errorf("failed to scan terminal: %v", err)
		}

		tg.terminalKeys[terminalID] = secretKeyHash
		count++
	}

	fmt.Printf("🔑 Loaded %d terminals for company %s\n", count, companyName)
	return nil
}

// ValidateTerminalRequest - Валидация запроса от терминала
func (tg *TerminalGateway) ValidateTerminalRequest(req *TerminalRequest) error {
	// 1. Проверяем существование терминала
	secretKey, exists := tg.terminalKeys[req.TerminalID]
	if !exists {
		return fmt.Errorf("terminal not registered")
	}

	// 2. Проверяем timestamp (не старше 5 минут)
	now := time.Now().Unix()
	if now-req.Timestamp > 300 {
		return fmt.Errorf("request too old")
	}

	// 3. Проверяем подпись
	expectedSignature := tg.generateSignature(req, secretKey)
	if req.Signature != expectedSignature {
		return fmt.Errorf("invalid signature")
	}

	// 4. Проверяем rate limiting
	if !tg.checkRateLimit(req.TerminalID) {
		return fmt.Errorf("rate limit exceeded")
	}

	return nil
}

// generateSignature - Генерация HMAC подписи
func (tg *TerminalGateway) generateSignature(req *TerminalRequest, secretKey string) string {
	// Создаем строку для подписи
	payload := fmt.Sprintf("%s:%s:%d:%s", req.TerminalID, req.Action, req.Timestamp, req.Nonce)

	// Создаем HMAC
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

// checkRateLimit - Проверка rate limiting
func (tg *TerminalGateway) checkRateLimit(terminalID string) bool {
	now := time.Now()
	requests := tg.rateLimiter[terminalID]

	// Удаляем старые запросы (старше 1 минуты)
	var validRequests []time.Time
	for _, reqTime := range requests {
		if now.Sub(reqTime) < time.Minute {
			validRequests = append(validRequests, reqTime)
		}
	}

	// Проверяем лимит (100 запросов в минуту)
	if len(validRequests) >= 100 {
		return false
	}

	// Добавляем текущий запрос
	validRequests = append(validRequests, now)
	tg.rateLimiter[terminalID] = validRequests

	return true
}

// ProcessTerminalRequest - Обработка запроса от терминала
func (tg *TerminalGateway) ProcessTerminalRequest(req *TerminalRequest) (*TerminalResponse, error) {
	// 1. Валидируем запрос
	if err := tg.ValidateTerminalRequest(req); err != nil {
		return &TerminalResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// 2. Определяем эндпоинт основного API
	endpoint := tg.getMainAPIEndpoint(req.Action)
	if endpoint == "" {
		return &TerminalResponse{
			Success: false,
			Error:   "unsupported action",
		}, nil
	}

	// 3. Вызываем основной API
	response, err := tg.callMainAPI(endpoint, req.Data)
	if err != nil {
		return &TerminalResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// 4. Возвращаем ответ терминалу
	return &TerminalResponse{
		Success:   true,
		Data:      response,
		RequestID: fmt.Sprintf("%s_%d", req.TerminalID, req.Timestamp),
	}, nil
}

// getMainAPIEndpoint - Получить эндпоинт основного API
func (tg *TerminalGateway) getMainAPIEndpoint(action string) string {
	switch action {
	case "payment":
		return "/api/payment"
	case "status":
		return "/api/status"
	case "webhook":
		return "/api/webhook"
	case "health":
		return "/api/health"
	default:
		return ""
	}
}

// callMainAPI - Вызов основного API
func (tg *TerminalGateway) callMainAPI(endpoint string, data map[string]interface{}) (map[string]interface{}, error) {
	// Создаем JSON payload
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	// Создаем HTTP запрос
	url := tg.mainAPIURL + endpoint
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// Добавляем заголовки
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tg.mainAPIToken)
	req.Header.Set("X-Terminal-Gateway", "true")

	// Выполняем запрос
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Читаем ответ
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Парсим JSON ответ
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// GetTerminalStats - Статистика терминалов
func (tg *TerminalGateway) GetTerminalStats() map[string]interface{} {
	stats := make(map[string]interface{})
	stats["registered_terminals"] = len(tg.terminalKeys)
	stats["active_terminals"] = 0

	// Подсчитываем активные терминалы (с запросами за последние 5 минут)
	now := time.Now()
	for _, requests := range tg.rateLimiter {
		active := false
		for _, reqTime := range requests {
			if now.Sub(reqTime) < 5*time.Minute {
				active = true
				break
			}
		}
		if active {
			stats["active_terminals"] = stats["active_terminals"].(int) + 1
		}
	}

	return stats
}
