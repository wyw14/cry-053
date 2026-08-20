package http

import (
	"cry-053/internal/config"
	"cry-053/internal/service"
	"net/http"
)

func NewRouter(app *service.Application, cfg config.Config) http.Handler {
	mux := http.NewServeMux()
	h := &handler{app: app, env: cfg.Environment}
	mux.HandleFunc("/api/packages", h.packages)
	mux.HandleFunc("/api/packages/", h.packageAction)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	return logging(mux)
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}
