package handler_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/mytheresa/go-hiring-challenge/internal/api/handler"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

func TestCategoryHandler_GetCategories(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := handler.NewMockCategoryService(ctrl)
	h := handler.NewCategory(mockSvc)

	tests := []struct {
		name           string
		svcCalled      bool
		mockCategories []domain.Category
		mockErr        error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:      "success: valid categories",
			svcCalled: true,
			mockCategories: []domain.Category{
				{
					ID:   1,
					Code: "shoes",
					Name: "shoes",
				},
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"name":"Shoes"`,
		},
		{
			name:           "service error",
			svcCalled:      true,
			mockErr:        errors.New("database error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.svcCalled {
				mockSvc.EXPECT().
					GetCategories(gomock.Any()).
					Return(tt.mockCategories, tt.mockErr)
			}

			req := httptest.NewRequest(http.MethodGet, "/categories", nil)
			resp := httptest.NewRecorder()

			h.GetCategories(resp, req)

			assert.Equal(t, tt.expectedStatus, resp.Code)
			if tt.expectedBody != "" {
				assert.Contains(t, resp.Body.String(), tt.expectedBody)
			}
		})
	}
}

func TestCategoryHandler_CreateCategory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := handler.NewMockCategoryService(ctrl)
	h := handler.NewCategory(mockSvc)

	tests := []struct {
		name           string
		reqBody        string
		svcCalled      bool
		mockResult     *domain.Category
		mockErr        error
		expectedStatus int
	}{
		{
			name:      "success created",
			reqBody:   `{"code": "shoes", "name": "Shoes"}`,
			svcCalled: true,
			mockResult: &domain.Category{
				ID:   1,
				Code: "shoes",
				Name: "Shoes",
			},
			mockErr:        nil,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "error invalid json body: malformed JSON",
			reqBody:        `{"code": "shoes", "name": }`,
			svcCalled:      false,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "error values: missing code",
			reqBody:        `{"name": "Shoes"}`,
			svcCalled:      true,
			mockErr:        domain.ErrMissingCategoryValues,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "error category already exists",
			reqBody:        `{"code": "shoes", "name": "Shoes"}`,
			svcCalled:      true,
			mockErr:        domain.ErrCategoryAlreadyExists,
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "error internal server error",
			reqBody:        `{"code": "shoes", "name": "Shoes"}`,
			svcCalled:      true,
			mockErr:        errors.New("db connection failed"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.svcCalled {
				mockSvc.EXPECT().
					CreateCategory(gomock.Any(), gomock.Any()).
					Return(tt.mockResult, tt.mockErr)
			}

			req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(tt.reqBody))
			resp := httptest.NewRecorder()

			h.CreateCategory(resp, req)

			assert.Equal(t, tt.expectedStatus, resp.Code)
		})
	}
}
