//internal/models/order.go

package models

import "time"

type Order struct {
	ID              int32     `json:"id"`
	UserID          int32     `json:"user_id"`
	DeliveryAddress string    `json:"delivery_address"`
	Status          string    `json:"status"` // pending, processing, shipped, delivered, cancelled
	CreatedAt       time.Time `json:"created_at"`
}

type OrderItem struct {
	ID           int32   `json:"id"`
	OrderID      int32   `json:"order_id"`
	ProductID    int32   `json:"product_id"`
	Quantity     int32   `json:"quantity"`
	PriceAtOrder float64 `json:"price_at_order"`
}

type OrderItemDetail struct {
	ID           int32   `json:"id"`
	ProductID    int32   `json:"product_id"`
	ProductName  string  `json:"product_name"`
	Quantity     int32   `json:"quantity"`
	PriceAtOrder float64 `json:"price_at_order"`
}

type OrderWithItems struct {
	Order
	Items []OrderItemDetail `json:"items"`
}
