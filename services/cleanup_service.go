package services

import (
	"context"
	"log"
	"time"

	"qrcode-backend/db"
)

// CleanupService - сервис для очистки зависших транзакций
type CleanupService struct {
	ticker *time.Ticker
	done   chan bool
}

// NewCleanupService создает новый cleanup service
func NewCleanupService() *CleanupService {
	return &CleanupService{
		done: make(chan bool),
	}
}

// Start запускает периодическую очистку зависших транзакций
func (c *CleanupService) Start(interval time.Duration) {
	c.ticker = time.NewTicker(interval)

	go func() {
		log.Printf("🧹 Cleanup service started (interval: %v)", interval)

		for {
			select {
			case <-c.ticker.C:
				c.CleanupStaleTransactions()
			case <-c.done:
				log.Println("🧹 Cleanup service stopped")
				return
			}
		}
	}()
}

// Stop останавливает cleanup service
func (c *CleanupService) Stop() {
	if c.ticker != nil {
		c.ticker.Stop()
	}
	c.done <- true
}

// CleanupStaleTransactions очищает зависшие транзакции
func (c *CleanupService) CleanupStaleTransactions() {
	ctx := context.Background()

	// 1a. Pending FIX транзакции старше 10 минут → cancelled
	fixPendingTimeout := time.Now().Add(-10 * time.Minute)
	
	result, err := db.Pool.Exec(ctx, `
		UPDATE fix_payment 
		SET status = 'cancelled' 
		WHERE status = 'pending' 
		AND created_at < $1
	`, fixPendingTimeout)
	
	if err != nil {
		log.Printf("❌ Error cleaning up pending fix payments: %v", err)
	} else {
		rows := result.RowsAffected()
		if rows > 0 {
			log.Printf("🧹 Cancelled %d stale pending fix payments", rows)
		}
	}

	// 1b. Pending NONFIX транзакции старше 60 минут → cancelled (долгий срок для tips)
	nonfixPendingTimeout := time.Now().Add(-60 * time.Minute)
	
	result, err = db.Pool.Exec(ctx, `
		UPDATE nonfix_payment 
		SET status = 'cancelled' 
		WHERE status = 'pending' 
		AND created_at < $1
	`, nonfixPendingTimeout)
	
	if err != nil {
		log.Printf("❌ Error cleaning up pending nonfix payments: %v", err)
	} else {
		rows := result.RowsAffected()
		if rows > 0 {
			log.Printf("🧹 Cancelled %d stale pending nonfix payments", rows)
		}
	}

	// 2. Confirmed транзакции старше 10 минут → cancelled
	confirmedTimeout := time.Now().Add(-10 * time.Minute)
	
	result, err = db.Pool.Exec(ctx, `
		UPDATE fix_payment 
		SET status = 'cancelled' 
		WHERE status = 'confirmed' 
		AND created_at < $1
	`, confirmedTimeout)
	
	if err != nil {
		log.Printf("❌ Error cleaning up confirmed fix payments: %v", err)
	} else {
		rows := result.RowsAffected()
		if rows > 0 {
			log.Printf("🧹 Cancelled %d stale confirmed fix payments", rows)
		}
	}

	result, err = db.Pool.Exec(ctx, `
		UPDATE nonfix_payment 
		SET status = 'cancelled' 
		WHERE status = 'confirmed' 
		AND created_at < $1
	`, confirmedTimeout)
	
	if err != nil {
		log.Printf("❌ Error cleaning up confirmed nonfix payments: %v", err)
	} else {
		rows := result.RowsAffected()
		if rows > 0 {
			log.Printf("🧹 Cancelled %d stale confirmed nonfix payments", rows)
		}
	}

	// 3. Обновляем статус связанных checkouts
	_, err = db.Pool.Exec(ctx, `
		UPDATE checkouts c
		SET status = 'cancelled'
		WHERE c.type = 'fix' 
		AND c.status != 'cancelled'
		AND EXISTS (
			SELECT 1 FROM fix_payment fp 
			WHERE fp.checkout_id = c.id 
			AND fp.status = 'cancelled'
		)
	`)
	
	if err != nil {
		log.Printf("❌ Error updating fix checkouts: %v", err)
	}

	_, err = db.Pool.Exec(ctx, `
		UPDATE checkouts c
		SET status = 'cancelled'
		WHERE c.type = 'nonfix' 
		AND c.status != 'cancelled'
		AND EXISTS (
			SELECT 1 FROM nonfix_payment np 
			WHERE np.checkout_id = c.id 
			AND np.status = 'cancelled'
		)
	`)
	
	if err != nil {
		log.Printf("❌ Error updating nonfix checkouts: %v", err)
	}
}

