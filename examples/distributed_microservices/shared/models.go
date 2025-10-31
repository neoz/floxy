package shared

// OrderRequest represents the incoming order request
type OrderRequest struct {
	UserID string      `json:"user_id"`
	Items  []OrderItem `json:"items"`
	Amount float64     `json:"amount"`
}

// OrderItem represents an item in the order
type OrderItem struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

// User represents user information
type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Active   bool   `json:"active"`
	Premium  bool   `json:"premium"`
}

// PaymentResult represents payment processing result
type PaymentResult struct {
	TransactionID string  `json:"transaction_id"`
	Amount        float64 `json:"amount"`
	UserID        string  `json:"user_id"`
	Status        string  `json:"status"`
}

// InventoryResult represents inventory reservation result
type InventoryResult struct {
	ReservationID string      `json:"reservation_id"`
	Items         []OrderItem `json:"items"`
	Status        string      `json:"status"`
}

// OrderResponse represents the API response for order creation
type OrderResponse struct {
	InstanceID int64  `json:"instance_id"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

// OrderStatusResponse represents the API response for order status
type OrderStatusResponse struct {
	InstanceID int64  `json:"instance_id"`
	Status     string `json:"status"`
}
