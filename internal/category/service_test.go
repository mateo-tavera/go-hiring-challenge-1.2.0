package category_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

var (
	errDatabase = errors.New("database operation failed")
)

func TestGetCategories(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := category.NewMockRepository(ctrl)
	svc := category.NewService(mockRepo)

	expectedCategories := []domain.Category{
		{Code: "shoes", Name: "Shoes"},
		{Code: "accessories", Name: "Accessories"},
	}

	tests := []struct {
		name       string
		mockResult []domain.Category
		mockError  error
	}{
		{
			name:       "success response",
			mockResult: expectedCategories,
			mockError:  nil,
		},
		{
			name:       "db error",
			mockResult: nil,
			mockError:  errDatabase,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.EXPECT().GetAll(gomock.Any()).Return(tt.mockResult, tt.mockError)

			categories, err := svc.GetCategories(context.Background())

			if tt.mockError != nil {
				assert.ErrorContains(t, err, tt.mockError.Error())
				assert.Nil(t, categories)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.mockResult, categories)
			}
		})
	}
}

func TestCreateCategory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := category.NewMockRepository(ctrl)
	svc := category.NewService(mockRepo)

	tests := []struct {
		name           string
		input          domain.Category
		repoCalled     bool
		mockError      error
		expectedErr    error
		expectedOutput *domain.Category
	}{
		{
			name: "success with normalization",
			input: domain.Category{
				Code: "  SHOES  ",
				Name: "SHOES",
			},
			repoCalled: true,
			expectedOutput: &domain.Category{
				Code: "shoes",
				Name: "shoes",
			},
		},
		{
			name: "missing code",
			input: domain.Category{
				Code: "",
				Name: "shoes",
			},
			repoCalled:  false,
			expectedErr: domain.ErrMissingCategoryValues,
		},
		{
			name: "missing name",
			input: domain.Category{
				Code: "shoes",
				Name: "",
			},
			repoCalled:  false,
			expectedErr: domain.ErrMissingCategoryValues,
		},
		{
			name: "db error during creation",
			input: domain.Category{
				Code: "shoes",
				Name: "shoes",
			},
			repoCalled:     true,
			mockError:      errDatabase,
			expectedErr:    errDatabase,
			expectedOutput: &domain.Category{Code: "shoes", Name: "shoes"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.repoCalled {
				mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(tt.mockError)
			}

			createdCategory, err := svc.CreateCategory(context.Background(), tt.input)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}

			if tt.expectedOutput != nil {
				assert.NotNil(t, createdCategory)
				assert.Equal(t, tt.expectedOutput.Code, createdCategory.Code)
				assert.Equal(t, tt.expectedOutput.Name, createdCategory.Name)
			} else {
				assert.Nil(t, createdCategory)
			}
		})
	}
}
