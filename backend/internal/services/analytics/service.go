package analytics

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
	rediscache "github.com/rcamara/debt-tracker/internal/repository/redis"
)

type DashboardData struct {
	TotalDebtRemaining  float64              `json:"total_debt_remaining"`
	TotalOriginalDebt   float64              `json:"total_original_debt"`
	TotalPaid           float64              `json:"total_paid"`
	ProgressPercent     float64              `json:"progress_percent"`
	ProjectedPayoffDate *time.Time           `json:"projected_payoff_date,omitempty"`
	MonthlyReduction    float64              `json:"monthly_reduction"`
	OnTrackScore        int                  `json:"on_track_score"`
	AccountSummaries    []AccountSummary     `json:"account_summaries"`
	ChartData           []MonthlyDataPoint   `json:"chart_data"`
}

type AccountSummary struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	AccountType     string  `json:"account_type"`
	CurrentBalance  float64 `json:"current_balance"`
	OriginalBalance float64 `json:"original_balance"`
	APR             float64 `json:"apr"`
	MinimumPayment  float64 `json:"minimum_payment"`
	ProgressPercent float64 `json:"progress_percent"`
}

type MonthlyDataPoint struct {
	Month     string  `json:"month"`
	Actual    *float64 `json:"actual"`
	Projected *float64 `json:"projected"`
}

type Service struct {
	debts        repository.DebtRepository
	transactions repository.TransactionRepository
	cache        *rediscache.Cache
}

func NewService(
	debts repository.DebtRepository,
	transactions repository.TransactionRepository,
	cache *rediscache.Cache,
) *Service {
	return &Service{debts: debts, transactions: transactions, cache: cache}
}

func (s *Service) GetDashboard(ctx context.Context, userID string) (*DashboardData, error) {
	cacheKey := fmt.Sprintf("user:%s:dashboard", userID)

	var cached DashboardData
	if err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil {
		return &cached, nil
	}

	data, err := s.buildDashboard(ctx, userID)
	if err != nil {
		return nil, err
	}

	_ = s.cache.SetJSON(ctx, cacheKey, data, 5*time.Minute)
	return data, nil
}

func (s *Service) buildDashboard(ctx context.Context, userID string) (*DashboardData, error) {
	accounts, err := s.debts.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetching accounts: %w", err)
	}

	var totalRemaining, totalOriginal float64
	var summaries []AccountSummary
	var latestPayoff *time.Time

	for _, acc := range accounts {
		if !acc.IsActive {
			continue
		}
		totalRemaining += acc.CurrentBalance
		totalOriginal += acc.OriginalBalance

		progress := 0.0
		if acc.OriginalBalance > 0 {
			progress = (1 - acc.CurrentBalance/acc.OriginalBalance) * 100
		}

		summaries = append(summaries, AccountSummary{
			ID:              acc.ID,
			Name:            acc.Name,
			AccountType:     string(acc.AccountType),
			CurrentBalance:  acc.CurrentBalance,
			OriginalBalance: acc.OriginalBalance,
			APR:             acc.APR,
			MinimumPayment:  acc.MinimumPayment,
			ProgressPercent: math.Max(0, math.Min(100, progress)),
		})

		payoff := projectPayoff(acc)
		if payoff != nil {
			if latestPayoff == nil || payoff.After(*latestPayoff) {
				latestPayoff = payoff
			}
		}
	}

	totalPaid := totalOriginal - totalRemaining
	progressPercent := 0.0
	if totalOriginal > 0 {
		progressPercent = math.Max(0, math.Min(100, (totalPaid/totalOriginal)*100))
	}

	// Monthly totals for chart
	monthlyTotals, err := s.transactions.GetMonthlyTotals(ctx, userID, 6)
	if err != nil {
		monthlyTotals = nil
	}

	chartData := buildChartData(monthlyTotals, totalRemaining, latestPayoff)

	monthlyReduction := 0.0
	if len(monthlyTotals) >= 2 {
		last := monthlyTotals[len(monthlyTotals)-1]
		prev := monthlyTotals[len(monthlyTotals)-2]
		monthlyReduction = last.Payments - prev.Payments
	}

	onTrackScore := calculateOnTrackScore(accounts, monthlyTotals)

	return &DashboardData{
		TotalDebtRemaining:  totalRemaining,
		TotalOriginalDebt:   totalOriginal,
		TotalPaid:           totalPaid,
		ProgressPercent:     progressPercent,
		ProjectedPayoffDate: latestPayoff,
		MonthlyReduction:    monthlyReduction,
		OnTrackScore:        onTrackScore,
		AccountSummaries:    summaries,
		ChartData:           chartData,
	}, nil
}

func projectPayoff(acc *domain.DebtAccount) *time.Time {
	if acc.MinimumPayment <= 0 || acc.CurrentBalance <= 0 {
		return nil
	}
	monthlyRate := acc.APR / 12
	if monthlyRate == 0 {
		months := math.Ceil(acc.CurrentBalance / acc.MinimumPayment)
		t := time.Now().AddDate(0, int(months), 0)
		return &t
	}
	numerator := math.Log(1 - (monthlyRate*acc.CurrentBalance)/acc.MinimumPayment)
	if numerator >= 0 {
		return nil
	}
	months := -numerator / math.Log(1+monthlyRate)
	t := time.Now().AddDate(0, int(math.Ceil(months)), 0)
	return &t
}

func buildChartData(totals []repository.MonthlyTotal, currentBalance float64, _ *time.Time) []MonthlyDataPoint {
	var points []MonthlyDataPoint
	for _, t := range totals {
		bal := t.Balance
		if bal == 0 {
			bal = currentBalance
		}
		actual := bal
		points = append(points, MonthlyDataPoint{
			Month:  t.Month.Format("Jan 2006"),
			Actual: &actual,
		})
	}
	// Add projected months
	if len(points) < 6 {
		now := time.Now()
		for i := len(points); i < 6; i++ {
			month := now.AddDate(0, i-len(points)+1, 0)
			proj := currentBalance * (1 - float64(i)*0.03) // rough projection
			if proj < 0 {
				proj = 0
			}
			points = append(points, MonthlyDataPoint{
				Month:     month.Format("Jan 2006"),
				Projected: &proj,
			})
		}
	}
	return points
}

func calculateOnTrackScore(accounts []*domain.DebtAccount, _ []repository.MonthlyTotal) int {
	if len(accounts) == 0 {
		return 0
	}
	onTrack := 0
	for _, acc := range accounts {
		if acc.IsActive && acc.CurrentBalance < acc.OriginalBalance {
			onTrack++
		}
	}
	return int(float64(onTrack) / float64(len(accounts)) * 100)
}
