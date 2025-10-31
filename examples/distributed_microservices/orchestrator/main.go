package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rom8726/floxy"
)

// OrderCompletionHandler completes the order after payment and inventory are ready
type OrderCompletionHandler struct{}

func (h *OrderCompletionHandler) Name() string {
	return "order-completion"
}

func (h *OrderCompletionHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	var data map[string]any
	if err := json.Unmarshal(input, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal input: %w", err)
	}

	log.Printf("[Orchestrator] Completing order for instance: %d", stepCtx.InstanceID())

	// Extract all information
	paymentData, _ := data["payment"].(map[string]any)
	inventoryData, _ := data["inventory"].(map[string]any)
	userData, _ := data["user"].(map[string]any)

	transactionID, _ := paymentData["transaction_id"].(string)
	reservationID, _ := inventoryData["reservation_id"].(string)
	userID, _ := userData["id"].(string)

	log.Printf("[Orchestrator] Order completed successfully:")
	log.Printf("  - User: %s", userID)
	log.Printf("  - Transaction: %s", transactionID)
	log.Printf("  - Reservation: %s", reservationID)

	result := map[string]any{
		"status":          "completed",
		"transaction_id":  transactionID,
		"reservation_id":  reservationID,
		"user_id":         userID,
		"completion_time": time.Now().Unix(),
	}

	return json.Marshal(result)
}

func main() {
	ctx := context.Background()

	// Get database URL from environment or use default
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://floxy:password@localhost:5432/floxy?sslmode=disable"
	}

	log.Printf("[Orchestrator] Connecting to database: %s", dbURL)

	// Connect to PostgreSQL
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("[Orchestrator] Failed to create connection pool: %v", err)
	}
	defer pool.Close()

	// Test database connection
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("[Orchestrator] Failed to ping database: %v", err)
	}

	log.Println("[Orchestrator] Database connection established")

	// Run migrations
	if err := floxy.RunMigrations(ctx, pool); err != nil {
		log.Fatalf("[Orchestrator] Failed to run migrations: %v", err)
	}

	log.Println("[Orchestrator] Database migrations completed")

	// Create engine
	engine := floxy.NewEngine(pool)
	defer engine.Shutdown()

	// Register local handler (order completion)
	engine.RegisterHandler(&OrderCompletionHandler{})

	log.Println("[Orchestrator] Local handlers registered")

	// Define and register workflow
	workflow, err := DefineOrderWorkflow()
	if err != nil {
		log.Fatalf("[Orchestrator] Failed to define workflow: %v", err)
	}

	if err := engine.RegisterWorkflow(ctx, workflow); err != nil {
		log.Fatalf("[Orchestrator] Failed to register workflow: %v", err)
	}

	log.Println("[Orchestrator] Workflow registered successfully")

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start background worker
	workerCtx, cancelWorker := context.WithCancel(ctx)
	defer cancelWorker()

	go func() {
		log.Println("[Orchestrator] Worker started, waiting for tasks...")
		for {
			select {
			case <-workerCtx.Done():
				log.Println("[Orchestrator] Worker stopped")
				return
			default:
				empty, err := engine.ExecuteNext(workerCtx, "orchestrator-worker")
				if err != nil {
					log.Printf("[Orchestrator] Error executing task: %v", err)
					time.Sleep(1 * time.Second)
					continue
				}
				if empty {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
	}()

	// Setup and start Gin API server
	api := NewOrderAPI(engine)
	router := SetupRouter(api)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start HTTP server in a goroutine
	serverAddr := fmt.Sprintf(":%s", port)
	go func() {
		log.Printf("[Orchestrator] Starting HTTP server on %s", serverAddr)
		if err := router.Run(serverAddr); err != nil {
			log.Printf("[Orchestrator] HTTP server error: %v", err)
		}
	}()

	log.Println("[Orchestrator] Service is ready")
	log.Printf("[Orchestrator] API available at http://localhost:%s", port)

	// Wait for shutdown signal
	<-sigChan
	log.Println("[Orchestrator] Shutting down gracefully...")
	cancelWorker()
	time.Sleep(500 * time.Millisecond)
	log.Println("[Orchestrator] Service stopped")
}
