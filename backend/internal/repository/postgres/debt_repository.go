package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rcamara/debt-tracker/internal/domain"
)

type DebtRepository struct {
	db *sql.DB
}

func NewDebtRepository(db *sql.DB) *DebtRepository {
	return &DebtRepository{db: db}
}

func (r *DebtRepository) Create(ctx context.Context, userID string, input domain.CreateDebtInput) (*domain.DebtAccount, error) {
	var d domain.DebtAccount
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO debt_accounts
			(user_id, name, account_type, institution, current_balance, original_balance, credit_limit, apr, minimum_payment, due_date_day)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, user_id, name, account_type, institution, current_balance, original_balance,
		          credit_limit, apr, minimum_payment, due_date_day, is_active, plaid_account_id, created_at, updated_at
	`, userID, input.Name, input.AccountType, input.Institution, input.CurrentBalance,
		input.OriginalBalance, input.CreditLimit, input.APR, input.MinimumPayment, input.DueDateDay,
	).Scan(
		&d.ID, &d.UserID, &d.Name, &d.AccountType, &d.Institution,
		&d.CurrentBalance, &d.OriginalBalance, &d.CreditLimit,
		&d.APR, &d.MinimumPayment, &d.DueDateDay,
		&d.IsActive, &d.PlaidAccountID, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting debt account: %w", err)
	}
	return &d, nil
}

func (r *DebtRepository) GetByID(ctx context.Context, id string) (*domain.DebtAccount, error) {
	var d domain.DebtAccount
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, name, account_type, institution, current_balance, original_balance,
		       credit_limit, apr, minimum_payment, due_date_day, is_active, plaid_account_id, created_at, updated_at
		FROM debt_accounts WHERE id = $1
	`, id).Scan(
		&d.ID, &d.UserID, &d.Name, &d.AccountType, &d.Institution,
		&d.CurrentBalance, &d.OriginalBalance, &d.CreditLimit,
		&d.APR, &d.MinimumPayment, &d.DueDateDay,
		&d.IsActive, &d.PlaidAccountID, &d.CreatedAt, &d.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting debt account: %w", err)
	}
	return &d, nil
}

func (r *DebtRepository) ListByUserID(ctx context.Context, userID string) ([]*domain.DebtAccount, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, name, account_type, institution, current_balance, original_balance,
		       credit_limit, apr, minimum_payment, due_date_day, is_active, plaid_account_id, created_at, updated_at
		FROM debt_accounts WHERE user_id = $1 ORDER BY created_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("listing debt accounts: %w", err)
	}
	defer rows.Close()

	var accounts []*domain.DebtAccount
	for rows.Next() {
		var d domain.DebtAccount
		if err := rows.Scan(
			&d.ID, &d.UserID, &d.Name, &d.AccountType, &d.Institution,
			&d.CurrentBalance, &d.OriginalBalance, &d.CreditLimit,
			&d.APR, &d.MinimumPayment, &d.DueDateDay,
			&d.IsActive, &d.PlaidAccountID, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning debt account: %w", err)
		}
		accounts = append(accounts, &d)
	}
	return accounts, rows.Err()
}

func (r *DebtRepository) Update(ctx context.Context, id string, input domain.UpdateDebtInput) (*domain.DebtAccount, error) {
	var d domain.DebtAccount
	err := r.db.QueryRowContext(ctx, `
		UPDATE debt_accounts SET
			name            = COALESCE($2, name),
			current_balance = COALESCE($3, current_balance),
			apr             = COALESCE($4, apr),
			minimum_payment = COALESCE($5, minimum_payment),
			is_active       = COALESCE($6, is_active),
			updated_at      = NOW()
		WHERE id = $1
		RETURNING id, user_id, name, account_type, institution, current_balance, original_balance,
		          credit_limit, apr, minimum_payment, due_date_day, is_active, plaid_account_id, created_at, updated_at
	`, id, input.Name, input.CurrentBalance, input.APR, input.MinimumPayment, input.IsActive,
	).Scan(
		&d.ID, &d.UserID, &d.Name, &d.AccountType, &d.Institution,
		&d.CurrentBalance, &d.OriginalBalance, &d.CreditLimit,
		&d.APR, &d.MinimumPayment, &d.DueDateDay,
		&d.IsActive, &d.PlaidAccountID, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("updating debt account: %w", err)
	}
	return &d, nil
}

func (r *DebtRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM debt_accounts WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting debt account: %w", err)
	}
	return nil
}
