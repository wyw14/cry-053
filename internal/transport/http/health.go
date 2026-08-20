package http

import (
	"context"
	"net/http"
	"strings"
)

func (h *handler) health(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method_not_allowed", "GET required")
		return
	}
	if strings.TrimSpace(id) == "" {
		respondError(w, http.StatusBadRequest, "missing_id", "package id required")
		return
	}
	ok, results := h.app.HealthSummary(context.Background(), id)
	write(w, http.StatusOK, map[string]any{"healthy": ok, "results": results})
}
