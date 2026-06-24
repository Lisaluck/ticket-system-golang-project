package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"ticket-system/internal/auth"
	"ticket-system/internal/config"
	"ticket-system/internal/handlers"
	"ticket-system/internal/middleware"
	"ticket-system/internal/store"
)

func main() {
	cfg := config.Load()

	s, err := store.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to initialize store: %v", err)
	}
	defer s.Close()

	jwtManager := auth.NewJWTManager(cfg.JWTSecret)

	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(s, jwtManager)
	ticketHandler := handlers.NewTicketHandler(s)

	authMiddleware := middleware.Auth(jwtManager)

	apiMux := http.NewServeMux()

	apiMux.HandleFunc("GET /health", healthHandler.Health)
	apiMux.HandleFunc("POST /auth/register", authHandler.Register)
	apiMux.HandleFunc("POST /auth/login", authHandler.Login)

	apiMux.Handle("POST /tickets", authMiddleware(http.HandlerFunc(ticketHandler.Create)))
	apiMux.Handle("GET /tickets", authMiddleware(http.HandlerFunc(ticketHandler.List)))
	apiMux.Handle("GET /tickets/{id}", authMiddleware(http.HandlerFunc(ticketHandler.GetByID)))
	apiMux.Handle("PATCH /tickets/{id}/status", authMiddleware(http.HandlerFunc(ticketHandler.UpdateStatus)))

	staticHandler, err := handlers.NewStaticHandler(staticFiles)
	if err != nil {
		log.Fatalf("failed to load static files: %v", err)
	}

	rootHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAPIRoute(r.URL.Path) {
			apiMux.ServeHTTP(w, r)
			return
		}
		staticHandler.ServeHTTP(w, r)
	})

	handler := middleware.CORS(rootHandler)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("server starting on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func isAPIRoute(path string) bool {
	return path == "/health" ||
		strings.HasPrefix(path, "/auth") ||
		strings.HasPrefix(path, "/tickets")
}
