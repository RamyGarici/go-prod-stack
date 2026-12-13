package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/RamyGarici/go-prod-stack/internal/database"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCreateMonitors(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		URL  string `json:"url"`
		Freq int    `json:"freq"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.URL) == "" {
		writeError(w, http.StatusBadRequest, "invalid name or URL")
		return
	}
	if u, err := url.ParseRequestURI(req.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		writeError(w, http.StatusBadRequest, "invalid name or URL")
		return
	}
	if req.Freq <= 0 {
		req.Freq = 60
	}
	monitor, err := s.store.CreateMonitor(r.Context(), req.Name, req.URL, req.Freq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create monitor")
		return
	}
	writeJSON(w, http.StatusCreated, monitor)

}

func (s *Server) handleListMonitors(w http.ResponseWriter, r *http.Request) {
	monitors, err := s.store.GetAllMonitors(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch monitors")
		return
	}
	if monitors == nil {
		monitors = []database.Monitor{}
	}
	writeJSON(w, http.StatusOK, monitors)
}

func (s *Server) handleGetMonitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid monitor id")
		return
	}
	monitor, err := s.store.GetMonitorByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch monitor")
		return
	}
	if monitor == nil {
		writeError(w, http.StatusNotFound, "Monitor not found")
		return
	}
	writeJSON(w, http.StatusOK, monitor)

}

func (s *Server) handleUpdateMonitorActive(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid monitor id")
		return
	}
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	err = s.store.UpdateMonitorActive(r.Context(), id, req.IsActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "No monitor with this id")
			return
		}
		writeError(w, http.StatusInternalServerError, "error updating active status")
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func (s *Server) handleDeleteMonitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid monitor id")
		return
	}
	err = s.store.DeleteMonitor(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "No monitor with this id")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to delete monitor")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListIncidents(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid monitor id")
		return
	}
	incidents, err := s.store.GetIncidentsByMonitor(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch incidents")
		return
	}
	if incidents == nil {
		incidents = []database.Incident{}
	}
	writeJSON(w, http.StatusOK, incidents)
}
