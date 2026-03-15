package repository

import (
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
	"gorm.io/gorm"
)

type productsRepository struct {
	db *gorm.DB
}

func NewProducts(db *gorm.DB) *productsRepository {
	return &productsRepository{
		db: db,
	}
}

func (r *productsRepository) GetAllProducts() ([]domain.Product, error) {
	var products []domain.Product
	if err := r.db.Preload("Variants").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}
