package category

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
	"gorm.io/gorm"
)

const (
	uniqueConstraintViolationCode = "23505"
)

type categoryRepository struct {
	db *gorm.DB
}

// NewRepository creates a new instance of categoryRepository with the provided gorm.DB connection.
func NewRepository(db *gorm.DB) *categoryRepository {
	return &categoryRepository{
		db: db,
	}
}

// GetAll retrieves all categories from the database and returns them as a slice of domain.Category.
func (r *categoryRepository) GetAll(ctx context.Context) ([]domain.Category, error) {
	var categories []domain.Category
	err := r.db.WithContext(ctx).Find(&categories).Error
	return categories, err
}

// Create inserts a new category into the database.
// It checks for unique constraint violations to handle duplicate category codes gracefully.
func (r *categoryRepository) Create(ctx context.Context, category *domain.Category) error {
	if err := r.db.WithContext(ctx).Create(category).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueConstraintViolationCode {
			return domain.ErrCategoryAlreadyExists
		}
		return err
	}
	return nil
}
