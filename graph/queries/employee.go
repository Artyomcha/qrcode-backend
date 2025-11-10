package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// Employees - получить всех сотрудников
func (r *QueryResolver) Employees(ctx context.Context) ([]*model.Employee, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id, first_name, second_name, role, email, avatar_url, phone, company_name, password, created_at FROM employees`)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить сотрудников: %w", err)
	}
	defer rows.Close()

	var employees []*model.Employee
	for rows.Next() {
		var e model.Employee
		err := rows.Scan(&e.ID, &e.FirstName, &e.SecondName, &e.Role, &e.Email, &e.AvatarUrl, &e.Phone, &e.CompanyName, &e.Password, &e.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования employee: %w", err)
		}
		employees = append(employees, &e)
	}

	return employees, nil
}

// EmployeeByEmail - получить сотрудника по email
func (r *QueryResolver) EmployeeByEmail(ctx context.Context, email string) (*model.Employee, error) {
	var e model.Employee
	query := `SELECT id, first_name, second_name, role, email, avatar_url, phone, company_name, password, created_at FROM employees WHERE email = $1`

	err := db.Pool.QueryRow(ctx, query, email).Scan(
		&e.ID,
		&e.FirstName,
		&e.SecondName,
		&e.Role,
		&e.Email,
		&e.AvatarUrl,
		&e.Phone,
		&e.CompanyName,
		&e.Password,
		&e.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("сотрудник не найден: %w", err)
	}

	return &e, nil
}

// EmployeesByCompany - получить сотрудников по компании
func (r *QueryResolver) EmployeesByCompany(ctx context.Context, companyName string) ([]*model.Employee, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id, first_name, second_name, role, email, avatar_url, phone, company_name, password, created_at FROM employees WHERE company_name = $1 ORDER BY created_at DESC`, companyName)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить сотрудников для компании %s: %w", companyName, err)
	}
	defer rows.Close()

	var employees []*model.Employee
	for rows.Next() {
		var e model.Employee
		err := rows.Scan(&e.ID, &e.FirstName, &e.SecondName, &e.Role, &e.Email, &e.AvatarUrl, &e.Phone, &e.CompanyName, &e.Password, &e.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования employee: %w", err)
		}
		employees = append(employees, &e)
	}

	return employees, nil
}
