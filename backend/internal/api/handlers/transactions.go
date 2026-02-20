package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/rcamara/debt-tracker/internal/httputil"
	"github.com/rcamara/debt-tracker/internal/api/middleware"
	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
)

type TransactionsHandler struct {
	transactions repository.TransactionRepository
}

func NewTransactionsHandler(transactions repository.TransactionRepository) *TransactionsHandler {
	return &TransactionsHandler{transactions: transactions}
}

func (h *TransactionsHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	filter := domain.TransactionFilter{
		UserID: userID,
		Limit:  50,
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 200 {
			filter.Limit = n
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if n, err := strconv.Atoi(o); err == nil && n >= 0 {
			filter.Offset = n
		}
	}

	txs, err := h.transactions.List(r.Context(), filter)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch transactions")
		return
	}
	if txs == nil {
		txs = []*domain.Transaction{}
	}
	httputil.RespondJSON(w, r, http.StatusOK, txs)
}

func (h *TransactionsHandler) ListByDebt(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	accountID := chi.URLParam(r, "id")

	filter := domain.TransactionFilter{
		UserID:    userID,
		AccountID: &accountID,
		Limit:     50,
	}

	txs, err := h.transactions.List(r.Context(), filter)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch transactions")
		return
	}
	if txs == nil {
		txs = []*domain.Transaction{}
	}
	httputil.RespondJSON(w, r, http.StatusOK, txs)
}
