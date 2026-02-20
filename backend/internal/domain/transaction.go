package domain

import "time"

type TransactionType string

const (
	TransactionTypePayment    TransactionType = "payment"
	TransactionTypePurchase   TransactionType = "purchase"
	TransactionTypeFee        TransactionType = "fee"
	TransactionTypeInterest   TransactionType = "interest"
	TransactionTypeAdjustment TransactionType = "adjustment"
)

type Transaction struct {
	ID                  string          `json:"id"`
	AccountID           string          `json:"account_id"`
	UserID              string          `json:"user_id"`
	PlaidTransactionID  *string         `json:"plaid_transaction_id,omitempty"`
	Type                TransactionType `json:"type"`
	Amount              float64         `json:"amount"`
	Description         string          `json:"description"`
	MerchantName        *string         `json:"merchant_name,omitempty"`
	Date                time.Time       `json:"date"`
	Pending             bool            `json:"pending"`
	BalanceAfter        *float64        `json:"balance_after,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
}

type TransactionFilter struct {
	AccountID *string
	UserID    string
	Type      *TransactionType
	StartDate *time.Time
	EndDate   *time.Time
	Limit     int
	Offset    int
}
