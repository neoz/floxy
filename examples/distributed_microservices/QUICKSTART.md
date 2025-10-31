# Quick Start Guide

Get the distributed microservices example running in 3 minutes!

## Prerequisites

- Docker Desktop (Windows)
- PowerShell (pre-installed on Windows)

## Steps

### 1. Start Services

Open PowerShell in this directory and run:

```powershell
docker-compose up --build
```

Wait for all services to start. You should see:
```
floxy-orchestrator        | [Orchestrator] Service is ready
floxy-user-service        | [User Service] Service is ready
floxy-payment-service     | [Payment Service] Service is ready
floxy-inventory-service   | [Inventory Service] Service is ready
```

### 2. Run Tests

Open a **new PowerShell window** in the same directory and run:

```powershell
.\test-simple.ps1
```

You should see:
```
Testing Floxy Distributed Microservices...

1. Health Check...
   ✓ Service is healthy

2. Creating Order...
   ✓ Order created with ID: 1

3. Waiting for workflow to complete (3 seconds)...
   ✓ Done waiting

4. Getting Order Status...
   ✓ Order Status: completed

5. Getting Order Steps...
   ✓ Retrieved 6 steps
```

### 3. View Service Logs

In the first PowerShell window (where docker-compose is running), you'll see logs from all services showing the workflow execution.

### 4. Run Full Test Suite (Optional)

To test all scenarios including failures and rollbacks:

```powershell
.\test.ps1
```

This will test:
- ✅ Successful order
- ❌ User validation failure
- ❌ Payment failure with compensation
- ❌ Out of stock with rollback
- 🚫 Order cancellation
- ❌ Invalid requests

### 5. Stop Services

In the docker-compose window, press `Ctrl+C`, then:

```powershell
docker-compose down
```

To also remove volumes:
```powershell
docker-compose down -v
```

## What's Happening?

1. **User Service** validates the user
2. **Payment Service** and **Inventory Service** run in parallel
3. **Orchestrator** coordinates everything via REST API
4. All services communicate through shared PostgreSQL database

## Next Steps

- Read [README.md](README.md) for detailed documentation
- Check the code in each service directory
- Modify handlers to test different scenarios
- View workflow state in PostgreSQL

## Troubleshooting

### Port 8080 already in use
Edit `docker-compose.yml` and change:
```yaml
ports:
  - "8081:8080"  # Use port 8081 instead
```

### Services won't start
```powershell
# Clean up and try again
docker-compose down -v
docker-compose up --build
```

### Can't connect to API
Make sure all services show "Service is ready" in the logs before running tests.
