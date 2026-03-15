package repository

import (
	"context"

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

func (r *productsRepository) GetAllProducts(ctx context.Context) ([]domain.Product, error) {
	var products []domain.Product
	if err := r.db.WithContext(ctx).Preload("Variants").Preload("Category").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}
