package catalog

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

const (
	minLimit = 1
	maxLimit = 100
)

type repository interface {
	GetAllProducts(ctx context.Context, params domain.CatalogParams) ([]domain.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (*domain.Product, error)
}

type catalogService struct {
	productRepo repository
}

// NewService creates a new instance of catalogService with the provided repository.
func NewService(repo repository) *catalogService {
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
