package repository

import (
	"context"
	"time"

	"github.com/rcamara/debt-tracker/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, id string, input domain.UpdateUserInput) (*domain.User, error)
}

type DebtRepository interface {
	Create(ctx context.Context, userID string, input domain.CreateDebtInput) (*domain.DebtAccount, error)
	GetByID(ctx context.Context, id string) (*domain.DebtAccount, error)
	ListByUserID(ctx context.Context, userID string) ([]*domain.DebtAccount, error)
	Update(ctx context.Context, id string, input domain.UpdateDebtInput) (*domain.DebtAccount, error)
	Delete(ctx context.Context, id string) error
}

type PaymentPlanRepository interface {
	Create(ctx context.Context, plan *domain.PaymentPlan) (*domain.PaymentPlan, error)
	GetByAccountID(ctx context.Context, accountID string) (*domain.PaymentPlan, error)
	Update(ctx context.Context, id string, plan *domain.PaymentPlan) (*domain.PaymentPlan, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *domain.Transaction) (*domain.Transaction, error)
	GetByID(ctx context.Context, id string) (*domain.Transaction, error)
	List(ctx context.Context, filter domain.TransactionFilter) ([]*domain.Transaction, error)
	GetMonthlyTotals(ctx context.Context, userID string, months int) ([]MonthlyTotal, error)
}

type NotificationRepository interface {
	Create(ctx context.Context, n *domain.Notification) (*domain.Notification, error)
	ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Notification, error)
	MarkRead(ctx context.Context, id, userID string) error
	MarkAllRead(ctx context.Context, userID string) error
	CountUnread(ctx context.Context, userID string) (int, error)
}

type InsightRepository interface {
	Create(ctx context.Context, insight *domain.Insight) (*domain.Insight, error)
	GetByID(ctx context.Context, id string) (*domain.Insight, error)
	ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Insight, error)
	AddFeedback(ctx context.Context, feedback *domain.InsightFeedback) error
}

// MonthlyTotal is used by analytics aggregation queries
type MonthlyTotal struct {
	Month     time.Time
	Payments  float64
	Purchases float64
	Interest  float64
	Fees      float64
	Balance   float64
}
