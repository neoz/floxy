package main

import (
	"fmt"
	"time"

	"github.com/rom8726/floxy"
)

// DefineOrderWorkflow creates the distributed order processing workflow
func DefineOrderWorkflow() (*floxy.WorkflowDefinition, error) {
	workflow, err := floxy.NewBuilder("distributed-order", 1).
		// Step 1: Validate user (handled by user-service)
		Step("validate-user", "user-validation",
			floxy.WithStepMaxRetries(2),
			floxy.WithStepRetryDelay(1*time.Second),
		).
		OnFailure("user-compensation", "user-compensation").

		// SavePoint after user validation
		SavePoint("user-validated").

		// Step 2: Fork - Process payment and reserve inventory in parallel
		Fork("process-order",
			// Branch 1: Payment processing (handled by payment-service)
			func(payment *floxy.Builder) {
				payment.Step("process-payment", "payment-processing",
					floxy.WithStepMaxRetries(3),
					floxy.WithStepRetryDelay(2*time.Second),
					floxy.WithStepRetryStrategy(floxy.RetryStrategyExponential),
				).
					OnFailure("refund-payment", "payment-refund")
			},
			// Branch 2: Inventory reservation (handled by inventory-service)
			func(inventory *floxy.Builder) {
				inventory.Step("reserve-inventory", "inventory-reservation",
					floxy.WithStepMaxRetries(3),
					floxy.WithStepRetryDelay(1*time.Second),
				).
					OnFailure("release-inventory", "inventory-release")
			},
		).

		// Step 3: Join - Wait for both payment and inventory
		JoinStep("order-ready", []string{"process-payment", "reserve-inventory"}, floxy.JoinStrategyAll).

		// Step 4: Complete order (handled by orchestrator)
		Then("complete-order", "order-completion",
			floxy.WithStepMaxRetries(2),
		).
		Build()

	if err != nil {
		return nil, fmt.Errorf("failed to build workflow: %w", err)
	}

	return workflow, nil
}
