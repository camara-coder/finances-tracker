package handlers

import (
	"net/http"

	"github.com/rcamara/debt-tracker/internal/httputil"
	"github.com/rcamara/debt-tracker/internal/api/middleware"
	analyticssvc "github.com/rcamara/debt-tracker/internal/services/analytics"
)

type AnalyticsHandler struct {
	analyticsService *analyticssvc.Service
}

func NewAnalyticsHandler(analyticsService *analyticssvc.Service) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService}
}

func (h *AnalyticsHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	data, err := h.analyticsService.GetDashboard(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch dashboard data")
		return
	}
	httputil.RespondJSON(w, r, http.StatusOK, data)
}

func (h *AnalyticsHandler) Progress(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	data, err := h.analyticsService.GetDashboard(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch progress data")
		return
	}

	httputil.RespondJSON(w, r, http.StatusOK, map[string]interface{}{
		"total_original_debt":  data.TotalOriginalDebt,
		"total_remaining":      data.TotalDebtRemaining,
		"total_paid":           data.TotalPaid,
		"progress_percent":     data.ProgressPercent,
		"monthly_reduction":    data.MonthlyReduction,
		"on_track_score":       data.OnTrackScore,
	})
}

func (h *AnalyticsHandler) Projections(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	data, err := h.analyticsService.GetDashboard(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch projections")
		return
	}

	httputil.RespondJSON(w, r, http.StatusOK, map[string]interface{}{
		"projected_payoff_date": data.ProjectedPayoffDate,
		"chart_data":            data.ChartData,
		"account_summaries":     data.AccountSummaries,
	})
}
