package debt

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
	rediscache "github.com/rcamara/debt-tracker/internal/repository/redis"
)

var ErrNotFound = errors.New("debt account not found")
var ErrForbidden = errors.New("access denied")

type Service struct {
	debts         repository.DebtRepository
	transactions  repository.TransactionRepository
	notifications repository.NotificationRepository
	cache         *rediscache.Cache
}

func NewService(
	debts repository.DebtRepository,
	transactions repository.TransactionRepository,
	notifications repository.NotificationRepository,
	cache *rediscache.Cache,
) *Service {
	return &Service{
		debts:         debts,
		transactions:  transactions,
		notifications: notifications,
		cache:         cache,
	}
}

func (s *Service) List(ctx context.Context, userID string) ([]*domain.DebtAccount, error) {
	accounts, err := s.debts.ListByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listing debts: %w", err)
	}
	return accounts, nil
}

func (s *Service) Get(ctx context.Context, id, userID string) (*domain.DebtAccount, error) {
	account, err := s.debts.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting debt: %w", err)
	}
	if account == nil || account.UserID != userID {
		return nil, ErrNotFound // return 404, not 403 to avoid leaking existence
	}
	return account, nil
}

func (s *Service) Create(ctx context.Context, userID string, input domain.CreateDebtInput) (*domain.DebtAccount, error) {
	account, err := s.debts.Create(ctx, userID, input)
	if err != nil {
		return nil, fmt.Errorf("creating debt: %w", err)
	}
	s.invalidateCache(ctx, userID)
	return account, nil
}

func (s *Service) Update(ctx context.Context, id, userID string, input domain.UpdateDebtInput) (*domain.DebtAccount, error) {
	existing, err := s.Get(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	_ = existing

	account, err := s.debts.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("updating debt: %w", err)
	}
	s.invalidateCache(ctx, userID)
	return account, nil
}

func (s *Service) Delete(ctx context.Context, id, userID string) error {
	if _, err := s.Get(ctx, id, userID); err != nil {
		return err
	}
	if err := s.debts.Delete(ctx, id); err != nil {
		return fmt.Errorf("deleting debt: %w", err)
	}
	s.invalidateCache(ctx, userID)
	return nil
}

// ProjectedPayoffDate calculates months to pay off using the amortization formula.
func ProjectedPayoffDate(balance, apr, monthlyPayment float64) *time.Time {
	if monthlyPayment <= 0 || balance <= 0 {
		return nil
	}
	monthlyRate := apr / 12
	if monthlyRate == 0 {
		// Simple division
		months := math.Ceil(balance / monthlyPayment)
		t := time.Now().AddDate(0, int(months), 0)
		return &t
	}

	// n = -log(1 - (r*P)/M) / log(1+r)
	numerator := math.Log(1 - (monthlyRate*balance)/monthlyPayment)
	if numerator >= 0 { // payment < interest only
		return nil
	}
	months := -numerator / math.Log(1+monthlyRate)
	t := time.Now().AddDate(0, int(math.Ceil(months)), 0)
	return &t
}

func (s *Service) invalidateCache(ctx context.Context, userID string) {
	_ = s.cache.Delete(ctx,
		fmt.Sprintf("user:%s:dashboard", userID),
		fmt.Sprintf("user:%s:debts", userID),
		fmt.Sprintf("analytics:%s:projections", userID),
	)
}
