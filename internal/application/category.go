package application

import (
	"context"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

type CategoryRepository interface {
	GetAll(ctx context.Context) ([]domain.Category, error)
	Create(ctx context.Context, category *domain.Category) error
}

type categoryService struct {
	categoryRepo CategoryRepository
}

func NewCategory(repo CategoryRepository) *categoryService {
	return &categoryService{
		categoryRepo: repo,
	}
}

func (s *categoryService) GetCategories(ctx context.Context) ([]domain.Category, error) {
	return s.categoryRepo.GetAll(ctx)
}

func (s *categoryService) CreateCategory(ctx context.Context, category domain.Category) (*domain.Category, error) {
	if category.Code == "" || category.Name == "" {
		return nil, domain.ErrMissingCategoryValues
	}

	category.Code = strings.ToLower(strings.TrimSpace(category.Code))
	category.Name = strings.ToLower(category.Name)
	err := s.categoryRepo.Create(ctx, &category)
	return &category, err
}
