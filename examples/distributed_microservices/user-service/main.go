package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rom8726/floxy"
)

func main() {
	ctx := context.Background()

	// Get database URL from environment or use default
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://floxy:password@localhost:5432/floxy?sslmode=disable"
	}

	log.Printf("[User Service] Connecting to database: %s", dbURL)

	// Connect to PostgreSQL
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("[User Service] Failed to create connection pool: %v", err)
	}
	defer pool.Close()

	// Test database connection
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("[User Service] Failed to ping database: %v", err)
	}

	log.Println("[User Service] Database connection established")

	// Create engine
	engine := floxy.NewEngine(pool)
	defer engine.Shutdown()

	// Register handlers
	engine.RegisterHandler(&UserValidationHandler{})
	engine.RegisterHandler(&UserCompensationHandler{})

	log.Println("[User Service] Handlers registered successfully")

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Worker loop
	workerCtx, cancelWorker := context.WithCancel(ctx)
	defer cancelWorker()

	go func() {
		log.Println("[User Service] Worker started, waiting for tasks...")
		for {
			select {
			case <-workerCtx.Done():
				log.Println("[User Service] Worker stopped")
				return
			default:
				empty, err := engine.ExecuteNext(workerCtx, "user-service-worker")
				if err != nil {
					log.Printf("[User Service] Error executing task: %v", err)
					time.Sleep(1 * time.Second)
					continue
				}
				if empty {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
	}()

	log.Println("[User Service] Service is ready")

	// Wait for shutdown signal
	<-sigChan
	log.Println("[User Service] Shutting down gracefully...")
	cancelWorker()
	time.Sleep(500 * time.Millisecond)
	log.Println("[User Service] Service stopped")
}
