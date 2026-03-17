package domain

import (
	"errors"

	"github.com/shopspring/decimal"
)

var (
	// ErrProductNotFound is returned when a product with the specified code does not exist in the database.
	ErrProductNotFound = errors.New("product not found")
)

// Product represents a product in the catalog.
// It includes a unique code and a price.
type Product struct {
	ID         uint            `gorm:"primaryKey" json:"id"`
	Code       string          `gorm:"uniqueIndex;not null" json:"code"`
	Price      decimal.Decimal `gorm:"type:decimal(10,2);not null" json:"price"`
	Variants   []Variant       `gorm:"foreignKey:ProductID" json:"variants"`
	CategoryID uint            `gorm:"not null" json:"category_id"`
	Category   Category        `gorm:"foreignKey:CategoryID" json:"category"`
}

func (p *Product) TableName() string {
	return "products"
}
