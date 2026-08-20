package http

import (
	"context"
	"cry-053/internal/service"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type handler struct {
	app *service.Application
	env string
}

func (h *handler) packages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		write(w, http.StatusOK, h.app.Packages())
	case http.MethodPost:
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		p, report, err := h.app.Validate(r.Context(), body)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		if !report.Valid {
			write(w, http.StatusUnprocessableEntity, validateResponse{p, report})
			return
		}
		p, report, err = h.app.Import(r.Context(), p, actor(r))
		if err != nil {
			writeErr(w, http.StatusConflict, err)
			return
		}
		write(w, http.StatusCreated, validateResponse{p, report})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func (h *handler) packageAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		writeErr(w, http.StatusNotFound, nil)
		return
	}
	id := parts[2]
	action := ""
	if len(parts) > 3 {
		action = parts[3]
	}
	var err error
	switch r.Method {
	case http.MethodGet:
		if action == "report" {
			v, e := h.app.Report(id)
			if e != nil {
				writeErr(w, http.StatusNotFound, e)
				return
			}
			write(w, http.StatusOK, v)
			return
		}
		if action == "audit" {
			write(w, http.StatusOK, h.app.Audit(id))
			return
		}
		if action == "impact" {
			write(w, http.StatusOK, h.app.Impact(id))
			return
		}
		if action == "health" {
			write(w, http.StatusOK, h.app.Health(context.Background(), id))
			return
		}
		p, e := h.app.Package(id)
		if e != nil {
			writeErr(w, http.StatusNotFound, e)
			return
		}
		write(w, http.StatusOK, p)
		return
	case http.MethodPost:
		var req actionRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Actor == "" {
			req.Actor = actor(r)
		}
		switch action {
		case "submit":
			err = h.app.Submit(id, req.Actor)
		case "approve":
			err = h.app.Approve(id, req.Actor)
		case "withdraw":
			err = h.app.Withdraw(id, req.Actor)
		case "archive":
			err = h.app.Archive(id, req.Actor)
		default:
			writeErr(w, http.StatusNotFound, nil)
			return
		}
	}
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	write(w, http.StatusOK, map[string]string{"status": "ok"})
}
func actor(r *http.Request) string {
	if v := r.Header.Get("X-Actor"); v != "" {
		return v
	}
	return "operator"
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, status int, err error) {
	msg := "request failed"
	if err != nil {
		msg = err.Error()
	}
	write(w, status, map[string]string{"error": msg})
}
