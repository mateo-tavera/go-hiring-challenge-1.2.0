package category

import (
	"context"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

// Repository defines the interface for the category repository that the service depends on.
//
//go:generate mockgen -source=service.go -destination=repository_mocks_test.go -package=category
type Repository interface {
	// GetAll retrieves all categories from the data store and returns them along with any error encountered.
	GetAll(ctx context.Context) ([]domain.Category, error)
	// Create adds a new category to the data store and returns any error encountered during the operation.
	Create(ctx context.Context, category *domain.Category) error
}

type categoryService struct {
	categoryRepo Repository
}

// NewService creates a new instance of categoryService with the provided repository.
func NewService(repo Repository) *categoryService {
	return &categoryService{
		categoryRepo: repo,
	}
}

// GetCategories retrieves all categories using the repository and returns them.
func (s *categoryService) GetCategories(ctx context.Context) ([]domain.Category, error) {
	return s.categoryRepo.GetAll(ctx)
}

// CreateCategory validates the input category and creates a new category using the repository.
// It ensures that the category code and name are not empty and normalizes them before saving.
func (s *categoryService) CreateCategory(ctx context.Context, category domain.Category) (*domain.Category, error) {
	if category.Code == "" || category.Name == "" {
		return nil, domain.ErrMissingCategoryValues
	}

	category.Code = strings.ToLower(strings.TrimSpace(category.Code))
	category.Name = strings.ToLower(category.Name)
	err := s.categoryRepo.Create(ctx, &category)
	return &category, err
}
