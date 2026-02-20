package ai

import (
	"strings"
)

// Rule-based fallbacks for all 6 AI use cases.

func fallbackCategorize(description string) string {
	desc := strings.ToLower(description)

	paymentKeywords := []string{"payment", "pymt", "pay", "thank you", "autopay", "transfer from"}
	for _, kw := range paymentKeywords {
		if strings.Contains(desc, kw) {
			return "payment"
		}
	}

	interestKeywords := []string{"interest", "finance charge", "interest charge"}
	for _, kw := range interestKeywords {
		if strings.Contains(desc, kw) {
			return "interest"
		}
	}

	feeKeywords := []string{"fee", "late", "over limit", "annual fee", "returned payment"}
	for _, kw := range feeKeywords {
		if strings.Contains(desc, kw) {
			return "fee"
		}
	}

	adjustmentKeywords := []string{"refund", "credit", "reversal", "dispute", "adjustment", "return"}
	for _, kw := range adjustmentKeywords {
		if strings.Contains(desc, kw) {
			return "adjustment"
		}
	}

	return "purchase"
}

func fallbackSummary(totalPaid, totalRemaining float64) string {
	if totalPaid == 0 {
		return "You're just starting your debt repayment journey. Every payment brings you closer to financial freedom!"
	}
	pct := totalPaid / (totalPaid + totalRemaining) * 100
	if pct >= 50 {
		return "You're more than halfway to debt freedom! Keep up the excellent momentum — you're making real progress."
	}
	return "You've made meaningful progress on your debt repayment journey. Stay consistent and you'll reach your goal!"
}

func fallbackRecommendation() string {
	return "RECOMMENDATION: Focus extra payments on your highest APR debt first.\nREASONING: This minimizes total interest paid over time (avalanche method). Even small extra payments reduce the principal faster than you might expect.\nIMPACT: Could save hundreds to thousands in interest over the life of your debts."
}

func fallbackCelebration(milestone string) string {
	return "Congratulations on reaching this milestone — " + milestone + "! Your hard work and discipline are paying off. Keep going, financial freedom is within reach!"
}

func isValidCategory(s string) bool {
	valid := map[string]bool{
		"payment":    true,
		"purchase":   true,
		"fee":        true,
		"interest":   true,
		"adjustment": true,
	}
	return valid[strings.ToLower(strings.TrimSpace(s))]
}
