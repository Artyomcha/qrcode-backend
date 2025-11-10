package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"qrcode-backend/services"
	"time"
)

// TerminalGatewayHandler - HTTP обработчики для Terminal Gateway
type TerminalGatewayHandler struct {
	gateway *services.TerminalGateway
}

// NewTerminalGatewayHandler - Создать новый обработчик
func NewTerminalGatewayHandler(gateway *services.TerminalGateway) *TerminalGatewayHandler {
	return &TerminalGatewayHandler{
		gateway: gateway,
	}
}

// HandleTerminalRequest - Основной обработчик запросов от терминалов
func (h *TerminalGatewayHandler) HandleTerminalRequest(w http.ResponseWriter, r *http.Request) {
	// Устанавливаем CORS заголовки
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Terminal-ID, X-Terminal-Signature")
	w.Header().Set("Content-Type", "application/json")

	// Обработка preflight запросов
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Только POST запросы
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим JSON запрос
	var req services.TerminalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Логируем запрос
	log.Printf("🏪 Terminal request: %s from %s", req.Action, req.TerminalID)

	// Обрабатываем запрос
	response, err := h.gateway.ProcessTerminalRequest(&req)
	if err != nil {
		log.Printf("❌ Terminal request error: %v", err)
		h.sendErrorResponse(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Отправляем ответ
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleTerminalHealth - Проверка здоровья терминала
func (h *TerminalGatewayHandler) HandleTerminalHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"gateway":   "terminal-gateway",
		"version":   "1.0.0",
	}

	json.NewEncoder(w).Encode(health)
}

// HandleTerminalStats - Статистика терминалов
func (h *TerminalGatewayHandler) HandleTerminalStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	stats := h.gateway.GetTerminalStats()
	json.NewEncoder(w).Encode(stats)
}

// HandleTerminalRegister - Регистрация нового терминала
func (h *TerminalGatewayHandler) HandleTerminalRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TerminalID string `json:"terminal_id"`
		SecretKey  string `json:"secret_key"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Регистрируем терминал
	h.gateway.RegisterTerminal(req.TerminalID, req.SecretKey)

	response := map[string]interface{}{
		"success":     true,
		"terminal_id": req.TerminalID,
		"message":     "Terminal registered successfully",
	}

	json.NewEncoder(w).Encode(response)
}

// sendErrorResponse - Отправка ошибки
func (h *TerminalGatewayHandler) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := map[string]interface{}{
		"success": false,
		"error":   message,
	}

	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// TerminalMiddleware - Middleware для логирования терминальных запросов
func (h *TerminalGatewayHandler) TerminalMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Логируем запрос
		log.Printf("🏪 Terminal request: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)

		// Выполняем обработчик
		next(w, r)

		// Логируем время выполнения
		duration := time.Since(start)
		log.Printf("🏪 Terminal request completed in %v", duration)
	}
}
