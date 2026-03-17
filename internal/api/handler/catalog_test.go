package handler_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/mytheresa/go-hiring-challenge/internal/api/handler"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

func TestCatalogHandler_GetProducts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := handler.NewMockCatalogService(ctrl)
	h := handler.NewCatalog(mockSvc)

	tests := []struct {
		name           string
		queryString    string
		svcCalled      bool
		mockProducts   []domain.Product
		mockTotal      int64
		mockErr        error
		expectedStatus int
	}{
		{
			name:        "success with valid params",
			queryString: "limit=5&offset=2&category=shoes",
			svcCalled:   true,
			mockProducts: []domain.Product{
				{
					Code:  "PROD001",
					Price: decimal.NewFromFloat(10.5),
				},
			},
			mockTotal:      1,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "parser error: invalid limit format",
			queryString:    "limit=abc",
			svcCalled:      false,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "parser error: invalid max_price format",
			queryString:    "max_price=not-a-number",
			svcCalled:      false,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "service error: invalid max_price service validation",
			queryString:    "max_price=-10",
			svcCalled:      true,
			mockProducts:   nil,
			mockTotal:      0,
			mockErr:        domain.ErrInvalidMaxPrice,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "service error: internal server error",
			queryString:    "limit=10",
			svcCalled:      true,
			mockProducts:   nil,
			mockTotal:      0,
			mockErr:        errors.New("database down"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.svcCalled {
				mockSvc.EXPECT().
					GetAllProducts(gomock.Any(), gomock.Any()).
					Return(tt.mockProducts, tt.mockTotal, tt.mockErr)
			}

			req := httptest.NewRequest(http.MethodGet, "/products?"+tt.queryString, nil)
			resp := httptest.NewRecorder()
			h.GetProducts(resp, req)

			assert.Equal(t, tt.expectedStatus, resp.Code)
			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, resp.Body.String(), `"PROD001"`)
			}
		})
	}
}

func TestCatalogHandler_GetProductDetails(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := handler.NewMockCatalogService(ctrl)
	h := handler.NewCatalog(mockSvc)

	tests := []struct {
		name           string
		pathCode       string
		svcCalled      bool
		mockProduct    *domain.Product
		mockErr        error
		expectedStatus int
	}{
		{
			name:           "success: product found",
			pathCode:       "PROD001",
			svcCalled:      true,
			mockProduct:    &domain.Product{Code: "PROD001"},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error: missing code in path",
			pathCode:       "",
			svcCalled:      false,
			mockProduct:    nil,
			mockErr:        nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "error: product not found",
			pathCode:       "PROD009999",
			svcCalled:      true,
			mockProduct:    nil,
			mockErr:        domain.ErrProductNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "error: internal server error",
			pathCode:       "PROD001",
			svcCalled:      true,
			mockProduct:    nil,
			mockErr:        errors.New("database connection lost"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.svcCalled {
				mockSvc.EXPECT().
					GetProductByCode(gomock.Any(), tt.pathCode).
					Return(tt.mockProduct, tt.mockErr)
			}

			req := httptest.NewRequest(http.MethodGet, "/products/"+tt.pathCode, nil)
			req.SetPathValue("code", tt.pathCode)
			resp := httptest.NewRecorder()

			h.GetProductDetails(resp, req)

			assert.Equal(t, tt.expectedStatus, resp.Code)

			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, resp.Body.String(), tt.pathCode)
			}
		})
	}
}
