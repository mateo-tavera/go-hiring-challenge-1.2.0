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

func (r *productsRepository) GetAllProducts(ctx context.Context, limit, offset int) ([]domain.Product, int64, error) {
	var products []domain.Product
	var total int64

	if err := r.db.WithContext(ctx).Model(&domain.Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.WithContext(ctx).
		Preload("Variants").
		Preload("Category").
		Limit(limit).
		Offset(offset).
		Order("id ASC").
		Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}
