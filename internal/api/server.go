package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/RamyGarici/go-prod-stack/internal/database"
)

type Server struct {
	store *database.Store
}

func NewServer(store *database.Store) *Server {
	return &Server{store: store}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /monitors", s.handleCreateMonitors)
	mux.HandleFunc("GET /monitors", s.handleListMonitors)
	mux.HandleFunc("GET /monitors/{id}", s.handleGetMonitor)
	mux.HandleFunc("PATCH /monitors/{id}", s.handleUpdateMonitorActive)
	mux.HandleFunc("DELETE /monitors/{id}", s.handleDeleteMonitor)
	mux.HandleFunc("GET /monitors/{id}/incidents", s.handleListIncidents)
	return mux
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
