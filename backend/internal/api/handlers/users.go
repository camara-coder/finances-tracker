package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/rcamara/debt-tracker/internal/httputil"
	"github.com/rcamara/debt-tracker/internal/api/middleware"
	"github.com/rcamara/debt-tracker/internal/domain"
	"github.com/rcamara/debt-tracker/internal/repository"
)

type UsersHandler struct {
	users repository.UserRepository
}

func NewUsersHandler(users repository.UserRepository) *UsersHandler {
	return &UsersHandler{users: users}
}

func (h *UsersHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to fetch user")
		return
	}
	if user == nil {
		httputil.RespondError(w, r, http.StatusNotFound, "NOT_FOUND", "User not found")
		return
	}

	httputil.RespondJSON(w, r, http.StatusOK, user)
}

func (h *UsersHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var input domain.UpdateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	user, err := h.users.Update(r.Context(), userID, input)
	if err != nil {
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update user")
		return
	}

	httputil.RespondJSON(w, r, http.StatusOK, user)
}
