package database

import (
	"context"
	"fmt"
	"time"
)

type Incident struct {
	ID         int64      `json:"id"`
	MonitorID  int64      `json:"monitor_id"`
	StartedAt  time.Time  `json:"started_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
	Cause      string     `json:"cause"`
}

func (s *Store) OpenIncident(ctx context.Context, monitorID int64, cause string) error {
	query := `INSERT INTO incidents (monitor_id, cause) SELECT $1, $2 WHERE NOT EXISTS (SELECT 1 FROM incidents WHERE monitor_id = $1 AND resolved_at IS NULL)`
	_, err := s.db.ExecContext(ctx, query, monitorID, cause)
	if err != nil {
		return fmt.Errorf("opening incident: %w", err)
	}
	return nil

}

func (s *Store) ResolveIncident(ctx context.Context, monitorID int64) error {
	query := `UPDATE incidents SET resolved_at = NOW() WHERE monitor_id = $1 AND resolved_at IS NULL`
	_, err := s.db.ExecContext(ctx, query, monitorID)
	if err != nil {
		return fmt.Errorf("resolving incident: %w", err)
	}
	return nil
}

func (s *Store) GetIncidentsByMonitor(ctx context.Context, monitorID int64) ([]Incident, error) {
	incidents := []Incident{}
	query := `SELECT id, monitor_id, started_at, resolved_at, cause FROM incidents WHERE monitor_id = $1 ORDER BY started_at DESC`
	rows, err := s.db.QueryContext(ctx, query, monitorID)
	if err != nil {
		return nil, fmt.Errorf("getting incidents by monitor %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var i Incident
		err = rows.Scan(&i.ID, &i.MonitorID, &i.StartedAt, &i.ResolvedAt, &i.Cause)
		if err != nil {
			return nil, fmt.Errorf("getting incidents by monitor %w", err)
		}
		incidents = append(incidents, i)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("getting incidents by monitor %w", err)
	}
	return incidents, nil

}
