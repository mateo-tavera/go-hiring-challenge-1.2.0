package domain

import (
	"github.com/shopspring/decimal"
)

// Variant represents a product variant in the catalog.
// It includes a unique name, SKU, and an optional price.
// Variants can be used to represent different configurations or options for a product.
type Variant struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	ProductID uint            `gorm:"not null" json:"product_id"`
	Name      string          `gorm:"not null" json:"name"`
	SKU       string          `gorm:"uniqueIndex;not null" json:"sku"`
	Price     decimal.Decimal `gorm:"type:decimal(10,2);null" json:"price"`
}

func (v *Variant) TableName() string {
	return "product_variants"
}
