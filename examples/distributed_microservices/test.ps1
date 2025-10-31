# PowerShell test script for Distributed Microservices Example
# This script tests the REST API endpoints

$BaseUrl = "http://localhost:8080"
$ErrorActionPreference = "Continue"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Floxy Distributed Microservices - API Test" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Function to pretty print JSON
function Show-Json {
    param($Response)
    $Response | ConvertFrom-Json | ConvertTo-Json -Depth 10
}

# Function to make HTTP request and display result
function Test-Endpoint {
    param(
        [string]$Method,
        [string]$Url,
        [string]$Description,
        [object]$Body = $null
    )

    Write-Host "-----------------------------------" -ForegroundColor Yellow
    Write-Host "Test: $Description" -ForegroundColor Green
    Write-Host "Method: $Method $Url" -ForegroundColor Gray

    try {
        $params = @{
            Method = $Method
            Uri = $Url
            ContentType = "application/json"
        }

        if ($Body) {
            $params.Body = ($Body | ConvertTo-Json -Compress)
            Write-Host "Body: $($params.Body)" -ForegroundColor Gray
        }

        $response = Invoke-RestMethod @params
        Write-Host "[SUCCESS]" -ForegroundColor Green
        Write-Host "Response:" -ForegroundColor Gray
        Write-Host ($response | ConvertTo-Json -Depth 10) -ForegroundColor White
        return $response
    }
    catch {
        Write-Host "[FAILED]" -ForegroundColor Red
        Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
        if ($_.ErrorDetails) {
            Write-Host "Details: $($_.ErrorDetails.Message)" -ForegroundColor Red
        }
        return $null
    }
    finally {
        Write-Host ""
    }
}

# Check if service is running
Write-Host "Checking if orchestrator is running..." -ForegroundColor Cyan
try {
    $health = Invoke-RestMethod -Uri "$BaseUrl/health" -Method Get
    Write-Host "[OK] Orchestrator is healthy" -ForegroundColor Green
    Write-Host ""
}
catch {
    Write-Host "[ERROR] Orchestrator is not running!" -ForegroundColor Red
    Write-Host "Please start the services first:" -ForegroundColor Yellow
    Write-Host "  docker-compose up" -ForegroundColor Yellow
    Write-Host ""
    exit 1
}

# Wait a moment for services to be fully ready
Write-Host "Waiting for all services to be ready..." -ForegroundColor Cyan
Start-Sleep -Seconds 2
Write-Host ""

# Test 1: Create a successful order
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "TEST 1: Create Successful Order" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
$order1 = Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order with valid data" `
    -Body @{
        user_id = "user123"
        items = @(
            @{ sku = "ITEM-001"; quantity = 2 },
            @{ sku = "ITEM-002"; quantity = 1 }
        )
        amount = 150.00
    }

if ($order1 -and $order1.instance_id) {
    $instanceId1 = $order1.instance_id
    Write-Host "Order created with instance ID: $instanceId1" -ForegroundColor Green

    # Wait for workflow to process
    Write-Host "Waiting for workflow to complete..." -ForegroundColor Cyan
    Start-Sleep -Seconds 3

    # Check order status
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId1" `
        -Description "Get order status"

    # Get order steps
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId1/steps" `
        -Description "Get order steps"
}

# Test 2: Create order with invalid user (should fail)
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "TEST 2: User Validation Failure" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
$order2 = Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order with invalid user" `
    -Body @{
        user_id = "invalid-user"
        items = @(
            @{ sku = "ITEM-001"; quantity = 1 }
        )
        amount = 50.00
    }

if ($order2 -and $order2.instance_id) {
    $instanceId2 = $order2.instance_id
    Write-Host "Order created with instance ID: $instanceId2" -ForegroundColor Green

    # Wait for workflow to process
    Write-Host "Waiting for workflow to fail..." -ForegroundColor Cyan
    Start-Sleep -Seconds 2

    # Check order status (should be failed)
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId2" `
        -Description "Get order status (should be failed)"
}

# Test 3: Create order with high amount (payment failure)
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "TEST 3: Payment Failure (Amount > 10000)" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
$order3 = Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order with amount exceeding limit" `
    -Body @{
        user_id = "user456"
        items = @(
            @{ sku = "ITEM-003"; quantity = 100 }
        )
        amount = 15000.00
    }

if ($order3 -and $order3.instance_id) {
    $instanceId3 = $order3.instance_id
    Write-Host "Order created with instance ID: $instanceId3" -ForegroundColor Green

    # Wait for workflow to process and rollback
    Write-Host "Waiting for workflow to fail and rollback..." -ForegroundColor Cyan
    Start-Sleep -Seconds 3

    # Check order status
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId3" `
        -Description "Get order status (should show rollback)"

    # Get order steps (should show compensation)
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId3/steps" `
        -Description "Get order steps (should show compensation steps)"
}

# Test 4: Create order with out-of-stock item
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "TEST 4: Inventory Out of Stock" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
$order4 = Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order with out-of-stock item" `
    -Body @{
        user_id = "user789"
        items = @(
            @{ sku = "OUT-OF-STOCK"; quantity = 1 }
        )
        amount = 50.00
    }

if ($order4 -and $order4.instance_id) {
    $instanceId4 = $order4.instance_id
    Write-Host "Order created with instance ID: $instanceId4" -ForegroundColor Green

    # Wait for workflow to process and rollback
    Write-Host "Waiting for workflow to fail and rollback..." -ForegroundColor Cyan
    Start-Sleep -Seconds 3

    # Check order status
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId4" `
        -Description "Get order status"

    # Get order steps
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId4/steps" `
        -Description "Get order steps (should show rollback)"
}

# Test 5: Cancel workflow
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "TEST 5: Cancel Workflow" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
$order5 = Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order to be cancelled" `
    -Body @{
        user_id = "user999"
        items = @(
            @{ sku = "ITEM-001"; quantity = 1 }
        )
        amount = 100.00
    }

if ($order5 -and $order5.instance_id) {
    $instanceId5 = $order5.instance_id
    Write-Host "Order created with instance ID: $instanceId5" -ForegroundColor Green

    # Wait a moment before cancelling
    Start-Sleep -Seconds 1

    # Cancel the order
    Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders/$instanceId5/cancel" `
        -Description "Cancel the order" `
        -Body @{
            reason = "User requested cancellation via test script"
        }

    # Wait for cancellation to process
    Start-Sleep -Seconds 2

    # Check final status
    Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/$instanceId5" `
        -Description "Get order status after cancellation"
}

# Test 6: Invalid requests
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "TEST 6: Invalid Requests" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# Missing user_id
Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order without user_id (should fail)" `
    -Body @{
        items = @(
            @{ sku = "ITEM-001"; quantity = 1 }
        )
        amount = 50.00
    }

# Empty items
Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order with empty items (should fail)" `
    -Body @{
        user_id = "user123"
        items = @()
        amount = 50.00
    }

# Invalid amount
Test-Endpoint -Method "POST" -Url "$BaseUrl/api/orders" `
    -Description "Create order with zero amount (should fail)" `
    -Body @{
        user_id = "user123"
        items = @(
            @{ sku = "ITEM-001"; quantity = 1 }
        )
        amount = 0
    }

# Invalid instance ID
Test-Endpoint -Method "GET" -Url "$BaseUrl/api/orders/99999" `
    -Description "Get non-existent order (should fail)"

# Summary
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Test Suite Completed!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Check the logs with:" -ForegroundColor Yellow
Write-Host "  docker-compose logs -f" -ForegroundColor White
Write-Host ""
Write-Host "To view specific service logs:" -ForegroundColor Yellow
Write-Host "  docker-compose logs -f orchestrator" -ForegroundColor White
Write-Host "  docker-compose logs -f user-service" -ForegroundColor White
Write-Host "  docker-compose logs -f payment-service" -ForegroundColor White
Write-Host "  docker-compose logs -f inventory-service" -ForegroundColor White
Write-Host ""
