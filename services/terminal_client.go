package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// TerminalClient - Клиент для терминалов
type TerminalClient struct {
	gatewayURL string
	terminalID string
	secretKey  string
	httpClient *http.Client
}

// NewTerminalClient - Создать новый клиент терминала
func NewTerminalClient(gatewayURL, terminalID, secretKey string) *TerminalClient {
	return &TerminalClient{
		gatewayURL: gatewayURL,
		terminalID: terminalID,
		secretKey:  secretKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// SendPayment - Отправить платеж
func (tc *TerminalClient) SendPayment(amount float64, currency string, description string) (*TerminalResponse, error) {
	data := map[string]interface{}{
		"amount":      amount,
		"currency":    currency,
		"description": description,
	}

	return tc.sendRequest("payment", data)
}

// SendStatus - Отправить статус
func (tc *TerminalClient) SendStatus(status string, details map[string]interface{}) (*TerminalResponse, error) {
	data := map[string]interface{}{
		"status":  status,
		"details": details,
	}

	return tc.sendRequest("status", data)
}

// SendWebhook - Отправить webhook
func (tc *TerminalClient) SendWebhook(event string, payload map[string]interface{}) (*TerminalResponse, error) {
	data := map[string]interface{}{
		"event":   event,
		"payload": payload,
	}

	return tc.sendRequest("webhook", data)
}

// HealthCheck - Проверка здоровья
func (tc *TerminalClient) HealthCheck() (*TerminalResponse, error) {
	return tc.sendRequest("health", map[string]interface{}{})
}

// sendRequest - Отправка запроса
func (tc *TerminalClient) sendRequest(action string, data map[string]interface{}) (*TerminalResponse, error) {
	// Создаем запрос
	req := &TerminalRequest{
		TerminalID: tc.terminalID,
		Action:     action,
		Data:       data,
		Timestamp:  time.Now().Unix(),
		Nonce:      tc.generateNonce(),
	}

	// Генерируем подпись
	req.Signature = tc.generateSignature(req)

	// Отправляем запрос
	return tc.sendHTTPRequest(req)
}

// generateSignature - Генерация подписи
func (tc *TerminalClient) generateSignature(req *TerminalRequest) string {
	payload := fmt.Sprintf("%s:%s:%d:%s", req.TerminalID, req.Action, req.Timestamp, req.Nonce)

	h := hmac.New(sha256.New, []byte(tc.secretKey))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

// generateNonce - Генерация nonce
func (tc *TerminalClient) generateNonce() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// sendHTTPRequest - Отправка HTTP запроса
func (tc *TerminalClient) sendHTTPRequest(req *TerminalRequest) (*TerminalResponse, error) {
	// Создаем JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	// Создаем HTTP запрос
	httpReq, err := http.NewRequest("POST", tc.gatewayURL+"/terminal/request", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// Добавляем заголовки
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Terminal-ID", tc.terminalID)
	httpReq.Header.Set("X-Terminal-Signature", req.Signature)

	// Выполняем запрос
	resp, err := tc.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Читаем ответ
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Парсим ответ
	var response TerminalResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

// GetGatewayStats - Получить статистику шлюза
func (tc *TerminalClient) GetGatewayStats() (map[string]interface{}, error) {
	resp, err := tc.httpClient.Get(tc.gatewayURL + "/terminal/stats")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var stats map[string]interface{}
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, err
	}

	return stats, nil
}

// CheckGatewayHealth - Проверить здоровье шлюза
func (tc *TerminalClient) CheckGatewayHealth() (map[string]interface{}, error) {
	resp, err := tc.httpClient.Get(tc.gatewayURL + "/terminal/health")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var health map[string]interface{}
	if err := json.Unmarshal(body, &health); err != nil {
		return nil, err
	}

	return health, nil
}
