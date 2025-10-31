package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/rom8726/floxy"
	"github.com/rom8726/floxy/examples/distributed_microservices/shared"
)

// UserValidationHandler validates user information
type UserValidationHandler struct{}

func (h *UserValidationHandler) Name() string {
	return "user-validation"
}

func (h *UserValidationHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	var orderReq shared.OrderRequest
	if err := json.Unmarshal(input, &orderReq); err != nil {
		return nil, fmt.Errorf("failed to unmarshal order request: %w", err)
	}

	log.Printf("[User Service] Validating user: %s", orderReq.UserID)

	// Simulate user validation logic
	user := shared.User{
		ID:      orderReq.UserID,
		Name:    fmt.Sprintf("User %s", orderReq.UserID),
		Email:   fmt.Sprintf("%s@example.com", orderReq.UserID),
		Active:  true,
		Premium: false,
	}

	// Simulate validation failure for specific test case
	if orderReq.UserID == "invalid-user" {
		log.Printf("[User Service] User validation failed: user not found")
		return nil, fmt.Errorf("user %s not found or inactive", orderReq.UserID)
	}

	if !user.Active {
		log.Printf("[User Service] User validation failed: user inactive")
		return nil, fmt.Errorf("user %s is not active", orderReq.UserID)
	}

	log.Printf("[User Service] User validated successfully: %s (%s)", user.Name, user.Email)

	result := map[string]any{
		"user":  user,
		"order": orderReq,
	}

	return json.Marshal(result)
}

// UserCompensationHandler handles user-related compensation
type UserCompensationHandler struct{}

func (h *UserCompensationHandler) Name() string {
	return "user-compensation"
}

func (h *UserCompensationHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	log.Printf("[User Service] Executing user compensation (marking user interaction as failed)")

	// In a real scenario, you might:
	// - Log failed order attempt
	// - Update user statistics
	// - Send notification to user about failed order

	result := map[string]any{
		"status":  "compensated",
		"service": "user-service",
	}

	return json.Marshal(result)
}
