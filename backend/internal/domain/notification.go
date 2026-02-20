package domain

import (
	"encoding/json"
	"time"
)

type NotificationType string

const (
	NotificationTypePaymentDue  NotificationType = "payment_due"
	NotificationTypePaymentMade NotificationType = "payment_made"
	NotificationTypeMilestone   NotificationType = "milestone"
	NotificationTypeAnomaly     NotificationType = "anomaly"
	NotificationTypeInsight     NotificationType = "insight"
	NotificationTypeSystem      NotificationType = "system"
)

type Notification struct {
	ID        string           `json:"id"`
	UserID    string           `json:"user_id"`
	AccountID *string          `json:"account_id,omitempty"`
	Type      NotificationType `json:"type"`
	Title     string           `json:"title"`
	Message   string           `json:"message"`
	IsRead    bool             `json:"is_read"`
	Metadata  json.RawMessage  `json:"metadata,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}
