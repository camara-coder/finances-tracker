package api

import (
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/rcamara/debt-tracker/internal/api/handlers"
	"github.com/rcamara/debt-tracker/internal/api/middleware"
	rediscache "github.com/rcamara/debt-tracker/internal/repository/redis"
	pkgjwt "github.com/rcamara/debt-tracker/pkg/jwt"
	"go.uber.org/zap"
)

type RouterDeps struct {
	JWTManager   *pkgjwt.Manager
	Cache        *rediscache.Cache
	Logger       *zap.Logger
	CORSOrigins  string

	HealthHandler       *handlers.HealthHandler
	AuthHandler         *handlers.AuthHandler
	UsersHandler        *handlers.UsersHandler
	DebtsHandler        *handlers.DebtsHandler
	TransactionsHandler *handlers.TransactionsHandler
	AnalyticsHandler    *handlers.AnalyticsHandler
	NotificationsHandler *handlers.NotificationsHandler
	InsightsHandler     *handlers.InsightsHandler
}

func NewRouter(deps RouterDeps) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.Logging(deps.Logger))
	r.Use(middleware.CORS(deps.CORSOrigins))
	r.Use(middleware.RateLimit(deps.Cache, 100, time.Minute, "global"))

	// Public routes
	r.Get("/health", deps.HealthHandler.Health)

	// Auth routes (stricter rate limit: 5/min)
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Use(middleware.RateLimit(deps.Cache, 5, time.Minute, "auth"))
		r.Post("/signup", deps.AuthHandler.Signup)
		r.Post("/login", deps.AuthHandler.Login)
		r.Post("/refresh", deps.AuthHandler.Refresh)
	})

	// Protected routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Auth(deps.JWTManager))

		// Users
		r.Get("/users/me", deps.UsersHandler.GetMe)
		r.Patch("/users/me", deps.UsersHandler.UpdateMe)

		// Debts
		r.Get("/debts", deps.DebtsHandler.List)
		r.Post("/debts", deps.DebtsHandler.Create)
		r.Get("/debts/{id}", deps.DebtsHandler.Get)
		r.Patch("/debts/{id}", deps.DebtsHandler.Update)
		r.Delete("/debts/{id}", deps.DebtsHandler.Delete)
		r.Get("/debts/{id}/transactions", deps.TransactionsHandler.ListByDebt)
		r.Post("/debts/{id}/sync", deps.DebtsHandler.Sync)
		r.Get("/debts/{id}/plan", deps.DebtsHandler.GetPlan)

		// Transactions
		r.Get("/transactions", deps.TransactionsHandler.List)

		// Analytics
		r.Get("/analytics/dashboard", deps.AnalyticsHandler.Dashboard)
		r.Get("/analytics/progress", deps.AnalyticsHandler.Progress)
		r.Get("/analytics/projections", deps.AnalyticsHandler.Projections)

		// Notifications
		r.Get("/notifications", deps.NotificationsHandler.List)
		r.Patch("/notifications/read-all", deps.NotificationsHandler.MarkAllRead)
		r.Patch("/notifications/{id}/read", deps.NotificationsHandler.MarkRead)

		// Insights
		r.Get("/insights", deps.InsightsHandler.List)
		r.Post("/insights/{id}/feedback", deps.InsightsHandler.AddFeedback)
	})

	return r
}
