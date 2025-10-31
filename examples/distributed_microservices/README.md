# Distributed Microservices Example

This example demonstrates a **distributed microservices architecture** using Floxy workflow engine with multiple independent services communicating through a shared PostgreSQL database.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                     Orchestrator Service                     │
│  - Workflow Definition & Registration                        │
│  - Gin REST API (Port 8080)                                  │
│  - Background Worker                                         │
│  - Order Completion Handler                                  │
└──────────────────┬──────────────────────────────────────────┘
                   │
                   │ Shared PostgreSQL Database
                   │
        ┌──────────┴───────────┬──────────────┬────────────────┐
        │                      │              │                │
┌───────▼────────┐  ┌─────────▼──────┐  ┌───▼──────────┐     │
│ User Service   │  │ Payment        │  │ Inventory    │     │
│                │  │ Service        │  │ Service      │     │
│ - Validate     │  │ - Process      │  │ - Reserve    │     │
│   User         │  │   Payment      │  │   Items      │     │
│ - Compensation │  │ - Refund       │  │ - Release    │     │
│   Handler      │  │   (Rollback)   │  │   (Rollback) │     │
└────────────────┘  └────────────────┘  └──────────────┘     │
                                                              │
                                                    PostgreSQL │
                                                  (Port 5432)  │
                                                              │
                                                    Shared     │
                                                    Workflow   │
                                                    State      │
                                                              │
                                                              │
                                              ┌───────────────┘
                                              │
                                              └─ floxy schema
                                                 - workflow_instances
                                                 - workflow_steps
                                                 - workflow_queue
                                                 - workflow_events
```

## Services

### 1. User Service
- **Handler**: `user-validation`
- **Responsibility**: Validate user exists and is active
- **Compensation**: `user-compensation` - Log failed attempt

### 2. Payment Service
- **Handler**: `payment-processing`
- **Responsibility**: Process payment transactions
- **Compensation**: `payment-refund` - Refund payment on failure

### 3. Inventory Service
- **Handler**: `inventory-reservation`
- **Responsibility**: Reserve inventory items
- **Compensation**: `inventory-release` - Release reserved items on failure

### 4. Orchestrator Service
- **Workflow Definition**: Defines the order processing workflow
- **REST API**: Gin-based HTTP API for triggering workflows
- **Handler**: `order-completion` - Final step to complete order
- **Worker**: Background worker to process workflow steps

## Workflow Definition

```
1. validate-user (User Service)
   └─ OnFailure: user-compensation

2. SavePoint: user-validated

3. Fork (Parallel Execution):
   ├─ process-payment (Payment Service)
   │  └─ OnFailure: payment-refund
   └─ reserve-inventory (Inventory Service)
      └─ OnFailure: inventory-release

4. Join: order-ready (Wait for both branches)

5. complete-order (Orchestrator)
```

## Prerequisites

- Docker and Docker Compose
- Go 1.24+ (for local development)

## Getting Started

### 1. Start All Services

```bash
cd examples/distributed_microservices
docker-compose up --build
```

This will start:
- PostgreSQL (port 5432)
- User Service
- Payment Service
- Inventory Service
- Orchestrator with REST API (port 8080)

### 2. Wait for Services to be Ready

Watch the logs until you see:
```
floxy-orchestrator        | [Orchestrator] Service is ready
floxy-user-service        | [User Service] Service is ready
floxy-payment-service     | [Payment Service] Service is ready
floxy-inventory-service   | [Inventory Service] Service is ready
```

## API Endpoints

### Create Order
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "items": [
      {"sku": "ITEM-001", "quantity": 2},
      {"sku": "ITEM-002", "quantity": 1}
    ],
    "amount": 150.00
  }'
```

**Response:**
```json
{
  "instance_id": 1,
  "status": "pending",
  "message": "Order workflow started successfully"
}
```

### Get Order Status
```bash
curl http://localhost:8080/api/orders/1
```

**Response:**
```json
{
  "instance_id": 1,
  "status": "completed"
}
```

### Get Order Steps
```bash
curl http://localhost:8080/api/orders/1/steps
```

**Response:**
```json
{
  "instance_id": 1,
  "steps": [
    {
      "id": 1,
      "step_name": "validate-user",
      "status": "completed",
      "handler": "user-validation"
    },
    {
      "id": 2,
      "step_name": "process-payment",
      "status": "completed",
      "handler": "payment-processing"
    },
    // ... more steps
  ]
}
```

### Cancel Order (with Rollback)
```bash
curl -X POST http://localhost:8080/api/orders/1/cancel
```

### Health Check
```bash
curl http://localhost:8080/health
```

## Automated Testing

### PowerShell Test Scripts (Windows)

Two PowerShell scripts are provided for automated testing:

#### Quick Test
```powershell
.\test-simple.ps1
```
This runs a basic smoke test:
- Health check
- Create one order
- Check order status
- View order steps

#### Comprehensive Test Suite
```powershell
.\test.ps1
```
This runs all test scenarios:
- ✅ Successful order creation
- ❌ User validation failure
- ❌ Payment failure (amount > 10000)
- ❌ Inventory out of stock
- 🚫 Order cancellation
- ❌ Invalid request validation

### Bash/cURL Testing

You can also use the cURL commands below for manual testing.

## Testing Different Scenarios

### Success Scenario
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "items": [{"sku": "ITEM-001", "quantity": 2}],
    "amount": 150.00
  }'
```
**Expected**: Workflow completes successfully

### User Validation Failure
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "invalid-user",
    "items": [{"sku": "ITEM-001", "quantity": 2}],
    "amount": 150.00
  }'
```
**Expected**: Workflow fails at user validation, compensation executed

### Payment Failure (Amount > 10000)
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user456",
    "items": [{"sku": "ITEM-001", "quantity": 100}],
    "amount": 15000.00
  }'
```
**Expected**: Payment fails, rollback to SavePoint, compensation executed

### Inventory Out of Stock
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user789",
    "items": [{"sku": "OUT-OF-STOCK", "quantity": 1}],
    "amount": 50.00
  }'
```
**Expected**: Inventory reservation fails, payment refunded, rollback executed

## Monitoring Logs

### View All Logs
```bash
docker-compose logs -f
```

### View Specific Service Logs
```bash
# Orchestrator
docker-compose logs -f orchestrator

# User Service
docker-compose logs -f user-service

# Payment Service
docker-compose logs -f payment-service

# Inventory Service
docker-compose logs -f inventory-service
```

## Key Features Demonstrated

1. **Distributed Handler Pattern**: Each service independently registers handlers with the engine through shared database
2. **Saga Pattern with Compensation**: Automatic rollback with compensation handlers on failure
3. **SavePoint**: Rollback boundary after user validation
4. **Fork/Join Pattern**: Parallel execution of payment and inventory reservation
5. **REST API**: Gin-based API for workflow orchestration
6. **Graceful Shutdown**: All services handle SIGTERM/SIGINT properly
7. **Retry Mechanisms**: Configurable retry with exponential backoff

## Clean Up

```bash
# Stop all services
docker-compose down

# Remove volumes (database data)
docker-compose down -v
```

## Local Development

To run services locally without Docker:

### 1. Start PostgreSQL
```bash
# From project root
make dev-up
```

### 2. Run Services in Separate Terminals

**Terminal 1 - Orchestrator:**
```bash
cd examples/distributed_microservices/orchestrator
go run .
```

**Terminal 2 - User Service:**
```bash
cd examples/distributed_microservices/user-service
go run .
```

**Terminal 3 - Payment Service:**
```bash
cd examples/distributed_microservices/payment-service
go run .
```

**Terminal 4 - Inventory Service:**
```bash
cd examples/distributed_microservices/inventory-service
go run .
```

## Architecture Notes

### Why Shared Database?

This example uses a **shared database approach** where:
- All services connect to the same PostgreSQL instance
- Workflow state is centralized in the `floxy` schema
- Services communicate **asynchronously** through the workflow queue
- No direct HTTP calls between services

### Benefits:
- **Simple coordination**: No need for service discovery or load balancing
- **Transactional consistency**: Database transactions ensure atomicity
- **Easy debugging**: All workflow state in one place
- **Natural queue**: Database-backed queue for step execution

### Tradeoffs:
- Services share database connection pool
- Not suitable for highly independent services with separate databases
- Requires database to be highly available

## Troubleshooting

### Services won't start
```bash
# Check if PostgreSQL is healthy
docker-compose ps

# View PostgreSQL logs
docker-compose logs postgres
```

### Port 8080 already in use
```bash
# Change port in docker-compose.yml
# Under orchestrator service:
ports:
  - "8081:8080"  # Map to different host port
```

### Database connection errors
```bash
# Restart PostgreSQL
docker-compose restart postgres

# Check database is accepting connections
docker-compose exec postgres pg_isready -U floxy
```

## Next Steps

- Explore the workflow execution by checking logs
- Try different failure scenarios
- Monitor workflow state in PostgreSQL
- Implement additional handlers for different business logic
- Add monitoring and metrics (Prometheus)
