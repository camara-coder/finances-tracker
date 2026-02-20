package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rcamara/debt-tracker/internal/domain"
)

type InsightRepository struct {
	db *sql.DB
}

func NewInsightRepository(db *sql.DB) *InsightRepository {
	return &InsightRepository{db: db}
}

func (r *InsightRepository) Create(ctx context.Context, insight *domain.Insight) (*domain.Insight, error) {
	var result domain.Insight
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO insights (user_id, insight_type, content, metadata, expires_at)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, user_id, insight_type, content, metadata, helpful_votes, not_helpful_votes, expires_at, created_at
	`, insight.UserID, insight.InsightType, insight.Content, insight.Metadata, insight.ExpiresAt,
	).Scan(&result.ID, &result.UserID, &result.InsightType, &result.Content, &result.Metadata,
		&result.HelpfulVotes, &result.NotHelpfulVotes, &result.ExpiresAt, &result.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("inserting insight: %w", err)
	}
	return &result, nil
}

func (r *InsightRepository) GetByID(ctx context.Context, id string) (*domain.Insight, error) {
	var result domain.Insight
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, insight_type, content, metadata, helpful_votes, not_helpful_votes, expires_at, created_at
		FROM insights WHERE id = $1
	`, id).Scan(&result.ID, &result.UserID, &result.InsightType, &result.Content, &result.Metadata,
		&result.HelpfulVotes, &result.NotHelpfulVotes, &result.ExpiresAt, &result.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting insight: %w", err)
	}
	return &result, nil
}

func (r *InsightRepository) ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Insight, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, insight_type, content, metadata, helpful_votes, not_helpful_votes, expires_at, created_at
		FROM insights
		WHERE user_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing insights: %w", err)
	}
	defer rows.Close()

	var insights []*domain.Insight
	for rows.Next() {
		var ins domain.Insight
		if err := rows.Scan(&ins.ID, &ins.UserID, &ins.InsightType, &ins.Content, &ins.Metadata,
			&ins.HelpfulVotes, &ins.NotHelpfulVotes, &ins.ExpiresAt, &ins.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning insight: %w", err)
		}
		insights = append(insights, &ins)
	}
	return insights, rows.Err()
}

func (r *InsightRepository) AddFeedback(ctx context.Context, feedback *domain.InsightFeedback) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO insight_feedback (insight_id, user_id, feedback)
		VALUES ($1, $2, $3)
		ON CONFLICT (insight_id, user_id) DO UPDATE SET feedback = $3
	`, feedback.InsightID, feedback.UserID, feedback.Feedback)
	if err != nil {
		return fmt.Errorf("adding feedback: %w", err)
	}

	// Update vote counts
	col := "helpful_votes"
	antiCol := "not_helpful_votes"
	if feedback.Feedback == "not_helpful" {
		col, antiCol = antiCol, col
	}
	_, err = r.db.ExecContext(ctx, fmt.Sprintf(`
		UPDATE insights SET %s = %s + 1, %s = GREATEST(0, %s - 1) WHERE id = $1
	`, col, col, antiCol, antiCol), feedback.InsightID)
	return err
}
