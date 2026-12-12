package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Monitor struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Freq      int       `json:"freq"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) CreateMonitor(ctx context.Context, name string, url string, freq int) (*Monitor, error) {
	query := `INSERT INTO monitors (name, url, freq) VALUES ($1, $2, $3) RETURNING id, name, url, freq, is_active, created_at`
	var m Monitor
	err := s.db.QueryRowContext(ctx, query, name, url, freq).Scan(&m.ID, &m.Name, &m.URL, &m.Freq, &m.IsActive, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("creating monitor: %w", err)

	}
	return &m, nil

}

func (s *Store) GetAllMonitors(ctx context.Context) ([]Monitor, error) {
	monitors := []Monitor{}
	query := `SELECT id, name, url, freq, is_active, created_at FROM monitors ORDER BY id ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("getting all monitors: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m Monitor
		if err := rows.Scan(&m.ID, &m.Name, &m.URL, &m.Freq, &m.IsActive, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning monitor: %w", err)
		}
		monitors = append(monitors, m)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("getting all monitors: %w", err)
	}
	return monitors, nil
}

func (s *Store) GetActiveMonitors(ctx context.Context) ([]Monitor, error) {
	monitors := []Monitor{}
	query := `SELECT id, name, url, freq, is_active, created_at FROM monitors WHERE is_active=TRUE ORDER BY id ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("getting active monitors: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m Monitor
		if err := rows.Scan(&m.ID, &m.Name, &m.URL, &m.Freq, &m.IsActive, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning monitor: %w", err)
		}
		monitors = append(monitors, m)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("getting active monitors: %w", err)
	}
	return monitors, nil
}

func (s *Store) GetMonitorByID(ctx context.Context, id int64) (*Monitor, error) {
	var m Monitor
	query := `SELECT id, name, url, freq, is_active, created_at FROM monitors WHERE id=$1`
	err := s.db.QueryRowContext(ctx, query, id).Scan(&m.ID, &m.Name, &m.URL, &m.Freq, &m.IsActive, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("getting monitor by id: %w", err)
	}
	return &m, nil
}

func (s *Store) UpdateMonitorActive(ctx context.Context, id int64, isActive bool) error {
	query := `UPDATE monitors SET is_active = $1 WHERE id = $2`
	res, err := s.db.ExecContext(ctx, query, isActive, id)
	if err != nil {
		return fmt.Errorf("updating monitor active status: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {

		return fmt.Errorf("updating monitor active status: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
func (s *Store) DeleteMonitor(ctx context.Context, id int64) error {
	query := `DELETE FROM monitors WHERE id=$1`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Deleting monitor: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {

		return fmt.Errorf("Deleting monitor: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
