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


func (s *Store) OpenIncident(ctx context.Context, monitorID int64, cause string) error{
	query := `INSERT INTO incidents (monitor_id, cause) SELECT $1, $2 WHERE NOT EXISTS (SELECT 1 FROM incidents WHERE monitor_id = $1 AND resolved_at IS NULL)`
	_, err := s.db.ExecContext(ctx, query, monitorID, cause)
	if err != nil {
		return fmt.Errorf("opening incident: %w", err)
	}
	return nil

}

func (s *Store) ResolveIncident(ctx context.Context, monitorID int64) error{
	query := `UPDATE incidents SET resolved_at = NOW() WHERE monitor_id = $1 AND resolved_at IS NULL`
	_, err := s.db.ExecContext(ctx, query, monitorID)
	if err != nil {
		return fmt.Errorf("resolving incident: %w", err)
	}
	return nil
}