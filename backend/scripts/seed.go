//go:build ignore

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	// Clean up existing seed data
	db.ExecContext(ctx, `DELETE FROM users WHERE email = 'roberto@example.com'`)

	// Create user: roberto@example.com / Debt2026!
	hash, _ := bcrypt.GenerateFromPassword([]byte("Debt2026!"), 12)
	var userID string
	err = db.QueryRowContext(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name)
		VALUES ($1, $2, 'Roberto', 'Camara')
		RETURNING id
	`, "roberto@example.com", string(hash)).Scan(&userID)
	if err != nil {
		log.Fatalf("creating user: %v", err)
	}
	fmt.Printf("Created user: %s\n", userID)

	// Seed accounts
	accounts := []struct {
		name        string
		accountType string
		institution string
		current     float64
		original    float64
		creditLimit *float64
		apr         float64
		minPayment  float64
		dueDateDay  int
	}{
		{"Chase Freedom Unlimited", "credit_card", "Chase", 8400, 10000, floatPtr(10000), 24.99, 250, 15},
		{"MMI DMP (Bank of America)", "dmp", "Money Management International", 12300, 15000, nil, 6.0, 420, 1},
		{"American Express Blue Cash", "credit_card", "American Express", 5200, 7500, floatPtr(7500), 22.49, 175, 22},
		{"Capital One Auto Loan", "auto_loan", "Capital One", 15600, 22000, nil, 6.9, 485, 10},
		{"Discover It", "credit_card", "Discover", 3900, 5000, floatPtr(5000), 21.99, 110, 28},
	}

	type accountRow struct {
		id          string
		name        string
		accountType string
		apr         float64
		balance     float64
	}

	var seededAccounts []accountRow
	for _, a := range accounts {
		var id string
		err = db.QueryRowContext(ctx, `
			INSERT INTO debt_accounts
				(user_id, name, account_type, institution, current_balance, original_balance, credit_limit, apr, minimum_payment, due_date_day)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			RETURNING id
		`, userID, a.name, a.accountType, a.institution, a.current, a.original, a.creditLimit, a.apr/100, a.minPayment, a.dueDateDay,
		).Scan(&id)
		if err != nil {
			log.Fatalf("creating account %s: %v", a.name, err)
		}
		seededAccounts = append(seededAccounts, accountRow{id, a.name, a.accountType, a.apr, a.current})
		fmt.Printf("  Created account: %s (%s)\n", a.name, id)
	}

	// Seed 30 days of transactions per account
	rng := rand.New(rand.NewSource(42))
	now := time.Now()
	totalTxs := 0

	for _, acc := range seededAccounts {
		balance := acc.balance

		for dayOffset := 30; dayOffset >= 0; dayOffset-- {
			txDate := now.AddDate(0, 0, -dayOffset)

			// Monthly payment on day 1
			if txDate.Day() == 1 || (dayOffset == 30 && acc.accountType != "auto_loan") {
				payment := getMinPayment(acc.name)
				balance -= payment
				if balance < 0 {
					balance = 0
				}
				db.ExecContext(ctx, `
					INSERT INTO transactions (account_id, user_id, type, amount, description, date, balance_after)
					VALUES ($1,$2,'payment',$3,$4,$5,$6)
				`, acc.id, userID, payment, "PAYMENT THANK YOU - ONLINE", txDate.Format("2006-01-02"), balance)
				totalTxs++
			}

			// Interest charge on last day of month
			if txDate.Day() == 28 {
				monthlyInterest := (acc.apr / 100 / 12) * balance
				if monthlyInterest > 0.50 {
					balance += monthlyInterest
					db.ExecContext(ctx, `
						INSERT INTO transactions (account_id, user_id, type, amount, description, date, balance_after)
						VALUES ($1,$2,'interest',$3,$4,$5,$6)
					`, acc.id, userID, monthlyInterest, "INTEREST CHARGE", txDate.Format("2006-01-02"), balance)
					totalTxs++
				}
			}

			// Random purchases for credit cards (2-3 per week)
			if acc.accountType == "credit_card" && rng.Float64() < 0.35 {
				purchase := purchaseAmount(rng)
				balance += purchase
				db.ExecContext(ctx, `
					INSERT INTO transactions (account_id, user_id, type, amount, description, merchant_name, date, balance_after)
					VALUES ($1,$2,'purchase',$3,$4,$5,$6,$7)
				`, acc.id, userID, purchase, merchantDescription(rng), merchantName(rng), txDate.Format("2006-01-02"), balance)
				totalTxs++
			}
		}
	}

	fmt.Printf("Seeded %d transactions across %d accounts\n", totalTxs, len(seededAccounts))
}

func floatPtr(f float64) *float64 { return &f }

func getMinPayment(name string) float64 {
	payments := map[string]float64{
		"Chase Freedom Unlimited":     250,
		"MMI DMP (Bank of America)":   420,
		"American Express Blue Cash":  175,
		"Capital One Auto Loan":       485,
		"Discover It":                 110,
	}
	if p, ok := payments[name]; ok {
		return p
	}
	return 100
}

func purchaseAmount(rng *rand.Rand) float64 {
	amounts := []float64{12.50, 23.99, 45.00, 8.75, 67.30, 15.00, 89.99, 34.50, 52.00, 19.95}
	return amounts[rng.Intn(len(amounts))]
}

func merchantName(rng *rand.Rand) string {
	merchants := []string{"Amazon", "Walmart", "Target", "Starbucks", "Netflix", "Uber", "Spotify", "Costco", "Whole Foods", "Shell Gas"}
	return merchants[rng.Intn(len(merchants))]
}

func merchantDescription(rng *rand.Rand) string {
	descs := []string{
		"AMAZON.COM*PURCHASE", "WALMART SUPERCENTER", "TARGET #1234",
		"STARBUCKS STORE", "NETFLIX.COM", "UBER TRIP", "SPOTIFY USA",
		"COSTCO WHSE", "WHOLE FOODS MKT", "SHELL OIL 12345",
	}
	return descs[rng.Intn(len(descs))]
}
