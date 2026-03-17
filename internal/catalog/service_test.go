package catalog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/mytheresa/go-hiring-challenge/internal/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

var (
	errDatabase = errors.New("database operation failed")
)

// Helper para crear punteros a float64 fácilmente en los tests (para el MaxPrice)
func floatPtr(f float64) *float64 {
	return &f
}

func TestGetAllProducts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := catalog.NewMockRepository(ctrl)
	svc := catalog.NewService(mockRepo)

	expectedProducts := []domain.Product{
		{
			ID:         1,
			Code:       "PROD001",
			Price:      decimal.NewFromFloat(150.50),
			CategoryID: 2,
		},
	}

	tests := []struct {
		name           string
		inputParams    domain.CatalogParams
		repoCalled     bool
		expectedParams domain.CatalogParams
		mockResult     []domain.Product
		mockTotal      int64
		mockErr        error
		expectedErr    error
	}{
		{
			name:           "success with normal limits",
			inputParams:    domain.CatalogParams{Limit: 10, Offset: 0},
			repoCalled:     true,
			expectedParams: domain.CatalogParams{Limit: 10, Offset: 0},
			mockResult:     expectedProducts,
			mockTotal:      1,
		},
		{
			name:           "success caps over max limit",
			inputParams:    domain.CatalogParams{Limit: 150, Offset: 0},
			repoCalled:     true,
			expectedParams: domain.CatalogParams{Limit: 100, Offset: 0},
			mockResult:     expectedProducts,
			mockTotal:      1,
		},
		{
			name:           "success floors under min limit",
			inputParams:    domain.CatalogParams{Limit: -5, Offset: 0},
			repoCalled:     true,
			expectedParams: domain.CatalogParams{Limit: 1, Offset: 0},
			mockResult:     expectedProducts,
			mockTotal:      1,
		},
		{
			name:        "error negative max price",
			inputParams: domain.CatalogParams{Limit: 10, MaxPrice: floatPtr(-50.0)},
			repoCalled:  false,
			mockResult:  nil,
			mockTotal:   0,
			expectedErr: domain.ErrInvalidMaxPrice,
		},
		{
			name:           "repo database error",
			inputParams:    domain.CatalogParams{Limit: 10, Offset: 0},
			repoCalled:     true,
			expectedParams: domain.CatalogParams{Limit: 10, Offset: 0},
			mockResult:     nil,
			mockTotal:      0,
			mockErr:        errDatabase,
			expectedErr:    errDatabase,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.repoCalled {
				mockRepo.EXPECT().
					GetAllProducts(gomock.Any(), gomock.Eq(tt.expectedParams)).
					Return(tt.mockResult, tt.mockTotal, tt.mockErr)
			}

			products, total, err := svc.GetAllProducts(context.Background(), tt.inputParams)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, products)
				assert.Equal(t, int64(0), total)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.mockResult, products)
				assert.Equal(t, tt.mockTotal, total)
			}
		})
	}
}

func TestGetProductByCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := catalog.NewMockRepository(ctrl)
	svc := catalog.NewService(mockRepo)

	// mock data
	code := "PROD001"
	productPrice := decimal.NewFromFloat(100.00)
	firstVariantPrice := decimal.NewFromFloat(80.00)

	tests := []struct {
		name        string
		code        string
		repoResult  *domain.Product
		repoErr     error
		expectedErr error
	}{
		{
			name: "success with price inheritance",
			code: code,
			repoResult: &domain.Product{
				Code:  code,
				Price: productPrice,
				Variants: []domain.Variant{
					{
						SKU:   "SKU001A",
						Price: firstVariantPrice,
					},
					{
						SKU:   "SKU001B",
						Price: decimal.Decimal{},
					},
				},
			},
			repoErr:     nil,
			expectedErr: nil,
		},
		{
			name:        "repo database error",
			code:        code,
			repoResult:  nil,
			repoErr:     errDatabase,
			expectedErr: errDatabase,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.EXPECT().
				GetProductByCode(gomock.Any(), tt.code).
				Return(tt.repoResult, tt.repoErr)

			product, err := svc.GetProductByCode(context.Background(), tt.code)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
				assert.Nil(t, product)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, product)
				assert.True(t, product.Variants[0].Price.Equal(firstVariantPrice))
				assert.True(t, product.Variants[1].Price.Equal(productPrice))
			}
		})
	}
}
