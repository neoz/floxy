package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rom8726/floxy"
	"github.com/rom8726/floxy/examples/distributed_microservices/shared"
)

// OrderAPI handles HTTP API requests for order workflow
type OrderAPI struct {
	engine *floxy.Engine
}

// NewOrderAPI creates a new OrderAPI instance
func NewOrderAPI(engine *floxy.Engine) *OrderAPI {
	return &OrderAPI{engine: engine}
}

// CreateOrder handles POST /api/orders
func (api *OrderAPI) CreateOrder(c *gin.Context) {
	var req shared.OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	// Validate request
	if req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "user_id is required",
		})
		return
	}

	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "at least one item is required",
		})
		return
	}

	if req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "amount must be greater than 0",
		})
		return
	}

	// Marshal order request
	input, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to marshal request",
			"details": err.Error(),
		})
		return
	}

	// Start workflow
	instanceID, err := api.engine.Start(c.Request.Context(), "distributed-order-v1", input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to start workflow",
			"details": err.Error(),
		})
		return
	}

	response := shared.OrderResponse{
		InstanceID: instanceID,
		Status:     "pending",
		Message:    "Order workflow started successfully",
	}

	c.JSON(http.StatusCreated, response)
}

// GetOrderStatus handles GET /api/orders/:id
func (api *OrderAPI) GetOrderStatus(c *gin.Context) {
	instanceIDStr := c.Param("id")
	instanceID, err := strconv.ParseInt(instanceIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid instance ID",
		})
		return
	}

	status, err := api.engine.GetStatus(c.Request.Context(), instanceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "workflow not found",
			"details": err.Error(),
		})
		return
	}

	response := shared.OrderStatusResponse{
		InstanceID: instanceID,
		Status:     string(status),
	}

	c.JSON(http.StatusOK, response)
}

// GetOrderSteps handles GET /api/orders/:id/steps
func (api *OrderAPI) GetOrderSteps(c *gin.Context) {
	instanceIDStr := c.Param("id")
	instanceID, err := strconv.ParseInt(instanceIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid instance ID",
		})
		return
	}

	steps, err := api.engine.GetSteps(c.Request.Context(), instanceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "workflow not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"instance_id": instanceID,
		"steps":       steps,
	})
}

// CancelOrder handles POST /api/orders/:id/cancel
func (api *OrderAPI) CancelOrder(c *gin.Context) {
	instanceIDStr := c.Param("id")
	instanceID, err := strconv.ParseInt(instanceIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid instance ID",
		})
		return
	}

	// Parse request body for cancellation reason
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Reason == "" {
		req.Reason = "User cancelled via API"
	}

	err = api.engine.CancelWorkflow(c.Request.Context(), instanceID, "api-user", req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to cancel workflow",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"instance_id": instanceID,
		"status":      "cancelling",
		"message":     "Workflow cancellation initiated",
	})
}

// HealthCheck handles GET /health
func (api *OrderAPI) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "orchestrator",
	})
}

// SetupRouter configures all API routes
func SetupRouter(api *OrderAPI) *gin.Engine {
	router := gin.Default()

	// Health check
	router.GET("/health", api.HealthCheck)

	// API routes
	apiGroup := router.Group("/api")
	{
		apiGroup.POST("/orders", api.CreateOrder)
		apiGroup.GET("/orders/:id", api.GetOrderStatus)
		apiGroup.GET("/orders/:id/steps", api.GetOrderSteps)
		apiGroup.POST("/orders/:id/cancel", api.CancelOrder)
	}

	return router
}
