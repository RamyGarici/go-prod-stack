package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/RamyGarici/go-prod-stack/internal/database"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type MonitorStore interface {
	CreateMonitor(ctx context.Context, name string, url string, freq int) (*database.Monitor, error)
	Ping(ctx context.Context) error
	GetIncidentsByMonitor(ctx context.Context, monitorID int64) ([]database.Incident, error)
	GetMonitorByID(ctx context.Context, id int64) (*database.Monitor, error)
	UpdateMonitorActive(ctx context.Context, id int64, isActive bool) error
	GetAllMonitors(ctx context.Context) ([]database.Monitor, error)
	DeleteMonitor(ctx context.Context, id int64) error
}

type Server struct {
	store MonitorStore
}

func NewServer(store MonitorStore) *Server {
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
	mux.Handle("GET /metrics", promhttp.Handler())
	return metricsMiddleware(mux)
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
