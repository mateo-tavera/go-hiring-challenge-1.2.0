package application

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

type CatalogRepository interface {
	GetAllProducts(ctx context.Context) ([]domain.Product, error)
}

type catalogService struct {
	repo CatalogRepository
}

func NewCatalog(repo CatalogRepository) *catalogService {
	return &catalogService{repo: repo}
}

func (cs *catalogService) GetAllProducts(ctx context.Context) ([]domain.Product, error) {
	return cs.repo.GetAllProducts(ctx)
}
