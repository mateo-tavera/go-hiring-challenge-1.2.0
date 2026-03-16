package domain

import "errors"

var (
	ErrMissingCategoryValues = errors.New("code and name are required")
	ErrCategoryAlreadyExists = errors.New("category with the same code or name already exists")
)

// Category represents a product category. Are linked to products via a foreign key.
// It includes a unique code and a name.
type Category struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Code string `gorm:"uniqueIndex;not null" json:"code"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

func (c *Category) TableName() string {
	return "categories"
}
