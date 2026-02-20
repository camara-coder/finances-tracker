package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/rcamara/debt-tracker/internal/httputil"
	"github.com/rcamara/debt-tracker/internal/api/middleware"
	"github.com/rcamara/debt-tracker/internal/domain"
	debtsvc "github.com/rcamara/debt-tracker/internal/services/debt"
)

type DebtsHandler struct {
	debtService *debtsvc.Service
}

func NewDebtsHandler(debtService *debtsvc.Service) *DebtsHandler {
	return &DebtsHandler{debtService: debtService}
}

func (h *DebtsHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	accounts, err := h.debtService.List(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch debts")
		return
	}
	if accounts == nil {
		accounts = []*domain.DebtAccount{}
	}
	httputil.RespondJSON(w, r, http.StatusOK, accounts)
}

func (h *DebtsHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id := chi.URLParam(r, "id")

	account, err := h.debtService.Get(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, debtsvc.ErrNotFound) {
			httputil.RespondError(w, r, http.StatusNotFound, "NOT_FOUND", "Debt account not found")
			return
		}
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch debt")
		return
	}
	httputil.RespondJSON(w, r, http.StatusOK, account)
}

func (h *DebtsHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var input domain.CreateDebtInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}
	if input.Name == "" || input.Institution == "" {
		httputil.RespondError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "name and institution are required")
		return
	}

	account, err := h.debtService.Create(r.Context(), userID, input)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create debt")
		return
	}
	httputil.RespondJSON(w, r, http.StatusCreated, account)
}

func (h *DebtsHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id := chi.URLParam(r, "id")

	var input domain.UpdateDebtInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	account, err := h.debtService.Update(r.Context(), id, userID, input)
	if err != nil {
		if errors.Is(err, debtsvc.ErrNotFound) {
			httputil.RespondError(w, r, http.StatusNotFound, "NOT_FOUND", "Debt account not found")
			return
		}
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update debt")
		return
	}
	httputil.RespondJSON(w, r, http.StatusOK, account)
}

func (h *DebtsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id := chi.URLParam(r, "id")

	if err := h.debtService.Delete(r.Context(), id, userID); err != nil {
		if errors.Is(err, debtsvc.ErrNotFound) {
			httputil.RespondError(w, r, http.StatusNotFound, "NOT_FOUND", "Debt account not found")
			return
		}
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete debt")
		return
	}
	httputil.RespondJSON(w, r, http.StatusOK, map[string]bool{"deleted": true})
}

// Sync is a placeholder for Plaid integration (Phase 2 of product roadmap).
func (h *DebtsHandler) Sync(w http.ResponseWriter, r *http.Request) {
	httputil.RespondJSON(w, r, http.StatusAccepted, map[string]string{
		"status": "Plaid sync not yet available",
	})
}

// GetPlan returns the payment plan for a debt.
func (h *DebtsHandler) GetPlan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id := chi.URLParam(r, "id")

	account, err := h.debtService.Get(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, debtsvc.ErrNotFound) {
			httputil.RespondError(w, r, http.StatusNotFound, "NOT_FOUND", "Debt account not found")
			return
		}
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch debt")
		return
	}

	payoff := debtsvc.ProjectedPayoffDate(account.CurrentBalance, account.APR, account.MinimumPayment)
	httputil.RespondJSON(w, r, http.StatusOK, map[string]interface{}{
		"account_id":            account.ID,
		"projected_payoff_date": payoff,
		"monthly_payment":       account.MinimumPayment,
		"apr":                   account.APR,
	})
}
