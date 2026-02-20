package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/rcamara/debt-tracker/internal/api"
	"github.com/rcamara/debt-tracker/internal/api/handlers"
	"github.com/rcamara/debt-tracker/internal/config"
	rediscache "github.com/rcamara/debt-tracker/internal/repository/redis"
	"github.com/rcamara/debt-tracker/internal/repository/postgres"
	analyticsvc "github.com/rcamara/debt-tracker/internal/services/analytics"
	authsvc "github.com/rcamara/debt-tracker/internal/services/auth"
	debtsvc "github.com/rcamara/debt-tracker/internal/services/debt"
	pkgjwt "github.com/rcamara/debt-tracker/pkg/jwt"
	"github.com/rcamara/debt-tracker/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.Must(cfg.Env)
	defer log.Sync()

	// Database
	db, err := postgres.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("connecting to database", zap.Error(err))
	}
	defer db.Close()
	log.Info("connected to database")

	// Redis
	cache, err := rediscache.NewCache(cfg.RedisURL)
	if err != nil {
		log.Fatal("connecting to redis", zap.Error(err))
	}
	log.Info("connected to redis")

	// Repositories
	userRepo := postgres.NewUserRepository(db)
	debtRepo := postgres.NewDebtRepository(db)
	txRepo := postgres.NewTransactionRepository(db)
	notifRepo := postgres.NewNotificationRepository(db)
	insightRepo := postgres.NewInsightRepository(db)

	// JWT
	jwtManager := pkgjwt.NewManager(cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)

	// Services
	authService := authsvc.NewService(userRepo, jwtManager)
	debtService := debtsvc.NewService(debtRepo, txRepo, notifRepo, cache)
	analyticsService := analyticsvc.NewService(debtRepo, txRepo, cache)

	// Handlers
	routerDeps := api.RouterDeps{
		JWTManager:           jwtManager,
		Cache:                cache,
		Logger:               log,
		CORSOrigins:          cfg.CORSAllowedOrigins,
		HealthHandler:        handlers.NewHealthHandler(),
		AuthHandler:          handlers.NewAuthHandler(authService),
		UsersHandler:         handlers.NewUsersHandler(userRepo),
		DebtsHandler:         handlers.NewDebtsHandler(debtService),
		TransactionsHandler:  handlers.NewTransactionsHandler(txRepo),
		AnalyticsHandler:     handlers.NewAnalyticsHandler(analyticsService),
		NotificationsHandler: handlers.NewNotificationsHandler(notifRepo),
		InsightsHandler:      handlers.NewInsightsHandler(insightRepo),
	}

	router := api.NewRouter(routerDeps)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	go func() {
		log.Info("server starting", zap.String("port", cfg.Port), zap.String("env", cfg.Env))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced shutdown", zap.Error(err))
	}
	log.Info("server stopped")
}
