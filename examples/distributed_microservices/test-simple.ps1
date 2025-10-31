# Simple PowerShell test script for quick testing
# Run this after starting docker-compose up

$BaseUrl = "http://localhost:8080"

Write-Host "Testing Floxy Distributed Microservices..." -ForegroundColor Cyan
Write-Host ""

# Health check
Write-Host "1. Health Check..." -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$BaseUrl/health" -Method Get
    Write-Host "   Success - Service is healthy" -ForegroundColor Green
    Write-Host "   Response: $($health | ConvertTo-Json -Compress)" -ForegroundColor Gray
} catch {
    Write-Host "   Failed - Service not available. Did you run 'docker-compose up'?" -ForegroundColor Red
    exit 1
}
Write-Host ""

# Create order
Write-Host "2. Creating Order..." -ForegroundColor Yellow
$orderBody = @{
    user_id = "test-user"
    items = @(
        @{ sku = "ITEM-001"; quantity = 2 }
        @{ sku = "ITEM-002"; quantity = 1 }
    )
    amount = 150.00
} | ConvertTo-Json

try {
    $order = Invoke-RestMethod -Uri "$BaseUrl/api/orders" -Method Post -Body $orderBody -ContentType "application/json"
    $instanceId = $order.instance_id
    Write-Host "   Success - Order created with ID: $instanceId" -ForegroundColor Green
    Write-Host "   Response: $($order | ConvertTo-Json -Compress)" -ForegroundColor Gray
} catch {
    Write-Host "   Failed to create order" -ForegroundColor Red
    Write-Host "   Error: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
Write-Host ""

# Wait for processing
Write-Host "3. Waiting for workflow to complete (3 seconds)..." -ForegroundColor Yellow
Start-Sleep -Seconds 3
Write-Host "   Done waiting" -ForegroundColor Green
Write-Host ""

# Get order status
Write-Host "4. Getting Order Status..." -ForegroundColor Yellow
try {
    $status = Invoke-RestMethod -Uri "$BaseUrl/api/orders/$instanceId" -Method Get
    Write-Host "   Success - Order Status: $($status.status)" -ForegroundColor Green
    Write-Host "   Response: $($status | ConvertTo-Json -Compress)" -ForegroundColor Gray
} catch {
    Write-Host "   Failed to get status" -ForegroundColor Red
}
Write-Host ""

# Get order steps
Write-Host "5. Getting Order Steps..." -ForegroundColor Yellow
try {
    $steps = Invoke-RestMethod -Uri "$BaseUrl/api/orders/$instanceId/steps" -Method Get
    Write-Host "   Success - Retrieved $($steps.steps.Count) steps" -ForegroundColor Green
    Write-Host "   Steps:" -ForegroundColor Gray
    foreach ($step in $steps.steps) {
        Write-Host "      - $($step.step_name): $($step.status)" -ForegroundColor White
    }
} catch {
    Write-Host "   Failed to get steps" -ForegroundColor Red
}
Write-Host ""

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Test completed successfully!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "To run comprehensive tests: .\test.ps1" -ForegroundColor Yellow
Write-Host "To view logs: docker-compose logs -f" -ForegroundColor Yellow
Write-Host ""
