package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/integration/ollama"
	"github.com/rcamara/debt-tracker/internal/repository"
)

type Service struct {
	ollama   *ollama.Client
	cb       *ollama.CircuitBreaker
	insights repository.InsightRepository
	logger   *zap.Logger
}

func NewService(
	ollamaClient *ollama.Client,
	insights repository.InsightRepository,
	logger *zap.Logger,
) *Service {
	cb := ollama.NewCircuitBreaker(5, 2*time.Minute)
	return &Service{
		ollama:   ollamaClient,
		cb:       cb,
		insights: insights,
		logger:   logger,
	}
}

// CategorizeTransaction uses AI to categorize a transaction, with fallback.
func (s *Service) CategorizeTransaction(ctx context.Context, description string, amount float64, accountType string) string {
	prompt := fmt.Sprintf(ollama.CategorizationPrompt, description, amount, accountType)

	result, err := s.cb.Call(func() (string, error) {
		return s.ollama.Generate(ctx, prompt, 0.1, 10)
	})
	if err != nil {
		s.logger.Warn("AI categorization fallback", zap.Error(err))
		return fallbackCategorize(description)
	}

	category := strings.ToLower(strings.TrimSpace(result))
	if !isValidCategory(category) {
		return fallbackCategorize(description)
	}
	return category
}

// GenerateProgressSummary generates a motivational progress summary.
func (s *Service) GenerateProgressSummary(ctx context.Context, userID string, startBalance, endBalance, paid, interest float64, payments, onTrackScore int) (string, error) {
	prompt := fmt.Sprintf(ollama.ProgressSummaryPrompt, startBalance, endBalance, paid, interest, payments, onTrackScore)

	result, err := s.cb.Call(func() (string, error) {
		return s.ollama.Generate(ctx, prompt, 0.7, 200)
	})
	if err != nil {
		s.logger.Warn("AI progress summary fallback", zap.Error(err))
		result = fallbackSummary(paid, endBalance)
	}

	content := strings.TrimSpace(result)
	insight := &domain.Insight{
		UserID:      userID,
		InsightType: domain.InsightTypeProgressSummary,
		Content:     content,
		ExpiresAt:   timePtr(time.Now().Add(7 * 24 * time.Hour)),
	}

	saved, err := s.insights.Create(ctx, insight)
	if err != nil {
		s.logger.Error("saving insight", zap.Error(err))
		return content, nil
	}
	return saved.Content, nil
}

// GeneratePaymentOptimization suggests a payment strategy.
func (s *Service) GeneratePaymentOptimization(ctx context.Context, userID string, surplus float64, debtList string) (string, error) {
	prompt := fmt.Sprintf(ollama.OptimizationPrompt, surplus, debtList)

	result, err := s.cb.Call(func() (string, error) {
		return s.ollama.Generate(ctx, prompt, 0.4, 300)
	})
	if err != nil {
		s.logger.Warn("AI optimization fallback", zap.Error(err))
		result = fallbackRecommendation()
	}

	content := strings.TrimSpace(result)
	insight := &domain.Insight{
		UserID:      userID,
		InsightType: domain.InsightTypePaymentOptimization,
		Content:     content,
		ExpiresAt:   timePtr(time.Now().Add(7 * 24 * time.Hour)),
	}

	saved, err := s.insights.Create(ctx, insight)
	if err != nil {
		s.logger.Error("saving insight", zap.Error(err))
		return content, nil
	}
	return saved.Content, nil
}

// GenerateCelebration creates a milestone celebration message.
func (s *Service) GenerateCelebration(ctx context.Context, userID, milestoneType, details string) (string, error) {
	prompt := fmt.Sprintf(ollama.CelebrationPrompt, milestoneType, details)

	result, err := s.cb.Call(func() (string, error) {
		return s.ollama.Generate(ctx, prompt, 0.8, 150)
	})
	if err != nil {
		s.logger.Warn("AI celebration fallback", zap.Error(err))
		result = fallbackCelebration(milestoneType)
	}

	content := strings.TrimSpace(result)
	insight := &domain.Insight{
		UserID:      userID,
		InsightType: domain.InsightTypeCelebration,
		Content:     content,
		ExpiresAt:   timePtr(time.Now().Add(30 * 24 * time.Hour)),
	}

	saved, err := s.insights.Create(ctx, insight)
	if err != nil {
		return content, nil
	}
	return saved.Content, nil
}

// GenerateWeeklyInsights generates a batch of insights for a user.
func (s *Service) GenerateWeeklyInsights(ctx context.Context, userID string, accounts []*domain.DebtAccount, monthlyPayments float64) error {
	if len(accounts) == 0 {
		return nil
	}

	// Calculate totals
	var totalOriginal, totalCurrent float64
	var debtListLines []string
	for _, a := range accounts {
		if a.IsActive {
			totalOriginal += a.OriginalBalance
			totalCurrent += a.CurrentBalance
			debtListLines = append(debtListLines,
				fmt.Sprintf("  - %s: $%.2f balance, %.2f%% APR, $%.2f/mo payment",
					a.Name, a.CurrentBalance, a.APR*100, a.MinimumPayment))
		}
	}

	totalPaid := totalOriginal - totalCurrent
	debtList := strings.Join(debtListLines, "\n")

	// Progress summary
	_, _ = s.GenerateProgressSummary(ctx, userID, totalOriginal, totalCurrent, totalPaid, totalCurrent*0.005, int(monthlyPayments/300), 75)

	// Payment optimization
	surplus := monthlyPayments * 0.2 // estimate 20% surplus
	_, _ = s.GeneratePaymentOptimization(ctx, userID, surplus, debtList)

	return nil
}

func timePtr(t time.Time) *time.Time { return &t }
