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

// InventoryHandler reserves inventory for order items
type InventoryHandler struct{}

func (h *InventoryHandler) Name() string {
	return "inventory-reservation"
}

func (h *InventoryHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	var data map[string]any
	if err := json.Unmarshal(input, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal input: %w", err)
	}

	// Extract order information
	orderData, ok := data["order"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("order data not found in input")
	}

	itemsRaw, ok := orderData["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("items not found in order data")
	}

	// Convert items to proper structure
	var items []shared.OrderItem
	for _, itemRaw := range itemsRaw {
		itemMap, ok := itemRaw.(map[string]any)
		if !ok {
			continue
		}
		sku, _ := itemMap["sku"].(string)
		quantity := int(itemMap["quantity"].(float64))
		items = append(items, shared.OrderItem{
			SKU:      sku,
			Quantity: quantity,
		})
	}

	log.Printf("[Inventory Service] Reserving inventory for %d items", len(items))

	// Simulate inventory check delay
	time.Sleep(80 * time.Millisecond)

	// Simulate out of stock scenario for specific SKU
	for _, item := range items {
		if item.SKU == "OUT-OF-STOCK" {
			log.Printf("[Inventory Service] Item %s is out of stock", item.SKU)
			return nil, fmt.Errorf("item %s is out of stock", item.SKU)
		}
	}

	// Generate reservation ID
	reservationID := fmt.Sprintf("RES_%d", time.Now().UnixNano())

	inventoryResult := shared.InventoryResult{
		ReservationID: reservationID,
		Items:         items,
		Status:        "reserved",
	}

	log.Printf("[Inventory Service] Inventory reserved successfully: %s", reservationID)

	// Preserve all data and add inventory result
	result := map[string]any{
		"inventory": inventoryResult,
		"payment":   data["payment"],
		"user":      data["user"],
		"order":     orderData,
	}

	return json.Marshal(result)
}

// InventoryReleaseHandler releases reserved inventory (compensation)
type InventoryReleaseHandler struct{}

func (h *InventoryReleaseHandler) Name() string {
	return "inventory-release"
}

func (h *InventoryReleaseHandler) Execute(ctx context.Context, stepCtx floxy.StepContext, input json.RawMessage) (json.RawMessage, error) {
	var data map[string]any
	if err := json.Unmarshal(input, &data); err != nil {
		log.Printf("[Inventory Service] Release: failed to unmarshal input, skipping: %v", err)
		return json.Marshal(map[string]any{"status": "skipped"})
	}

	// Try to get inventory information
	inventoryData, ok := data["inventory"].(map[string]any)
	if !ok {
		log.Printf("[Inventory Service] Release: no inventory data found, nothing to release")
		return json.Marshal(map[string]any{"status": "skipped"})
	}

	reservationID, _ := inventoryData["reservation_id"].(string)

	log.Printf("[Inventory Service] Releasing inventory reservation: %s", reservationID)

	// Simulate release processing
	time.Sleep(30 * time.Millisecond)

	log.Printf("[Inventory Service] Inventory released successfully: %s", reservationID)

	result := map[string]any{
		"status":         "released",
		"reservation_id": reservationID,
	}

	return json.Marshal(result)
}
