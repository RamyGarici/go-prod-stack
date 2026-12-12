package database

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/RamyGarici/go-prod-stack/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"time"
)

func ConnectAndMigrate(ctx context.Context, dbURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = db.PingContext(pingCtx)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("pinging database: %w", err)
	}
	goose.SetBaseFS(migrations.FS)
	err = goose.SetDialect("postgres")
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("setting goose dialect: %w", err)
	}
	err = goose.Up(db, ".")
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("running database migrations: %w", err)
	}
	return db, nil

}
