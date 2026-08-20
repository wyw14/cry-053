package main

import (
	"log"
	"net/http"
	"os"

	"cry-053/internal/audit"
	"cry-053/internal/config"
	"cry-053/internal/repository"
	"cry-053/internal/service"
	httpapi "cry-053/internal/transport/http"
)

func main() {
	cfg := config.FromEnv()
	store := repository.NewMemoryStore()
	logger := audit.NewLogger(os.Stdout)
	app := service.NewApplication(store, logger)
	server := httpapi.NewRouter(app, cfg)
	log.Printf("configuration governance listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, server); err != nil {
		log.Fatal(err)
	}
}
