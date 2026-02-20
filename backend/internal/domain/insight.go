package domain

import (
	"encoding/json"
	"time"
)

type InsightType string

const (
	InsightTypeProgressSummary      InsightType = "progress_summary"
	InsightTypePaymentOptimization  InsightType = "payment_optimization"
	InsightTypeSpendingPattern      InsightType = "spending_pattern"
	InsightTypeAnomalyExplanation   InsightType = "anomaly_explanation"
	InsightTypeCelebration          InsightType = "celebration"
)

type Insight struct {
	ID              string          `json:"id"`
	UserID          string          `json:"user_id"`
	InsightType     InsightType     `json:"insight_type"`
	Content         string          `json:"content"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
	HelpfulVotes    int             `json:"helpful_votes"`
	NotHelpfulVotes int             `json:"not_helpful_votes"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

type InsightFeedback struct {
	ID        string    `json:"id"`
	InsightID string    `json:"insight_id"`
	UserID    string    `json:"user_id"`
	Feedback  string    `json:"feedback"` // "helpful" or "not_helpful"
	CreatedAt time.Time `json:"created_at"`
}
