package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"qrcode-backend/config"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Connect(cfg *config.Config) {
	var err error

	// Создаем пул соединений
	Pool, err = pgxpool.New(context.Background(), cfg.DBUrl)
	if err != nil {
		log.Fatalf("Ошибка создания пула соединений к БД: %v", err)
	}

	// Проверка соединения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = Pool.Ping(ctx)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}

	fmt.Println("✅ Успешно подключились к PostgreSQL")

	// Авто-закрытие пула при завершении приложения
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		fmt.Println("\n🚪 Закрываем подключение к БД...")
		Pool.Close()
		os.Exit(0)
	}()
}
