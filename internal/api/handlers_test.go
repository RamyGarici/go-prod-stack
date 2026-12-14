package api

import (
	"context"
	"sync"

	"github.com/RamyGarici/go-prod-stack/internal/database"
)



type mockStore struct{
	monitors map[int64]database.Monitor
	incidents map[int64][]database.Incident
	nextID int64
	pingErr error
	mu sync.Mutex
}

func newmockStore() *mockStore {
   return &mockStore{
		monitors:make(map[int64]database.Monitor),
		incidents:make(map[int64][]database.Incident),
	}
}

func (m *mockStore) Ping(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pingErr
}

func (m *mockStore) CreateMonitor(ctx context.Context,name string, url string, freq int) (*database.Monitor, error){
	m.mu.Lock()
	defer m.mu.Unlock()
    mon:=database.Monitor{Name:name,URL: url,Freq: freq, IsActive: true}
	m.nextID++
	mon.ID = m.nextID
	m.monitors[m.nextID] = mon
	return &mon, nil
}