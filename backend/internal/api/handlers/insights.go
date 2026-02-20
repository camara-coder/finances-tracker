package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/rcamara/debt-tracker/internal/httputil"
	"github.com/rcamara/debt-tracker/internal/api/middleware"
	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
)

type InsightsHandler struct {
	insights repository.InsightRepository
}

func NewInsightsHandler(insights repository.InsightRepository) *InsightsHandler {
	return &InsightsHandler{insights: insights}
}

func (h *InsightsHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	insights, err := h.insights.ListByUserID(r.Context(), userID, limit, offset)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch insights")
		return
	}
	if insights == nil {
		insights = []*domain.Insight{}
	}
	httputil.RespondJSON(w, r, http.StatusOK, insights)
}

func (h *InsightsHandler) AddFeedback(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	insightID := chi.URLParam(r, "id")

	var req struct {
		Feedback string `json:"feedback"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if req.Feedback != "helpful" && req.Feedback != "not_helpful" {
		httputil.RespondError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "feedback must be 'helpful' or 'not_helpful'")
		return
	}

	feedback := &domain.InsightFeedback{
		InsightID: insightID,
		UserID:    userID,
		Feedback:  req.Feedback,
	}
	if err := h.insights.AddFeedback(r.Context(), feedback); err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to record feedback")
		return
	}
	httputil.RespondJSON(w, r, http.StatusOK, map[string]bool{"recorded": true})
}
