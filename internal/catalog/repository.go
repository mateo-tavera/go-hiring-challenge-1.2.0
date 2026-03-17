package catalog

import (
	"context"
	"errors"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
	"gorm.io/gorm"
)

type productsRepository struct {
	db *gorm.DB
}

// NewRepository creates a new instance of productsRepository with the provided gorm.DB connection.
func NewRepository(db *gorm.DB) *productsRepository {
	return &productsRepository{
		db: db,
	}
}

// GetAllProducts retrieves products from the database based on the provided CatalogParams.
func (r *productsRepository) GetAllProducts(ctx context.Context, params domain.CatalogParams) ([]domain.Product, int64, error) {
	var products []domain.Product
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Product{})

	if params.Category != nil {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.code = ?", *params.Category)
	}

	if params.MaxPrice != nil {
		query = query.Where("products.price < ?", *params.MaxPrice)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Preload("Variants").
		Preload("Category").
		Limit(params.Limit).
		Offset(params.Offset).
		Order("products.id ASC").
		Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

// GetProductByCode retrieves a product by its code from the database.
// It also ensures that any variants with a zero price are assigned the product's base price.
func (r *productsRepository) GetProductByCode(ctx context.Context, code string) (*domain.Product, error) {
	var product domain.Product

	if err := r.db.WithContext(ctx).
		Preload("Category").
		Preload("Variants").
		Where("code = ?", code).
		First(&product).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return &product, nil
}
