// internal/models/product.go

package models

type Category struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type Product struct {
	ID         int32   `json:"id"`
	Name       string  `json:"name"`
	Type       string  `json:"type"` // 'сыпучий' or 'желеобразный'
	Image      *string `json:"image,omitempty"`
	Price      float64 `json:"price"`
	CategoryID *int32  `json:"category_id,omitempty"`
	Stock      int32   `json:"stock"`
}
