package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Product struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	SKU        string          `json:"sku"`
	CategoryID int64           `json:"category_id"`
	Price      numeric.Decimal `json:"price"`
	Stock      int64           `json:"stock" db:",default"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Category *Category `json:"category,omitzero" model:"belongs_to"`
}
