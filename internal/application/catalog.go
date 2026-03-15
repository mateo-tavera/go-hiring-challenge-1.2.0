package application

import "github.com/mytheresa/go-hiring-challenge/internal/domain"

type CatalogRepository interface {
	GetAllProducts() ([]domain.Product, error)
}

type catalogService struct {
	repo CatalogRepository
}

func NewCatalog(repo CatalogRepository) *catalogService {
	return &catalogService{repo: repo}
}

func (cs *catalogService) GetAllProducts() ([]domain.Product, error) {
	return cs.repo.GetAllProducts()
}
