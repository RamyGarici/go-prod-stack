package database

import (
	"context"
	"database/sql"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}

}

func (s *Store) Ping(ctx context.Context) error {
    return s.db.PingContext(ctx)
}