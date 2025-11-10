package main

import (
	"log"
	"net/http"
	"os"
	"qrcode-backend/handlers"
	"qrcode-backend/services"

	"github.com/joho/godotenv"
)

func main() {
	// Загружаем .env файл
	err := godotenv.Load()
	if err != nil {
		log.Printf("⚠️  Warning: .env file not found: %v", err)
	}

	// Получаем конфигурацию из переменных окружения
	mainAPIURL := os.Getenv("MAIN_API_URL")
	if mainAPIURL == "" {
		mainAPIURL = "http://localhost:8080"
	}

	mainAPIToken := os.Getenv("MAIN_API_TOKEN")
	if mainAPIToken == "" {
		log.Fatal("MAIN_API_TOKEN environment variable is required")
	}

	port := os.Getenv("TERMINAL_GATEWAY_PORT")
	if port == "" {
		port = "8081"
	}

	// Создаем Terminal Gateway
	gateway := services.NewTerminalGateway(mainAPIURL, mainAPIToken)

	// Создаем обработчики
	handler := handlers.NewTerminalGatewayHandler(gateway)

	// Терминалы регистрируются через API /terminal/register
	// НЕ регистрируем hardcode терминалы в production

	log.Printf("🏪 Terminal Gateway starting on port %s", port)
	log.Printf("🔗 Main API URL: %s", mainAPIURL)
	log.Printf("🔑 Registered %d terminals", len(gateway.GetTerminalStats()))

	// Настраиваем маршруты
	http.HandleFunc("/terminal/request", handler.TerminalMiddleware(handler.HandleTerminalRequest))
	http.HandleFunc("/terminal/health", handler.HandleTerminalHealth)
	http.HandleFunc("/terminal/stats", handler.HandleTerminalStats)
	http.HandleFunc("/terminal/register", handler.HandleTerminalRegister)

	// Запускаем сервер
	log.Printf("🚀 Terminal Gateway server running on http://localhost:%s", port)
	log.Printf("📡 Endpoints:")
	log.Printf("   POST /terminal/request  - Main terminal endpoint")
	log.Printf("   GET  /terminal/health   - Health check")
	log.Printf("   GET  /terminal/stats    - Terminal statistics")
	log.Printf("   POST /terminal/register - Register new terminal")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("Terminal Gateway server failed:", err)
	}
}
