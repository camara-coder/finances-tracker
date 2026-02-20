package handlers

import (
	"net/http"

	"github.com/rcamara/debt-tracker/internal/httputil"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	httputil.RespondJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}
