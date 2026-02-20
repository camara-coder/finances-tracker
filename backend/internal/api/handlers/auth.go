package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/rcamara/debt-tracker/internal/httputil"
	"github.com/rcamara/debt-tracker/internal/domain"
	authsvc "github.com/rcamara/debt-tracker/internal/services/auth"
)

type AuthHandler struct {
	authService *authsvc.Service
}

func NewAuthHandler(authService *authsvc.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type signupRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		httputil.RespondError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "email, password, first_name, last_name are required")
		return
	}

	user, tokens, err := h.authService.Signup(r.Context(), domain.CreateUserInput{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	})
	if err != nil {
		switch {
		case errors.Is(err, authsvc.ErrEmailTaken):
			httputil.RespondError(w, r, http.StatusConflict, "EMAIL_TAKEN", "Email already in use")
		case errors.Is(err, authsvc.ErrWeakPassword):
			httputil.RespondError(w, r, http.StatusBadRequest, "WEAK_PASSWORD", err.Error())
		case errors.Is(err, authsvc.ErrInvalidEmail):
			httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_EMAIL", "Invalid email format")
		default:
			httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create account")
		}
		return
	}

	httputil.RespondJSON(w, r, http.StatusCreated, map[string]interface{}{
		"user":          user,
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body")
		return
	}

	user, tokens, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, authsvc.ErrInvalidCreds) {
			httputil.RespondError(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
			return
		}
		httputil.RespondError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Login failed")
		return
	}

	httputil.RespondJSON(w, r, http.StatusOK, map[string]interface{}{
		"user":          user,
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		httputil.RespondError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "refresh_token is required")
		return
	}

	tokens, err := h.authService.RefreshTokens(r.Context(), req.RefreshToken)
	if err != nil {
		httputil.RespondError(w, r, http.StatusUnauthorized, "INVALID_TOKEN", "Invalid or expired refresh token")
		return
	}

	httputil.RespondJSON(w, r, http.StatusOK, tokens)
}
