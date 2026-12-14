package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/RamyGarici/go-prod-stack/internal/database"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type mockStore struct {
	monitors  map[int64]database.Monitor
	incidents map[int64][]database.Incident
	nextID    int64
	pingErr   error
	mu        sync.Mutex
}

func newmockStore() *mockStore {
	return &mockStore{
		monitors:  make(map[int64]database.Monitor),
		incidents: make(map[int64][]database.Incident),
	}
}

func (m *mockStore) Ping(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pingErr
}

func (m *mockStore) CreateMonitor(ctx context.Context, name string, url string, freq int) (*database.Monitor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mon := database.Monitor{Name: name, URL: url, Freq: freq, IsActive: true}
	m.nextID++
	mon.ID = m.nextID
	m.monitors[m.nextID] = mon
	return &mon, nil
}

func (m *mockStore) GetAllMonitors(ctx context.Context) ([]database.Monitor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tmp := make([]database.Monitor, 0, len(m.monitors))
	for _, mon := range m.monitors {
		tmp = append(tmp, mon)
	}
	return tmp, nil

}

func (m *mockStore) GetMonitorByID(ctx context.Context, id int64) (*database.Monitor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mon, ok := m.monitors[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return &mon, nil

}
func (m *mockStore) UpdateMonitorActive(ctx context.Context, id int64, isActive bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	mon, ok := m.monitors[id]
	if !ok {
		return sql.ErrNoRows
	}
	mon.IsActive = isActive
	m.monitors[id] = mon
	return nil
}
func (m *mockStore) DeleteMonitor(ctx context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.monitors[id]
	if !ok {
		return sql.ErrNoRows
	}
	delete(m.monitors, id)
	return nil
}
func (m *mockStore) GetIncidentsByMonitor(ctx context.Context, monitorID int64) ([]database.Incident, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	inc := m.incidents[monitorID]
	if inc == nil {
		return []database.Incident{}, nil
	}
	return inc, nil
}

func TestHealthHandler(t *testing.T) {
	store := newmockStore()
	srv := NewServer(store)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d (body: %s)", http.StatusOK, rec.Code, rec.Body.String())
	}
	store.pingErr = errors.New("db down")
	req = httptest.NewRequest(http.MethodGet, "/health", nil)
	rec = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status %d, got %d (body: %s)", http.StatusServiceUnavailable, rec.Code, rec.Body.String())
	}
}

func TestCreateMonitor(t *testing.T) {
	store := newmockStore()
	srv := NewServer(store)
	body := []byte(`{"name":"Google","url":"https://google.com","freq":60}`)
	req := httptest.NewRequest(http.MethodPost, "/monitors", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	var created database.Monitor
	err := json.NewDecoder(rec.Body).Decode(&created)
	if err != nil {
		t.Fatalf("failed to decode response body: %v (raw: %s)", err, rec.Body.String())
	}
	if created.ID != 1 || created.Name != "Google" {
		t.Errorf("got monitor {ID: %d, Name: %q}, want {ID: 1, Name: \"Google\"}", created.ID, created.Name)
	}
	body = []byte(`{"name":"","url":""}`)
	req = httptest.NewRequest(http.MethodPost, "/monitors", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

}

func TestGetMonitors(t *testing.T) {
	store := newmockStore()
	srv := NewServer(store)
	store.CreateMonitor(context.Background(), "GitHub", "https://github.com", 30)
	req := httptest.NewRequest(http.MethodGet, "/monitors", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	var monitors []database.Monitor
	err := json.NewDecoder(rec.Body).Decode(&monitors)
	if err != nil {
		t.Fatalf("failed to decode response body: %v (raw: %s)", err, rec.Body.String())
	}
	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
	if monitors[0].Name != "GitHub" {
		t.Errorf("expected monitor name %q, got %q", "GitHub", monitors[0].Name)
	}

}

func TestUpdateMonitorActive(t *testing.T) {
	store := newmockStore()
	srv := NewServer(store)
	store.CreateMonitor(context.Background(), "GitHub", "https://github.com", 30)

	// Cas 1 : mise à jour valide (vérifie la méthode PATCH/PUT, le champ JSON is_active/active et le code 200/204 selon ton handlers.go)
	body := []byte(`{"is_active":false}`)
	req := httptest.NewRequest(http.MethodPatch, "/monitors/1", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d (body: %s)", http.StatusOK, rec.Code, rec.Body.String())
	}

	mon, err := store.GetMonitorByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("failed to fetch updated monitor: %v", err)
	}
	if mon.IsActive {
		t.Errorf("expected monitor IsActive to be false, got true")
	}

	// Cas 2 : ID inexistant -> 404 Not Found
	req = httptest.NewRequest(http.MethodPatch, "/monitors/999", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeleteMonitor(t *testing.T) {
	store := newmockStore()
	srv := NewServer(store)
	store.CreateMonitor(context.Background(), "GitHub", "https://github.com", 30)

	req := httptest.NewRequest(http.MethodDelete, "/monitors/1", nil)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d (body: %s)", http.StatusNoContent, rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, "/monitors/1", nil)
	rec = httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
