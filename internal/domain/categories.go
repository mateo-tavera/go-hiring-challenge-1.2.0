package domain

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
