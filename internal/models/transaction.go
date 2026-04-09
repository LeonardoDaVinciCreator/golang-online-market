//internal/models/transaction.go

package models

import "time"

type Transaction struct {
	ID            int32     `json:"id"`
	OrderID       int32     `json:"order_id"`
	PaymentMethod string    `json:"payment_method"` // Cash, Card
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"` // pending, completed, failed
	CreatedAt     time.Time `json:"created_at"`
}
