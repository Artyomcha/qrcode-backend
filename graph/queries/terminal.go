package queries

import (
	"context"
	"database/sql"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
	"time"
)

// Terminals - Получить все терминалы
func (r *QueryResolver) Terminals(ctx context.Context) ([]*model.Terminal, error) {
	query := `
		SELECT id, terminal_id, company_name, name, location, status, created_at, updated_at, last_seen, request_count
		FROM terminals
		ORDER BY created_at DESC
	`

	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch terminals: %v", err)
	}
	defer rows.Close()

	var terminals []*model.Terminal
	for rows.Next() {
		var terminal model.Terminal
		err := rows.Scan(
			&terminal.ID,
			&terminal.TerminalID,
			&terminal.CompanyName,
			&terminal.Name,
			&terminal.Location,
			&terminal.Status,
			&terminal.CreatedAt,
			&terminal.UpdatedAt,
			&terminal.LastSeen,
			&terminal.RequestCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan terminal: %v", err)
		}
		// Устанавливаем пустую строку для secretKey в запросах (безопасность)
		terminal.SecretKey = ""
		terminals = append(terminals, &terminal)
	}

	return terminals, nil
}

// Terminal - Получить терминал по ID
func (r *QueryResolver) Terminal(ctx context.Context, id string) (*model.Terminal, error) {
	query := `
		SELECT id, terminal_id, company_name, name, location, status, created_at, updated_at, last_seen, request_count
		FROM terminals
		WHERE id = $1
	`

	var terminal model.Terminal
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&terminal.ID,
		&terminal.TerminalID,
		&terminal.CompanyName,
		&terminal.Name,
		&terminal.Location,
		&terminal.Status,
		&terminal.CreatedAt,
		&terminal.UpdatedAt,
		&terminal.LastSeen,
		&terminal.RequestCount,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("terminal not found")
		}
		return nil, fmt.Errorf("failed to fetch terminal: %v", err)
	}

	// Устанавливаем пустую строку для secretKey в запросах (безопасность)
	terminal.SecretKey = ""

	return &terminal, nil
}

// TerminalByTerminalID - Получить терминал по terminal_id
func (r *QueryResolver) TerminalByTerminalID(ctx context.Context, terminalID string) (*model.Terminal, error) {
	query := `
		SELECT id, terminal_id, company_name, name, location, status, created_at, updated_at, last_seen, request_count
		FROM terminals
		WHERE terminal_id = $1
	`

	var terminal model.Terminal
	err := db.Pool.QueryRow(ctx, query, terminalID).Scan(
		&terminal.ID,
		&terminal.TerminalID,
		&terminal.CompanyName,
		&terminal.Name,
		&terminal.Location,
		&terminal.Status,
		&terminal.CreatedAt,
		&terminal.UpdatedAt,
		&terminal.LastSeen,
		&terminal.RequestCount,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("terminal not found")
		}
		return nil, fmt.Errorf("failed to fetch terminal: %v", err)
	}

	// Устанавливаем пустую строку для secretKey в запросах (безопасность)
	terminal.SecretKey = ""

	return &terminal, nil
}

// TerminalStats - Получить статистику терминала
func (r *QueryResolver) TerminalStats(ctx context.Context, terminalID string) (*model.TerminalStats, error) {
	// Получаем статистику терминала
	statsQuery := `
		SELECT terminal_id, date, request_count, success_count, error_count, success_rate
		FROM terminal_stats
		WHERE terminal_id = $1
		ORDER BY date DESC
		LIMIT 1
	`

	var stats model.TerminalStats
	err := db.Pool.QueryRow(ctx, statsQuery, terminalID).Scan(
		&stats.TerminalID,
		&stats.Date,
		&stats.RequestCount,
		&stats.SuccessCount,
		&stats.ErrorCount,
		&stats.SuccessRate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// Возвращаем пустую статистику если нет данных
			return &model.TerminalStats{
				TerminalID:   terminalID,
				Date:         time.Now().Format(time.RFC3339),
				RequestCount: 0,
				SuccessCount: 0,
				ErrorCount:   0,
				SuccessRate:  0,
			}, nil
		}
		return nil, fmt.Errorf("failed to fetch terminal stats: %v", err)
	}

	return &stats, nil
}
