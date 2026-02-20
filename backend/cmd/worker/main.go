package main

import (
	"context"
	"log"
	"os"
	"time"

	"go.uber.org/zap"

	"github.com/rcamara/debt-tracker/internal/config"
	"github.com/rcamara/debt-tracker/internal/integration/ollama"
	"github.com/rcamara/debt-tracker/internal/repository/postgres"
	rediscache "github.com/rcamara/debt-tracker/internal/repository/redis"
	aisvc "github.com/rcamara/debt-tracker/internal/services/ai"
	"github.com/rcamara/debt-tracker/pkg/logger"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		log.Println("debt-tracker-worker v0.1.0")
		os.Exit(0)
	}

	cfg := config.Load()
	l := logger.Must(cfg.Env)
	defer l.Sync()

	db, err := postgres.Connect(cfg.DatabaseURL)
	if err != nil {
		l.Fatal("connecting to database", zap.Error(err))
	}
	defer db.Close()

	_, err = rediscache.NewCache(cfg.RedisURL)
	if err != nil {
		l.Warn("redis unavailable", zap.Error(err))
	}

	debtRepo := postgres.NewDebtRepository(db)
	insightRepo := postgres.NewInsightRepository(db)

	ollamaClient := ollama.NewClient(cfg.OllamaBaseURL, cfg.OllamaModel)
	aiService := aisvc.NewService(ollamaClient, insightRepo, l)

	ctx := context.Background()

	// Ping Ollama
	if err := ollamaClient.Ping(ctx); err != nil {
		l.Warn("Ollama not available — AI will use fallbacks", zap.Error(err))
	} else {
		l.Info("Ollama connected", zap.String("model", cfg.OllamaModel))
	}

	l.Info("Worker starting — generating insights immediately")
	runInsights(ctx, debtRepo, aiService, l)

	ticker := time.NewTicker(7 * 24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		runInsights(ctx, debtRepo, aiService, l)
	}
}

func runInsights(ctx context.Context, debtRepo *postgres.DebtRepository, aiService *aisvc.Service, l *zap.Logger) {
	// In production: fetch all user IDs and iterate
	// For now: placeholder that demonstrates the pattern
	l.Info("Insight generation run — add user enumeration for production use")

	// Example: generate insights for a known user
	userID := os.Getenv("SEED_USER_ID")
	if userID == "" {
		l.Info("Set SEED_USER_ID env var to generate insights for a specific user")
		return
	}

	accounts, err := debtRepo.ListByUserID(ctx, userID)
	if err != nil {
		l.Error("fetching accounts for insights", zap.Error(err))
		return
	}

	if err := aiService.GenerateWeeklyInsights(ctx, userID, accounts, 1440); err != nil {
		l.Error("generating weekly insights", zap.Error(err))
		return
	}

	l.Info("Generated weekly insights", zap.String("user_id", userID), zap.Int("accounts", len(accounts)))
}
