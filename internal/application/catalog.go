package application

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

const (
	minLimit = 1
	maxLimit = 100
)

type CatalogRepository interface {
	GetAllProducts(ctx context.Context, params domain.CatalogParams) ([]domain.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (*domain.Product, error)
}

type catalogService struct {
	repo CatalogRepository
}

func NewCatalog(repo CatalogRepository) *catalogService {
	return &catalogService{repo: repo}
}

func (cs *catalogService) GetAllProducts(ctx context.Context, queryParams domain.CatalogParams) ([]domain.Product, int64, error) {
	if queryParams.Limit > maxLimit {
		queryParams.Limit = maxLimit
	}

	if queryParams.Limit < minLimit {
		queryParams.Limit = minLimit
	}

	if queryParams.MaxPrice != nil && *queryParams.MaxPrice < 0 {
		return nil, 0, domain.ErrInvalidMaxPrice
	}

	return cs.repo.GetAllProducts(ctx, queryParams)
}

func (s *catalogService) GetProductByCode(ctx context.Context, code string) (*domain.Product, error) {
	product, err := s.repo.GetProductByCode(ctx, code)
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
