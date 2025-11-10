package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// EmployeeTipsReport возвращает отчет по чаевым конкретного сотрудника
func (r *QueryResolver) EmployeeTipsReport(ctx context.Context, employeeID int) (*model.EmployeeTipsReport, error) {
	// Получаем данные сотрудника
	var employeeName string
	employeeQuery := `SELECT first_name || ' ' || second_name FROM employees WHERE id = $1`
	err := db.Pool.QueryRow(ctx, employeeQuery, employeeID).Scan(&employeeName)
	if err != nil {
		return nil, fmt.Errorf("сотрудник не найден: %w", err)
	}

	// Получаем все завершенные чаевые для сотрудника
	query := `
		SELECT id, amount, created_at, status, notes
		FROM nonfix_payment
		WHERE employee_id = $1 AND status = 'completed'
		ORDER BY created_at DESC
	`

	rows, err := db.Pool.Query(ctx, query, employeeID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить платежи: %w", err)
	}
	defer rows.Close()

	var totalTips float64
	var payments []*model.TipPaymentDetail

	for rows.Next() {
		var payment model.TipPaymentDetail
		var amount *float64
		var notes *string

		err := rows.Scan(
			&payment.ID,
			&amount,
			&payment.Date,
			&payment.Status,
			&notes,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования платежа: %w", err)
		}

		if amount != nil {
			payment.Amount = *amount
			totalTips += *amount
		}
		payment.Notes = notes
		payments = append(payments, &payment)
	}

	report := &model.EmployeeTipsReport{
		EmployeeID:   employeeID,
		EmployeeName: employeeName,
		TotalTips:    totalTips,
		TipsCount:    len(payments),
		Payments:     payments,
	}

	return report, nil
}

// CompanyTipsReport возвращает сводный отчет по всем чаевым компании
func (r *QueryResolver) CompanyTipsReport(ctx context.Context, companyName string) (*model.CompanyTipsReport, error) {
	// Получаем всех сотрудников компании
	employeesQuery := `SELECT id FROM employees WHERE company_name = $1`
	rows, err := db.Pool.Query(ctx, employeesQuery, companyName)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить сотрудников: %w", err)
	}
	defer rows.Close()

	var employeeIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		employeeIDs = append(employeeIDs, id)
	}

	// Собираем отчеты для каждого сотрудника
	var totalTips float64
	var employeeReports []*model.EmployeeTipsReport

	for _, empID := range employeeIDs {
		report, err := r.EmployeeTipsReport(ctx, empID)
		if err != nil {
			continue // пропускаем сотрудников с ошибками
		}

		if report.TipsCount > 0 {
			totalTips += report.TotalTips
			employeeReports = append(employeeReports, report)
		}
	}

	companyReport := &model.CompanyTipsReport{
		CompanyName:     companyName,
		TotalTips:       totalTips,
		EmployeeReports: employeeReports,
	}

	return companyReport, nil
}
