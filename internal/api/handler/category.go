package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	responseBuilder "github.com/mytheresa/go-hiring-challenge/internal/api/response"
	"github.com/mytheresa/go-hiring-challenge/internal/domain"
)

// CategoryService defines the interface for the category service that the handler depends on.
//
//go:generate mockgen -source=category.go -destination=category_service_mocks_test.go -package=handler
type CategoryService interface {
	// GetCategories retrieves all categories and returns them.
	GetCategories(ctx context.Context) ([]domain.Category, error)
	// CreateCategory validates the input category and creates a new category, returning the created category or an error.
	CreateCategory(ctx context.Context, category domain.Category) (*domain.Category, error)
}

type categoryResponse struct {
	Categories []domain.Category `json:"categories"`
}

type createCategoryRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type categoryHandler struct {
	svc CategoryService
}

// NewCategory creates a new instance of categoryHandler with the provided CategoryService.
func NewCategory(svc CategoryService) *categoryHandler {
	return &categoryHandler{
		svc: svc,
	}
}

// GetCategories handles the HTTP request to retrieve categories.
// It calls the service to get categories and returns the response in JSON format.
func (h *categoryHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetCategories(r.Context())
	if err != nil {
		responseBuilder.ErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("failed to get categories: %s", err.Error()))
		return
	}

	// Map response
	categories := make([]domain.Category, len(res))
	for i, c := range res {
		categories[i] = domain.Category{
			ID:   c.ID,
			Code: c.Code,
			Name: capitalize(c.Name),
		}
	}

	response := categoryResponse{
		Categories: categories,
	}

	responseBuilder.OKResponse(w, response)
}

// CreateCategory handles the HTTP request to create a new category.
// It validates the request body, calls the service to create the category, and returns the response in JSON format.
func (h *categoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var reqBody createCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		responseBuilder.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.svc.CreateCategory(r.Context(), domain.Category{
		Code: reqBody.Code,
		Name: reqBody.Name,
	})

	if err != nil {
		if errors.Is(err, domain.ErrMissingCategoryValues) {
			responseBuilder.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, domain.ErrCategoryAlreadyExists) {
			responseBuilder.ErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		responseBuilder.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	responseBuilder.CreatedResponse(w, created)
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(string(s[0])) + s[1:]
}
