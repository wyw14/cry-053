package http

import (
	"net/http"
	"strings"
)

func (h *handler) impact(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method_not_allowed", "GET required")
		return
	}
	if strings.TrimSpace(id) == "" {
		respondError(w, http.StatusBadRequest, "missing_id", "package id required")
		return
	}
	write(w, http.StatusOK, h.app.Impact(id))
}
