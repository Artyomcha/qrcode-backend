package queries

import (
	"context"
	"fmt"
	"qrcode-backend/db"
	"qrcode-backend/graph/model"
)

// Employers возвращает всех работодателей
func (r *QueryResolver) Employers(ctx context.Context) ([]*model.Employer, error) {
	query := `
		SELECT id, first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account, created_at 
		FROM employers
		ORDER BY created_at DESC
	`

	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить работодателей: %w", err)
	}
	defer rows.Close()

	var employers []*model.Employer
	for rows.Next() {
		var e model.Employer
		err := rows.Scan(
			&e.ID,
			&e.FirstName,
			&e.SecondName,
			&e.Email,
			&e.AvatarUrl,
			&e.Phone,
			&e.CompanyName,
			&e.Password,
			&e.BankAccount,
			&e.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования employer: %w", err)
		}
		employers = append(employers, &e)
	}

	return employers, nil
}

// EmployerByEmail возвращает работодателя по email
func (r *QueryResolver) EmployerByEmail(ctx context.Context, email string) (*model.Employer, error) {
	var e model.Employer
	query := `
		SELECT id, first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account, created_at 
		FROM employers 
		WHERE email = $1
	`

	err := db.Pool.QueryRow(ctx, query, email).Scan(
		&e.ID,
		&e.FirstName,
		&e.SecondName,
		&e.Email,
		&e.AvatarUrl,
		&e.Phone,
		&e.CompanyName,
		&e.Password,
		&e.BankAccount,
		&e.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("работодатель не найден: %w", err)
	}

	return &e, nil
}

// EmployersByCompany возвращает работодателей по компании
func (r *QueryResolver) EmployersByCompany(ctx context.Context, companyName string) ([]*model.Employer, error) {
	query := `
		SELECT id, first_name, second_name, email, avatar_url, phone, 
		       company_name, password, bank_account, created_at 
		FROM employers 
		WHERE company_name = $1 
		ORDER BY created_at DESC
	`

	rows, err := db.Pool.Query(ctx, query, companyName)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить работодателей для компании %s: %w", companyName, err)
	}
	defer rows.Close()

	var employers []*model.Employer
	for rows.Next() {
		var e model.Employer
		err := rows.Scan(
			&e.ID,
			&e.FirstName,
			&e.SecondName,
			&e.Email,
			&e.AvatarUrl,
			&e.Phone,
			&e.CompanyName,
			&e.Password,
			&e.BankAccount,
			&e.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования employer: %w", err)
		}
		employers = append(employers, &e)
	}

	return employers, nil
}
