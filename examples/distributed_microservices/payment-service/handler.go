package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/rom8726/floxy"
	"github.com/rom8726/floxy/examples/distributed_microservices/shared"
)

// PaymentHandler processes payment transactions
type PaymentHandler struct{}

func (h *PaymentHandler) Name() string {
	return "payment-processing"
}

func (h *PaymentHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	var data map[string]any
	if err := json.Unmarshal(input, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal input: %w", err)
	}

	// Extract order and user information from previous step
	orderData, ok := data["order"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("order data not found in input")
	}

	userData, ok := data["user"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("user data not found in input")
	}

	amount, ok := orderData["amount"].(float64)
	if !ok {
		return nil, fmt.Errorf("amount not found in order data")
	}

	userID, ok := userData["id"].(string)
	if !ok {
		return nil, fmt.Errorf("user ID not found in user data")
	}

	log.Printf("[Payment Service] Processing payment for user %s, amount: %.2f", userID, amount)

	// Simulate payment processing delay
	time.Sleep(100 * time.Millisecond)

	// Simulate payment failure for testing
	if amount > 10000 {
		log.Printf("[Payment Service] Payment declined: amount exceeds limit")
		return nil, fmt.Errorf("payment declined: amount %.2f exceeds limit", amount)
	}

	// Generate transaction ID
	transactionID := fmt.Sprintf("TXN_%d_%s", time.Now().UnixNano(), userID)

	paymentResult := shared.PaymentResult{
		TransactionID: transactionID,
		Amount:        amount,
		UserID:        userID,
		Status:        "completed",
	}

	log.Printf("[Payment Service] Payment processed successfully: %s", transactionID)

	result := map[string]any{
		"payment": paymentResult,
		"user":    userData,
		"order":   orderData,
	}

	return json.Marshal(result)
}

// PaymentRefundHandler handles payment refunds (compensation)
type PaymentRefundHandler struct{}

func (h *PaymentRefundHandler) Name() string {
	return "payment-refund"
}

func (h *PaymentRefundHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	var data map[string]any
	if err := json.Unmarshal(input, &data); err != nil {
		log.Printf("[Payment Service] Refund: failed to unmarshal input, skipping: %v", err)
		return json.Marshal(map[string]any{"status": "skipped"})
	}

	// Try to get payment information
	paymentData, ok := data["payment"].(map[string]any)
	if !ok {
		log.Printf("[Payment Service] Refund: no payment data found, nothing to refund")
		return json.Marshal(map[string]any{"status": "skipped"})
	}

	transactionID, _ := paymentData["transaction_id"].(string)
	amount, _ := paymentData["amount"].(float64)

	log.Printf("[Payment Service] Executing refund for transaction: %s, amount: %.2f", transactionID, amount)

	// Simulate refund processing
	time.Sleep(50 * time.Millisecond)

	refundID := fmt.Sprintf("REFUND_%d", time.Now().UnixNano())

	log.Printf("[Payment Service] Refund completed: %s for transaction %s", refundID, transactionID)

	result := map[string]any{
		"status":         "refunded",
		"refund_id":      refundID,
		"transaction_id": transactionID,
		"amount":         amount,
	}

	return json.Marshal(result)
}
