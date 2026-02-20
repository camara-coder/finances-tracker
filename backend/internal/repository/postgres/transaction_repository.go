package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error) {
	var t domain.Transaction
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO transactions
			(account_id, user_id, plaid_transaction_id, type, amount, description, merchant_name, date, pending, balance_after)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, account_id, user_id, plaid_transaction_id, type, amount, description, merchant_name, date, pending, balance_after, created_at
	`, tx.AccountID, tx.UserID, tx.PlaidTransactionID, tx.Type, tx.Amount, tx.Description,
		tx.MerchantName, tx.Date, tx.Pending, tx.BalanceAfter,
	).Scan(
		&t.ID, &t.AccountID, &t.UserID, &t.PlaidTransactionID,
		&t.Type, &t.Amount, &t.Description, &t.MerchantName,
		&t.Date, &t.Pending, &t.BalanceAfter, &t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("inserting transaction: %w", err)
	}
	return &t, nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	var t domain.Transaction
	err := r.db.QueryRowContext(ctx, `
		SELECT id, account_id, user_id, plaid_transaction_id, type, amount, description, merchant_name, date, pending, balance_after, created_at
		FROM transactions WHERE id = $1
	`, id).Scan(
		&t.ID, &t.AccountID, &t.UserID, &t.PlaidTransactionID,
		&t.Type, &t.Amount, &t.Description, &t.MerchantName,
		&t.Date, &t.Pending, &t.BalanceAfter, &t.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting transaction: %w", err)
	}
	return &t, nil
}

func (r *TransactionRepository) List(ctx context.Context, filter domain.TransactionFilter) ([]*domain.Transaction, error) {
	query := `
		SELECT id, account_id, user_id, plaid_transaction_id, type, amount, description, merchant_name, date, pending, balance_after, created_at
		FROM transactions WHERE user_id = $1`
	args := []interface{}{filter.UserID}
	argIdx := 2

	if filter.AccountID != nil {
		query += fmt.Sprintf(" AND account_id = $%d", argIdx)
		args = append(args, *filter.AccountID)
		argIdx++
	}
	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, *filter.Type)
		argIdx++
	}
	if filter.StartDate != nil {
		query += fmt.Sprintf(" AND date >= $%d", argIdx)
		args = append(args, *filter.StartDate)
		argIdx++
	}
	if filter.EndDate != nil {
		query += fmt.Sprintf(" AND date <= $%d", argIdx)
		args = append(args, *filter.EndDate)
		argIdx++
	}

	query += " ORDER BY date DESC, created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	_ = strings.Builder{} // suppress unused import warning

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing transactions: %w", err)
	}
	defer rows.Close()

	var txs []*domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(
			&t.ID, &t.AccountID, &t.UserID, &t.PlaidTransactionID,
			&t.Type, &t.Amount, &t.Description, &t.MerchantName,
			&t.Date, &t.Pending, &t.BalanceAfter, &t.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning transaction: %w", err)
		}
		txs = append(txs, &t)
	}
	return txs, rows.Err()
}

func (r *TransactionRepository) GetMonthlyTotals(ctx context.Context, userID string, months int) ([]repository.MonthlyTotal, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			DATE_TRUNC('month', date) AS month,
			COALESCE(SUM(CASE WHEN type = 'payment' THEN amount ELSE 0 END), 0) AS payments,
			COALESCE(SUM(CASE WHEN type = 'purchase' THEN amount ELSE 0 END), 0) AS purchases,
			COALESCE(SUM(CASE WHEN type = 'interest' THEN amount ELSE 0 END), 0) AS interest,
			COALESCE(SUM(CASE WHEN type = 'fee' THEN amount ELSE 0 END), 0) AS fees
		FROM transactions
		WHERE user_id = $1
		  AND date >= DATE_TRUNC('month', NOW()) - ($2 - 1) * INTERVAL '1 month'
		GROUP BY month
		ORDER BY month ASC
	`, userID, months)
	if err != nil {
		return nil, fmt.Errorf("getting monthly totals: %w", err)
	}
	defer rows.Close()

	var totals []repository.MonthlyTotal
	for rows.Next() {
		var t repository.MonthlyTotal
		if err := rows.Scan(&t.Month, &t.Payments, &t.Purchases, &t.Interest, &t.Fees); err != nil {
			return nil, fmt.Errorf("scanning monthly total: %w", err)
		}
		totals = append(totals, t)
	}

	_ = time.Now() // keep time import
	return totals, rows.Err()
}
