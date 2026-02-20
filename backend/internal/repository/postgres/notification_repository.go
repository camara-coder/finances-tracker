package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rcamara/debt-tracker/internal/domain"
)

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(ctx context.Context, n *domain.Notification) (*domain.Notification, error) {
	var result domain.Notification
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO notifications (user_id, account_id, type, title, message, metadata)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, user_id, account_id, type, title, message, is_read, metadata, created_at
	`, n.UserID, n.AccountID, n.Type, n.Title, n.Message, n.Metadata,
	).Scan(&result.ID, &result.UserID, &result.AccountID, &result.Type,
		&result.Title, &result.Message, &result.IsRead, &result.Metadata, &result.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("inserting notification: %w", err)
	}
	return &result, nil
}

func (r *NotificationRepository) ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Notification, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, account_id, type, title, message, is_read, metadata, created_at
		FROM notifications WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing notifications: %w", err)
	}
	defer rows.Close()

	var notifications []*domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.AccountID, &n.Type,
			&n.Title, &n.Message, &n.IsRead, &n.Metadata, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning notification: %w", err)
		}
		notifications = append(notifications, &n)
	}
	return notifications, rows.Err()
}

func (r *NotificationRepository) MarkRead(ctx context.Context, id, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`, userID)
	return err
}

func (r *NotificationRepository) CountUnread(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE`, userID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting unread notifications: %w", err)
	}
	return count, nil
}

// ensure interface compliance
var _ interface {
	Create(ctx context.Context, n *domain.Notification) (*domain.Notification, error)
} = (*NotificationRepository)(nil)

// keep sql import
var _ = sql.ErrNoRows
