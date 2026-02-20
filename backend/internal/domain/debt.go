package domain

import "time"

type AccountType string

const (
	AccountTypeCreditCard    AccountType = "credit_card"
	AccountTypePersonalLoan  AccountType = "personal_loan"
	AccountTypeAutoLoan      AccountType = "auto_loan"
	AccountTypeStudentLoan   AccountType = "student_loan"
	AccountTypeMortgage      AccountType = "mortgage"
	AccountTypeDMP           AccountType = "dmp"
	AccountTypeOther         AccountType = "other"
)

type PaymentStrategy string

const (
	StrategySnowball  PaymentStrategy = "snowball"
	StrategyAvalanche PaymentStrategy = "avalanche"
	StrategyHybrid    PaymentStrategy = "hybrid"
	StrategyMinimum   PaymentStrategy = "minimum"
)

type DebtAccount struct {
	ID              string      `json:"id"`
	UserID          string      `json:"user_id"`
	Name            string      `json:"name"`
	AccountType     AccountType `json:"account_type"`
	Institution     string      `json:"institution"`
	CurrentBalance  float64     `json:"current_balance"`
	OriginalBalance float64     `json:"original_balance"`
	CreditLimit     *float64    `json:"credit_limit,omitempty"`
	APR             float64     `json:"apr"`
	MinimumPayment  float64     `json:"minimum_payment"`
	DueDateDay      *int        `json:"due_date_day,omitempty"`
	IsActive        bool        `json:"is_active"`
	PlaidAccountID  *string     `json:"plaid_account_id,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type PaymentPlan struct {
	ID                  string          `json:"id"`
	UserID              string          `json:"user_id"`
	AccountID           string          `json:"account_id"`
	Strategy            PaymentStrategy `json:"strategy"`
	MonthlyPayment      float64         `json:"monthly_payment"`
	ExtraPayment        float64         `json:"extra_payment"`
	StartDate           time.Time       `json:"start_date"`
	ProjectedPayoffDate *time.Time      `json:"projected_payoff_date,omitempty"`
	IsActive            bool            `json:"is_active"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

type CreateDebtInput struct {
	Name            string
	AccountType     AccountType
	Institution     string
	CurrentBalance  float64
	OriginalBalance float64
	CreditLimit     *float64
	APR             float64
	MinimumPayment  float64
	DueDateDay      *int
}

type UpdateDebtInput struct {
	Name           *string
	CurrentBalance *float64
	APR            *float64
	MinimumPayment *float64
	IsActive       *bool
}
