package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Tests for the exported fallback logic (package-internal test).
func TestFallbackCategorize(t *testing.T) {
	tests := []struct {
		description string
		want        string
	}{
		{"PAYMENT THANK YOU - ONLINE", "payment"},
		{"AUTOPAY - CHASE", "payment"},
		{"INTEREST CHARGE", "interest"},
		{"FINANCE CHARGE", "interest"},
		{"LATE FEE - $29", "fee"},
		{"ANNUAL FEE", "fee"},
		{"AMAZON.COM PURCHASE", "purchase"},
		{"REFUND - AMAZON RETURN", "adjustment"},
		{"CREDIT ADJUSTMENT", "adjustment"},
		{"SHELL GAS STATION", "purchase"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got := fallbackCategorize(tt.description)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsValidCategory(t *testing.T) {
	assert.True(t, isValidCategory("payment"))
	assert.True(t, isValidCategory("PURCHASE"))
	assert.True(t, isValidCategory("  fee  "))
	assert.True(t, isValidCategory("interest"))
	assert.True(t, isValidCategory("adjustment"))
	assert.False(t, isValidCategory("unknown"))
	assert.False(t, isValidCategory(""))
	assert.False(t, isValidCategory("debit"))
}

func TestFallbackSummary(t *testing.T) {
	// Zero paid
	result := fallbackSummary(0, 45000)
	assert.NotEmpty(t, result)

	// Progress made
	result = fallbackSummary(10000, 35000)
	assert.NotEmpty(t, result)

	// Over 50%
	result = fallbackSummary(25000, 20000)
	assert.Contains(t, result, "halfway")
}

func TestFallbackRecommendation(t *testing.T) {
	result := fallbackRecommendation()
	assert.Contains(t, result, "RECOMMENDATION:")
	assert.Contains(t, result, "REASONING:")
}

func TestFallbackCelebration(t *testing.T) {
	result := fallbackCelebration("paid off first debt")
	assert.Contains(t, result, "paid off first debt")
	assert.NotEmpty(t, result)
}
