package main

import (
	"context"
	"errors"
	"flag"
	"github.com/RamyGarici/go-prod-stack/internal/api"
	"github.com/RamyGarici/go-prod-stack/internal/database"
	"github.com/RamyGarici/go-prod-stack/internal/worker"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	check := flag.Bool("healthcheck", false, "Check API's health")
	flag.Parse()
	if *check {
		client := &http.Client{Timeout: 2 * time.Second}
		resp, err := client.Get("http://127.0.0.1:8080/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		resp.Body.Close()
		os.Exit(0)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.ConnectAndMigrate(ctx, dbURL)
	if err != nil {
		log.Fatalf("database initialization failed: %v", err)
	}
	store := database.NewStore(db)
	pool := worker.NewPool(store, 5, 10*time.Second)
	go pool.Start(ctx)
	apiServer := api.NewServer(store)

	log.Println("Listening on :8080...")
	srv := &http.Server{Addr: ":8080", Handler: apiServer.Routes(), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	if err := db.Close(); err != nil {
		log.Printf("error closing database: %v", err)
	}

	log.Println("Shutdown complete")

}
