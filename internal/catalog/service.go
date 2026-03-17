package catalog

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

const (
	minLimit = 1
	maxLimit = 100
)

// Repository defines the methods that any data storage provider must implement to manage products in the catalog.
//
//go:generate mockgen -source=service.go -destination=repository_mocks_test.go -package=catalog
type Repository interface {
	// GetAllProducts retrieves a list of products based on the provided CatalogParams, along with the total count of products and any error encountered.
	GetAllProducts(ctx context.Context, params domain.CatalogParams) ([]domain.Product, int64, error)
	// GetProductByCode retrieves a product by its unique code and returns the product details along with any error encountered.
	GetProductByCode(ctx context.Context, code string) (*domain.Product, error)
}

type catalogService struct {
	productRepo Repository
}

// NewService creates a new instance of catalogService with the provided repository.
func NewService(repo Repository) *catalogService {
	return &catalogService{productRepo: repo}
}

// GetAllProducts retrieves products based on the provided CatalogParams.
// It enforces limits on the number of products returned and validates the max price parameter.
func (cs *catalogService) GetAllProducts(ctx context.Context, params domain.CatalogParams) ([]domain.Product, int64, error) {
	if params.Limit > maxLimit {
		params.Limit = maxLimit
	}

	if params.Limit < minLimit {
		params.Limit = minLimit
	}

	if params.MaxPrice != nil && *params.MaxPrice < 0 {
		return nil, 0, domain.ErrInvalidMaxPrice
	}

	return cs.productRepo.GetAllProducts(ctx, params)
}

// GetProductByCode retrieves a product by its code. It also ensures that any variants with a zero price are assigned the product's base price.
func (s *catalogService) GetProductByCode(ctx context.Context, code string) (*domain.Product, error) {
	product, err := s.productRepo.GetProductByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	for i := range product.Variants {
		if product.Variants[i].Price.IsZero() {
			product.Variants[i].Price = product.Price
		}
	}
	return product, nil
}
