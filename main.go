package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"callgate/internal/config"
	"callgate/internal/handler"
	"callgate/internal/service"
	"callgate/pkg/auth"
	"callgate/pkg/turn"
)

type TokenRequest struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	TenantID string `json:"tenantId"`
}

func main() {
	cfg := config.Load()

	// Initialize services
	callMgr := service.NewCallManager()
	pushSvc := service.NewPushService(cfg)
	authSvc := auth.NewService(cfg)
	turnSvc := turn.NewService(cfg)

	// Initialize hub with dependencies
	hub := handler.NewHub(callMgr, pushSvc, authSvc)

	mux := http.NewServeMux()

	// API routes with CORS
	mux.Handle("/api/token", withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req TokenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		token, err := authSvc.GenerateToken(req.UserID, req.Username, req.TenantID)
		if err != nil {
			http.Error(w, "failed to generate token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})))

	mux.Handle("/api/turn/credentials", withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		userID := r.URL.Query().Get("userId")
		if userID == "" {
			http.Error(w, "userId required", http.StatusBadRequest)
			return
		}

		creds, err := turnSvc.GenerateCredentials(userID)
		if err != nil {
			http.Error(w, "failed to generate credentials", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(creds)
	})))

	mux.Handle("/health", withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})))

	// WebSocket route (CORS handled in upgrader)
	mux.Handle("/ws", http.HandlerFunc(hub.HandleWebSocket))

	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.Port
	}

	log.Printf("Starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

// withCORS добавляет CORS заголовки для API endpoints
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
